package xrpl

import (
	"encoding/hex"
	"maps"
	"math"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/crypto"
	"github.com/flare-foundation/go-flare-common/pkg/tee/structs/walletpayments"
	"github.com/flare-foundation/go-flare-common/pkg/xrpl/address"
	"github.com/flare-foundation/go-flare-common/pkg/xrpl/encoding/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPaymentTransactionMultisig(t *testing.T) {
	// using xrpl.js
	expectedBlobStr := "120000240000000A61400000000000000A68400000000000000A73008114AA8114C65DA8EA1BE40849F974685289CC145CCF8314F667B0CA50CC7709A220B0561B85E53A48461FA8F9EA7D209C22FF5F21F0B81B113E63F7DB6DA94FEDEF11B2119B4088B89664FB9A3CB658E1F1"
	expectedBlob, err := hex.DecodeString(expectedBlobStr)
	require.NoError(t, err)

	instruction := walletpayments.IPaymentsPaymentInstructionMessage{
		WalletId:         [32]byte{1},
		TeeIdKeyIdPairs:  []walletpayments.TeeIdKeyIdPair{},
		SenderAddress:    "rGYYWKxT1XgNipUJouCq4cKiyAdq8xBoE9",
		RecipientAddress: "rPT1Sjq2YGrBMTttX4GZHjKu9dyfzbpAYe",
		Amount:           big.NewInt(10),
		PaymentReference: crypto.Keccak256Hash([]byte("test")),
		Nonce:            10,
		MaxFee:           big.NewInt(10),
		FeeSchedule:      []byte{0x27, 0x10, 0, 1},
	}

	tx, err := PaymentTxFromInstruction(instruction, 0)
	require.NoError(t, err)

	err = CheckNativePayment(tx)
	require.NoError(t, err)

	blob, err := types.Encode(tx, true)
	require.NoError(t, err)
	require.Equal(t, expectedBlob, blob)
}

// Source: rippled include/xrpl/protocol/detail/transactions.macro Payment common fields
// (TxFormats.cpp lines 16-33) and Nullify's intentional divergence — AccountSet instead of Payment.
// Verifies the nullify branch encodes into a valid signing-mode AccountSet blob that round-trips.
func TestPaymentTxFromInstructionNullify(t *testing.T) {
	// feeBIPS = -0x2710 = -10000 → Nullify path (parseScheduledFee).
	instruction := walletpayments.IPaymentsPaymentInstructionMessage{
		WalletId:         [32]byte{2},
		TeeIdKeyIdPairs:  []walletpayments.TeeIdKeyIdPair{},
		SenderAddress:    "rGYYWKxT1XgNipUJouCq4cKiyAdq8xBoE9",
		RecipientAddress: "rPT1Sjq2YGrBMTttX4GZHjKu9dyfzbpAYe",
		Amount:           big.NewInt(1000),
		PaymentReference: crypto.Keccak256Hash([]byte("nullify")),
		Nonce:            5,
		MaxFee:           big.NewInt(100),
		FeeSchedule:      []byte{0xD8, 0xF0, 0, 1}, // -10000 bips, 1s delay
	}

	tx, err := PaymentTxFromInstruction(instruction, 0)
	require.NoError(t, err)

	require.Equal(t, "AccountSet", tx["TransactionType"])
	require.Equal(t, instruction.SenderAddress, tx["Account"])
	require.Equal(t, "", tx["SigningPubKey"])
	_, hasDestination := tx["Destination"]
	require.False(t, hasDestination, "nullify must not have Destination")
	_, hasAmount := tx["Amount"]
	require.False(t, hasAmount, "nullify must not have Amount")

	// CheckNativePayment rejects this (it's not a Payment).
	require.Error(t, CheckNativePayment(tx))

	blob, err := types.Encode(tx, true)
	require.NoError(t, err)
	require.NotEmpty(t, blob)

	decoded, err := types.Decode(blob)
	require.NoError(t, err)
	require.Equal(t, "AccountSet", decoded["TransactionType"])
}

