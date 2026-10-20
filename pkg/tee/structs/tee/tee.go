//go:generate  abigen --abi=tee.abi --pkg=tee --type=Tee --out=autogen.go
package tee

import (
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/flare-foundation/go-flare-common/pkg/contracts"
)

type Struct string

const (
	Instruction      Struct = "instruction"
	Attestation      Struct = "attestation"
	VoteSequenceInit Struct = "voteSequenceInit"
	VoteSequenceNext Struct = "voteSequenceNext"
	VoteReceipt      Struct = "voteReceipt"
	// BtcEnvelope is the Bitcoin CSP proposal envelope, which a signer
	// receives in Instruction.additionalFixedMessage.
	BtcEnvelope Struct = "btcEnvelope"
	// BtcConfirmedAttempt is the Bitcoin confirmed-attempt proposal, a
	// proposal that releases a reset whose original attempt is on Bitcoin.
	BtcConfirmedAttempt Struct = "btcConfirmedAttempt"
)

var StructArg map[Struct]abi.Argument

func init() {
	StructArg = make(map[Struct]abi.Argument)

	s := []Struct{
		Instruction,
		Attestation,
		VoteSequenceInit,
		VoteSequenceNext,
		VoteReceipt,
		BtcEnvelope,
		BtcConfirmedAttempt,
	}

	teeAbi := contracts.MustABI(TeeMetaData)

	for j := range s {
		StructArg[s[j]] = contracts.MustMethod(teeAbi, string(s[j])+"Struct").Inputs[0]
	}
}
