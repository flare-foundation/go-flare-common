// Package csp encodes, hashes and checks Bitcoin CSP proposal packages: the envelope
// (TeeStructs.BtcEnvelope), the confirmed-attempt proposal (TeeStructs.BtcConfirmedAttempt), their
// chain commitments, and the settlement instruction that names a package (Instruction). It also
// computes the values derived from an envelope's transaction: input scripts, sighashes, judged vsize
// (JudgedVsize), score (ScoreWith), parent transactions, and the id an attempt is dispatched under
// (InstructionID, OpCommandOf).
//
// An envelope carries the wallet's public keys as the registry publishes them, the 78-byte BIP-32
// serialization of each wallet-level key at m/87'/coin' (account.SerializedXpubLen), and they are
// compared byte for byte; the Base58Check text form (account.SerializedXpubToText) is not part of
// any encoding. The coin type is read from the keys (Envelope.CoinType). Transaction ids and block
// hashes are in internal byte order. An envelope contains no Bitcoin address: recipients are
// scriptPubKeys inside RawUnsignedTx. The account and the instruction come from the
// CspProposalCheck request and the chain, the proposer from the package's signature.
package csp

import (
	"bytes"
	"errors"
	"fmt"

	"github.com/btcsuite/btcd/chaincfg"
	"github.com/btcsuite/btcd/txscript"
	"github.com/btcsuite/btcd/wire"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"github.com/flare-foundation/go-flare-common/pkg/abicoder"
	"github.com/flare-foundation/go-flare-common/pkg/btc/account"
	"github.com/flare-foundation/go-flare-common/pkg/btc/escrow"
	"github.com/flare-foundation/go-flare-common/pkg/btc/utils"
	"github.com/flare-foundation/go-flare-common/pkg/tee/structs/tee"
)

// The kinds of a CSP instruction, numbered as the contract's ICspInstructions.InstructionKind.
// OpCommandOf maps a kind to the command its attempts are dispatched under.
const (
	KindPayment uint8 = iota
	KindConsolidation
	KindEscrowCreate
)

// MaxInputs is the largest number of inputs Validate accepts, which bounds a verifier's work on a
// malformed envelope.
const MaxInputs = 1024

// Input is TeeStructs.BtcInput, as generated: an envelope's record of one transaction input. The
// i-th Input describes the transaction's i-th input, whose outpoint RawUnsignedTx names.
//
//   - ValueSat is the spent output's value in satoshi. BIP-143 signs the spent value, so ValueSat
//     must equal the prevout's value.
//   - Chain and Index are the derivation coordinates of the keys that sign the input. Chain is 0 for
//     external and 1 for internal (change), per BIP-32.
//   - EscrowCreatePosition is zero for a funding coin. For an escrow input, an expired escrow spent
//     through its timeout path, it is the sequence position of the escrow create whose HTLC output
//     the input spends, and the input's witness script is that escrow's script, built from its
//     Envelope.SpentEscrows entry. The coordinates name the keys each signer uses either way, and for
//     an escrow input they must be (escrow.TimeoutChain, escrow.TimeoutIndex).
type Input = tee.TeeStructsBtcInput

// BlockReference is IBtcParams.BtcBlockReference, as generated: the block a proposal's fee and
// timelocks are judged against, by BlockHash and Height, that block's median time past
// MedianTimePast (BIP-113, UNIX seconds) and its reference rate RateSatPerKvB. BlockHash is in
// internal byte order, not the reversed display form.
type BlockReference = tee.IBtcParamsBtcBlockReference