// TestNullifyRejectsOutOfRangeNonce: Nullify must reject a Nonce above the XRPL Sequence
// (UInt32) range rather than silently truncating it.
func TestNullifyRejectsOutOfRangeNonce(t *testing.T) {
	i := walletpayments.IPaymentsPaymentInstructionMessage{
		SenderAddress:    "rGYYWKxT1XgNipUJouCq4cKiyAdq8xBoE9",
		PaymentReference: crypto.Keccak256Hash([]byte("nullify")),
		Nonce:            uint64(math.MaxUint32) + 1,
	}
	_, err := Nullify(i, "10")
	require.Error(t, err)
	require.Contains(t, err.Error(), "Sequence")
}

// TestNullifyRejectsZeroFee: a nullify with a zero Fee is structurally invalid and must be
// rejected rather than returned.
func TestNullifyRejectsZeroFee(t *testing.T) {
	i := walletpayments.IPaymentsPaymentInstructionMessage{
		SenderAddress:    "rGYYWKxT1XgNipUJouCq4cKiyAdq8xBoE9",
		PaymentReference: crypto.Keccak256Hash([]byte("nullify")),
		Nonce:            5,
	}
	_, err := Nullify(i, "0")
	require.Error(t, err)
	require.Contains(t, err.Error(), "zero Fee")
}

// TestPaymentTxFromInstructionNullifyRejectsNilMaxFee: a nil MaxFee makes ScheduledFee.Fee
// return "0", which the nullify branch must reject rather than emit a Fee "0" tx.
func TestPaymentTxFromInstructionNullifyRejectsNilMaxFee(t *testing.T) {
	instruction := walletpayments.IPaymentsPaymentInstructionMessage{
		SenderAddress:    "rGYYWKxT1XgNipUJouCq4cKiyAdq8xBoE9",
		RecipientAddress: "rPT1Sjq2YGrBMTttX4GZHjKu9dyfzbpAYe",
		Amount:           big.NewInt(1000),
		PaymentReference: crypto.Keccak256Hash([]byte("nullify")),
		Nonce:            5,
		MaxFee:           nil,
		FeeSchedule:      []byte{0xD8, 0xF0, 0, 1}, // -10000 bips → nullify
	}
	_, err := PaymentTxFromInstruction(instruction, 0)
	require.Error(t, err)
	require.Contains(t, err.Error(), "zero Fee")
}

// TestCheckNativePaymentRejectsIOUAmount verifies that CheckNativePayment rejects a Payment
// whose Amount is an IOU issued-currency object rather than an XRP drops string.
// TestPaymentTxFromInstructionRejects verifies that the input
// instruction is checked up front. nil Amount panics; sender==recipient
// is meaningless for native payments; non-empty TokenId means an issued
// token, which this entrypoint does not support.
func TestPaymentTxFromInstructionRejects(t *testing.T) {
	base := walletpayments.IPaymentsPaymentInstructionMessage{
		WalletId:         [32]byte{1},
		TeeIdKeyIdPairs:  []walletpayments.TeeIdKeyIdPair{},
		SenderAddress:    "rGYYWKxT1XgNipUJouCq4cKiyAdq8xBoE9",
		RecipientAddress: "rPT1Sjq2YGrBMTttX4GZHjKu9dyfzbpAYe",
		Amount:           big.NewInt(10),
		PaymentReference: crypto.Keccak256Hash([]byte("test")),
		Nonce:            10,
		MaxFee:           big.NewInt(10),
		FeeSchedule:      []byte{0x27, 0x10, 0, 1},
	}

	t.Run("nil Amount", func(t *testing.T) {
		i := base
		i.Amount = nil
		_, err := PaymentTxFromInstruction(i, 0)
		require.Error(t, err)
		require.Contains(t, err.Error(), "nil Amount")
	})

	t.Run("sender equals recipient", func(t *testing.T) {
		i := base
		i.RecipientAddress = i.SenderAddress
		_, err := PaymentTxFromInstruction(i, 0)
		require.Error(t, err)
		require.Contains(t, err.Error(), "sender equals recipient")
	})

	t.Run("zero account recipient", func(t *testing.T) {
		zeroX, err := address.ClassicToX(zeroAccount, nil, false)
		require.NoError(t, err)
		for _, r := range []string{zeroAccount, zeroX} {
			i := base
			i.RecipientAddress = r
			_, err := PaymentTxFromInstruction(i, 0)
			require.ErrorContains(t, err, "destination is the zero account", r)
		}
	})

	t.Run("zero account sender", func(t *testing.T) {
		i := base
		i.SenderAddress = zeroAccount
		i.FeeSchedule = []byte{0x27, 0x10, 0, 0, 0xD8, 0xF0, 0, 1} // pay, then nullify
		for try := range 2 {
			_, err := PaymentTxFromInstruction(i, try)
			require.ErrorContains(t, err, "account is the zero account", try)
		}
	})

	t.Run("non-empty TokenId rejected", func(t *testing.T) {
		i := base
		i.TokenId = []byte{0xAA, 0xBB}
		_, err := PaymentTxFromInstruction(i, 0)
		require.Error(t, err)
		require.Contains(t, err.Error(), "TokenId")
	})
}

// TestPaymentTxFromInstructionXAddress verifies that an X-address recipient is
// decomposed into a classic Destination plus the embedded DestinationTag, while
// a no-tag X-address and a plain classic recipient carry no DestinationTag.
func TestPaymentTxFromInstructionXAddress(t *testing.T) {
	const classic = "rPT1Sjq2YGrBMTttX4GZHjKu9dyfzbpAYe"

	base := walletpayments.IPaymentsPaymentInstructionMessage{
		WalletId:         [32]byte{1},
		TeeIdKeyIdPairs:  []walletpayments.TeeIdKeyIdPair{},
		SenderAddress:    "rGYYWKxT1XgNipUJouCq4cKiyAdq8xBoE9",
		Amount:           big.NewInt(10),
		PaymentReference: crypto.Keccak256Hash([]byte("xaddr")),
		Nonce:            10,
		MaxFee:           big.NewInt(10),
		FeeSchedule:      []byte{0x27, 0x10, 0, 1},
	}

	t.Run("X-address with tag decomposes into Destination + DestinationTag", func(t *testing.T) {
		tag := uint32(0x12345678)
		x, err := address.ClassicToX(classic, &tag, false)
		require.NoError(t, err)
		require.NotEqual(t, classic, x, "sanity: X-address must differ from the classic form")

		i := base
		i.RecipientAddress = x

		tx, err := PaymentTxFromInstruction(i, 0)
		require.NoError(t, err)
		require.Equal(t, classic, tx["Destination"], "Destination must be the classic address, not the X-address")
		require.Equal(t, tag, tx["DestinationTag"])

		require.NoError(t, CheckNativePayment(tx))
		// The 47-char X-address cannot serialize as an AccountID; a correct
		// decomposition into the classic Destination encodes cleanly.
		blob, err := types.Encode(tx, true)
		require.NoError(t, err)
		require.NotEmpty(t, blob)
	})

	t.Run("X-address without tag sets no DestinationTag", func(t *testing.T) {
		x, err := address.ClassicToX(classic, nil, false)
		require.NoError(t, err)

		i := base
		i.RecipientAddress = x

		tx, err := PaymentTxFromInstruction(i, 0)
		require.NoError(t, err)
		require.Equal(t, classic, tx["Destination"])
		_, has := tx["DestinationTag"]
		require.False(t, has, "an X-address with no tag must not set DestinationTag")
	})

	t.Run("classic recipient carries no DestinationTag", func(t *testing.T) {
		i := base
		i.RecipientAddress = classic

		tx, err := PaymentTxFromInstruction(i, 0)
		require.NoError(t, err)
		require.Equal(t, classic, tx["Destination"])
		_, has := tx["DestinationTag"]
		require.False(t, has)
	})
}