// Envelope is the CSP proposal of a Bitcoin transaction: TeeStructs.BtcEnvelope, as generated from
// the struct ABI. Its encoding is abi.encode of the struct in the struct's field order, which
// TestEnvelopeLayout checks word by word.
//
//   - AccountIndex is the account's derivation index under the wallet's keys.
//   - EligibleGeneration is the eligibility generation of the instruction attempt the proposal
//     fills. A generation names one attempt of the account and never repeats.
//   - PaymentCount is the number of payment groups the transaction carries (PaymentGroups).
//   - BlockReference names the reference block by BlockHash and Height, with its MedianTimePast and
//     reference rate R in sat/kvB as the proposer computed them (package feeref).
//   - RawUnsignedTx is the transaction's non-witness serialization, which is also its txid preimage.
//     Every transaction an envelope describes is SegWit. Its input 0 spends the anchor of the lane
//     the proposal consumes and its output [2] carries the lane's nonce (Commitment).
//   - Inputs describe the transaction's inputs, in the transaction's order.
//   - Escrow holds the terms of the escrow an escrow create's transaction pays into, and is zero
//     (escrow.IsZero) for every other kind and for a nullified escrow create. Whether the terms fit
//     the instruction kind is left to the verifier.
//   - SpentEscrows holds the terms of each escrow the transaction spends: the j-th entry belongs to
//     the j-th input with a non-zero EscrowCreatePosition. Signers build an escrow input's witness
//     script from its entry and PublicKeys (escrow.Script).
//   - PublicKeys are the wallet's n keys at m/87'/coin' as the registry publishes them (the 78-byte
//     BIP-32 serialization), in registry order. The order does not affect any script, since BIP-67
//     sorts the leaf keys, but it is part of the encoding. The keys also name the coin (CoinType).
//   - Threshold is k in the k-of-n.
type Envelope tee.TeeStructsBtcEnvelope

// envelopeArgument is the generated BtcEnvelope's ABI type.
var envelopeArgument = tee.StructArg[tee.BtcEnvelope]

// accountKeyArgs is (bytes32 sourceId, string accountAddress), the tuple the contract hashes into an
// account key.
var accountKeyArgs = abi.Arguments{{Type: abiType("bytes32")}, {Type: abiType("string")}}

// abiType returns the elementary ABI type named t. It panics if t is not a valid ABI type name.
func abiType(t string) abi.Type {
	typ, err := abi.NewType(t, "", nil)
	if err != nil {
		panic(fmt.Sprintf("building ABI type %s: %v", t, err))
	}
	return typ
}

// Validate returns an error if the envelope is structurally unusable: an empty transaction, a
// missing block reference, no inputs or more than MaxInputs, a transaction that does not parse,
// does not spend as many inputs as Inputs describes or spends an outpoint twice, an input 0 that
// is not an anchor, a transaction without the nonce output, input values totalling
// more than the coin supply, invalid input coordinates, an escrow input at input 0 or spending a
// create another input spends, SpentEscrows not matching the escrow inputs, escrow terms without a
// 33-byte counterparty key, or an invalid signer set. Encode calls it.
func (e Envelope) Validate() error {
	if len(e.RawUnsignedTx) == 0 {
		return errors.New("rawUnsignedTx is empty")
	}
	if err := checkBlockReference(e.BlockReference); err != nil {
		return err
	}
	if len(e.Inputs) == 0 {
		return errors.New("envelope has no inputs")
	}
	if len(e.Inputs) > MaxInputs {
		return fmt.Errorf("%d inputs exceeds the %d cap", len(e.Inputs), MaxInputs)
	}
	tx, err := e.Tx()
	if err != nil {
		return err
	}
	if len(tx.TxIn) != len(e.Inputs) {
		return fmt.Errorf("transaction spends %d inputs but the envelope describes %d", len(tx.TxIn), len(e.Inputs))
	}
	if _, err := e.Commitment(); err != nil {
		return err
	}
	spentCreates := make(map[uint64]bool)
	var inputTotal uint64
	spent := make(map[wire.OutPoint]bool, len(tx.TxIn))
	for i, in := range e.Inputs {
		op := tx.TxIn[i].PreviousOutPoint
		if spent[op] {
			return fmt.Errorf("input %d spends %s, which an earlier input already spends", i, op)
		}
		spent[op] = true
		if in.ValueSat > maxSatoshi-inputTotal {
			return fmt.Errorf("input values up to input %d total more than %d", i, maxSatoshi)
		}
		inputTotal += in.ValueSat
		if in.Chain > 1 {
			return fmt.Errorf("input %d has chain %d, want 0 (external) or 1 (internal)", i, in.Chain)
		}
		if in.EscrowCreatePosition == 0 {
			continue
		}
		if i == 0 {
			return errors.New("input 0 is the anchor and can never be an escrow output")
		}
		if account.Chain(in.Chain) != escrow.TimeoutChain || in.Index != escrow.TimeoutIndex {
			return fmt.Errorf("escrow input %d is at (%d, %d); an escrow's timeout path is at (%d, %d)",
				i, in.Chain, in.Index, escrow.TimeoutChain, escrow.TimeoutIndex)
		}
		if spentCreates[in.EscrowCreatePosition] {
			return fmt.Errorf("input %d spends the escrow of create %d, which an earlier input already spends",
				i, in.EscrowCreatePosition)
		}
		spentCreates[in.EscrowCreatePosition] = true
	}
	if len(e.SpentEscrows) != len(spentCreates) {
		return fmt.Errorf("%d escrow inputs but %d spent escrow terms; each escrow input needs its terms to rebuild its witness script",
			len(spentCreates), len(e.SpentEscrows))
	}
	if !escrow.IsZero(e.Escrow) {
		if err := checkCounterpartyKey(e.Escrow); err != nil {
			return fmt.Errorf("escrow: %w", err)
		}
	}
	for j, t := range e.SpentEscrows {
		if err := checkCounterpartyKey(t); err != nil {
			return fmt.Errorf("spent escrow %d: %w", j, err)
		}
	}
	return e.validateSigners()
}

// checkBlockReference returns an error if any field of r is zero.
func checkBlockReference(r BlockReference) error {
	switch {
	case r.BlockHash == ([32]byte{}):
		return errors.New("envelope names no reference block")
	case r.Height == 0:
		return errors.New("reference height 0 is the genesis block, which no block reference names")
	case r.MedianTimePast == 0:
		return errors.New("reference block's median time past is 0")
	case r.RateSatPerKvB == 0:
		return errors.New("reference rate is 0; the reference rate is at least the governed floor")
	}
	return nil
}

// checkCounterpartyKey returns an error unless the terms carry a 33-byte counterparty key, the
// compressed form escrow.Script requires.
func checkCounterpartyKey(t escrow.Terms) error {
	if len(t.CounterpartyPubKey) != 33 {
		return fmt.Errorf("counterparty key is %d bytes, want a 33-byte compressed key", len(t.CounterpartyPubKey))
	}
	return nil
}

// AccountHashOf returns the contract's account key for (sourceID, accountAddress),
// keccak256(abi.encode(sourceId, accountAddress)): the value an instruction's AccountHash carries.
func AccountHashOf(sourceID [32]byte, accountAddress string) common.Hash {
	packed, err := accountKeyArgs.Pack(sourceID, accountAddress)
	if err != nil {
		// A bytes32 and a string always pack.
		panic("packing account key: " + err.Error())
	}
	return crypto.Keccak256Hash(packed)
}

// NamesAccount reports whether the envelope's keys, threshold and account index derive the account
// accountHash names under sourceID: whether the account's address, its anchor at external index 0,
// encoded for any network of the keys' coin, hashes to accountHash with sourceID (AccountHashOf).
// It returns an error if the keys or the account index do not derive an address.
func (e Envelope) NamesAccount(sourceID, accountHash [32]byte) (bool, error) {
	coin, err := e.CoinType()
	if err != nil {
		return false, err
	}
	params, err := account.KeyParamsForCoinType(coin)
	if err != nil {
		return false, err
	}
	accountXpubs, err := account.DeriveAccountXpubs(e.PublicKeys, e.AccountIndex, params)
	if err != nil {
		return false, fmt.Errorf("deriving account xpubs: %w", err)
	}
	script, _, err := account.DeriveScript(accountXpubs, int(e.Threshold), account.External, 0, params)
	if err != nil {
		return false, fmt.Errorf("deriving the account address: %w", err)
	}
	nets, err := account.NetworksForCoinType(coin)
	if err != nil {
		return false, err
	}
	for _, net := range nets {
		a, err := utils.P2WSHAddress(script, net)
		if err != nil {
			return false, fmt.Errorf("encoding the account address: %w", err)
		}
		if AccountHashOf(sourceID, a.EncodeAddress()) == accountHash {
			return true, nil
		}
	}
	return false, nil
}