func TestCheckNativePaymentRejectsIOUAmount(t *testing.T) {
	tx := map[string]any{
		"TransactionType": "Payment",
		"Account":         "rGYYWKxT1XgNipUJouCq4cKiyAdq8xBoE9",
		"Destination":     "rPT1Sjq2YGrBMTttX4GZHjKu9dyfzbpAYe",
		"Amount": map[string]any{
			"currency": "USD",
			"value":    "10",
			"issuer":   "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
		},
		"Fee":           "10",
		"Sequence":      uint32(1),
		"SigningPubKey": "",
	}
	require.Error(t, CheckNativePayment(tx))
}

// TestCheckNativePaymentMissingFields exercises every required-field rejection.
func TestCheckNativePaymentMissingFields(t *testing.T) {
	base := map[string]any{
		"TransactionType": "Payment",
		"Account":         "rGYYWKxT1XgNipUJouCq4cKiyAdq8xBoE9",
		"Destination":     "rPT1Sjq2YGrBMTttX4GZHjKu9dyfzbpAYe",
		"Amount":          "10",
		"Fee":             "10",
		"Sequence":        uint32(1),
		"SigningPubKey":   "",
	}

	cases := []string{"TransactionType", "Account", "Destination", "Amount", "Fee", "Sequence", "SigningPubKey"}

	for _, field := range cases {
		t.Run("missing "+field, func(t *testing.T) {
			tx := make(map[string]any, len(base))
			maps.Copy(tx, base)
			delete(tx, field)
			require.Error(t, CheckNativePayment(tx))
		})
	}
}

// TestCheckNativePaymentRejectsZeroAmount documents that amount must be strictly positive.
func TestCheckNativePaymentRejectsZeroAmount(t *testing.T) {
	tx := map[string]any{
		"TransactionType": "Payment",
		"Account":         "rGYYWKxT1XgNipUJouCq4cKiyAdq8xBoE9",
		"Destination":     "rPT1Sjq2YGrBMTttX4GZHjKu9dyfzbpAYe",
		"Amount":          "0",
		"Fee":             "10",
		"Sequence":        uint32(1),
		"SigningPubKey":   "",
	}
	require.Error(t, CheckNativePayment(tx))
}

func TestCheckNativePaymentRejectsZeroAccount(t *testing.T) {
	tx := map[string]any{
		"TransactionType": "Payment",
		"Account":         "rGYYWKxT1XgNipUJouCq4cKiyAdq8xBoE9",
		"Destination":     "rPT1Sjq2YGrBMTttX4GZHjKu9dyfzbpAYe",
		"Amount":          "10",
		"Fee":             "10",
		"Sequence":        uint32(1),
		"SigningPubKey":   "",
	}
	require.NoError(t, CheckNativePayment(tx))

	for field, errMsg := range map[string]string{
		"Account":     "account is the zero account",
		"Destination": "destination is the zero account",
	} {
		zeroed := maps.Clone(tx)
		zeroed[field] = zeroAccount
		require.ErrorContains(t, CheckNativePayment(zeroed), errMsg, field)
	}
}

func TestCheckNullifyRejectsZeroAccount(t *testing.T) {
	tx := map[string]any{
		"TransactionType": "AccountSet",
		"Account":         "rGYYWKxT1XgNipUJouCq4cKiyAdq8xBoE9",
		"Fee":             "10",
		"Sequence":        uint32(1),
		"SigningPubKey":   "",
	}
	require.NoError(t, CheckNullify(tx))

	tx["Account"] = zeroAccount
	require.ErrorContains(t, CheckNullify(tx), "account is the zero account")
}

func TestZeroAccount(t *testing.T) {
	require.Equal(t, address.IDToAddress(make([]byte, 20)), zeroAccount)
}

// TestCheckNativePaymentRejectsNonEmptySigningPubKey documents multisig convention.
func TestCheckNativePaymentRejectsNonEmptySigningPubKey(t *testing.T) {
	tx := map[string]any{
		"TransactionType": "Payment",
		"Account":         "rGYYWKxT1XgNipUJouCq4cKiyAdq8xBoE9",
		"Destination":     "rPT1Sjq2YGrBMTttX4GZHjKu9dyfzbpAYe",
		"Amount":          "10",
		"Fee":             "10",
		"Sequence":        uint32(1),
		"SigningPubKey":   "034AADB09CFF4A4804073701EC53C3510CDC95917C2BB0150FB742D0C66E6CEE9E",
	}
	require.Error(t, CheckNativePayment(tx))
}

func TestParseScheduledFeeBounds(t *testing.T) {
	cases := []struct {
		name    string
		bytes   []byte
		want    ScheduledFee
		wantErr bool
	}{
		{
			name:  "max positive bips",
			bytes: []byte{0x27, 0x10, 0x00, 0x00},
			want:  ScheduledFee{FeeBIPS: 10000, Delay: 0, Nullify: false},
		},
		{
			name:  "max negative bips nullify",
			bytes: []byte{0xD8, 0xF0, 0x00, 0x01},
			want:  ScheduledFee{FeeBIPS: 10000, Delay: 1 * time.Second, Nullify: true},
		},
		{
			name:  "small positive bips",
			bytes: []byte{0x00, 0x01, 0x00, 0x0A},
			want:  ScheduledFee{FeeBIPS: 1, Delay: 10 * time.Second, Nullify: false},
		},
		{
			name:    "zero bips rejected",
			bytes:   []byte{0x00, 0x00, 0x00, 0x00},
			wantErr: true,
		},
		{
			name:    "bips below -10000 rejected",
			bytes:   []byte{0xD8, 0xEF, 0x00, 0x00},
			wantErr: true,
		},
		{
			name:    "bips above +10000 rejected",
			bytes:   []byte{0x27, 0x11, 0x00, 0x00},
			wantErr: true,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := parseScheduledFee(c.bytes)
			if c.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, c.want, got)
		})
	}
}

func TestParseFeeEntriesMultiple(t *testing.T) {
	// Two entries: (1 bips, 0s) then (-5000 bips / nullify, 60s).
	schedule := []byte{0x00, 0x01, 0x00, 0x00, 0xEC, 0x78, 0x00, 0x3C}
	got, err := ParseFeeEntries(schedule)
	require.NoError(t, err)
	require.Len(t, got, 2)

	assert.Equal(t, ScheduledFee{FeeBIPS: 1, Delay: 0, Nullify: false}, got[0])
	assert.Equal(t, ScheduledFee{FeeBIPS: 5000, Delay: 60 * time.Second, Nullify: true}, got[1])

	// Individual Try access
	first, err := ParseFeeEntry(schedule, 0)
	require.NoError(t, err)
	require.Equal(t, got[0], first)

	second, err := ParseFeeEntry(schedule, 1)
	require.NoError(t, err)
	require.Equal(t, got[1], second)

	_, err = ParseFeeEntry(schedule, 2)
	require.Error(t, err)

	_, err = ParseFeeEntries([]byte{0x00, 0x01, 0x00})
	require.Error(t, err)
}

// TestParseFeeEntryRejectsOutOfRangeTry verifies that ParseFeeEntry rejects
// a negative try and a near-MaxInt try, both of which could slip past a
// (try+1)*4 bound check and panic on a negative slice bound.
func TestParseFeeEntryRejectsOutOfRangeTry(t *testing.T) {
	schedule := []byte{0x00, 0x01, 0x00, 0x00, 0xEC, 0x78, 0x00, 0x3C}

	for _, try := range []int{-1, -100, math.MaxInt - 1, math.MaxInt} {
		_, err := ParseFeeEntry(schedule, try)
		require.Error(t, err, "try %d must be rejected", try)
	}
}

func TestScheduledFeeComputation(t *testing.T) {
	s := ScheduledFee{FeeBIPS: 2500} // 25%
	got := s.Fee(big.NewInt(1000))
	require.Equal(t, "250", got)

	// Max fee 0 → 0 fee.
	got = s.Fee(big.NewInt(0))
	require.Equal(t, "0", got)
}