// Encode validates the envelope and returns its canonical encoding, abi.encode(BtcEnvelope).
func (e Envelope) Encode() ([]byte, error) {
	if err := e.Validate(); err != nil {
		return nil, err
	}
	packed, err := abicoder.Encode(envelopeArgument, tee.TeeStructsBtcEnvelope(e))
	if err != nil {
		return nil, fmt.Errorf("encoding envelope: %w", err)
	}
	return packed, nil
}

// Hash returns the proposalHash the proposer signs: keccak256 of the encoding under the
// signing.CSPProposal domain, bound to chainID.
func (e Envelope) Hash(chainID uint64) (common.Hash, error) {
	encoded, err := e.Encode()
	if err != nil {
		return common.Hash{}, err
	}
	return proposalHash(encoded, chainID)
}

// Package returns the proposal package as the DAL stores it: the encoding followed by the
// proposer's ProposerSigLen-byte [R || S || V] signature over Hash. Its keccak256 is the packageHash
// the instruction names.
func (e Envelope) Package(signature []byte) ([]byte, error) {
	encoded, err := e.Encode()
	if err != nil {
		return nil, err
	}
	return pack(encoded, signature)
}

// Signer recovers the address that signed Hash(chainID) with signature: the proposal's proposer.
func (e Envelope) Signer(signature []byte, chainID uint64) (common.Address, error) {
	h, err := e.Hash(chainID)
	if err != nil {
		return common.Address{}, err
	}
	signer, err := signatureSigner(h[:], signature)
	if err != nil {
		return common.Address{}, fmt.Errorf("recovering the proposer signature: %w", err)
	}
	return signer, nil
}

// Decode parses an envelope from its ABI encoding. Only the canonical encoding is accepted: the
// envelope must pass Validate and re-encode to exactly b, so trailing bytes, appended words,
// non-minimal padding and aliased offsets are refused.
func Decode(b []byte) (Envelope, error) {
	raw, err := abicoder.Decode[tee.TeeStructsBtcEnvelope](envelopeArgument, b)
	if err != nil {
		return Envelope{}, fmt.Errorf("decoding envelope: %w", err)
	}
	out := Envelope(raw)
	// Encode validates. The comparison repeats abicoder.Decode's own re-encoding check so that
	// Decode does not depend on it.
	round, err := out.Encode()
	if err != nil {
		return Envelope{}, err
	}
	if !bytes.Equal(round, b) {
		return Envelope{}, fmt.Errorf("envelope is not canonical: %d bytes in, %d re-encoded", len(b), len(round))
	}
	return out, nil
}

// validateSigners checks that there are at most txscript.MaxPubKeysPerMultiSig keys, that they agree
// on one supported coin (CoinType), and that they pass account.ValidateSigners under that coin's key
// parameters.
func (e Envelope) validateSigners() error {
	// Checked before any key is parsed.
	if n := len(e.PublicKeys); n > txscript.MaxPubKeysPerMultiSig {
		return fmt.Errorf("%d signers exceed the OP_CHECKMULTISIG limit of %d", n, txscript.MaxPubKeysPerMultiSig)
	}
	params, err := e.KeyParams()
	if err != nil {
		return err
	}
	if err := account.ValidateSigners(e.PublicKeys, e.Threshold, params); err != nil {
		return fmt.Errorf("checking publicKeys: %w", err)
	}
	return nil
}

// CoinType returns the SLIP-44 coin type the envelope's keys agree on, read from each key's child
// number at m/87'/coin' (account.WalletKeysCoinType).
func (e Envelope) CoinType() (uint32, error) {
	coin, err := account.WalletKeysCoinType(e.PublicKeys)
	if err != nil {
		return 0, fmt.Errorf("publicKeys: %w", err)
	}
	return coin, nil
}

// KeyParams returns chain parameters whose extended-key version bytes match the keys' coin
// (CoinType). They are for key handling, not address encoding: the test networks share coin type 1
// but not the bech32 HRP, so rendering an address needs its own network
// (account.NetworksForCoinType).
func (e Envelope) KeyParams() (*chaincfg.Params, error) {
	coin, err := e.CoinType()
	if err != nil {
		return nil, err
	}
	return account.KeyParamsForCoinType(coin)
}
