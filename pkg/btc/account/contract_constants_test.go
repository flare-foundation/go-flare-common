package account

import (
	"testing"

	"github.com/btcsuite/btcd/txscript"
	"github.com/stretchr/testify/require"

	"github.com/flare-foundation/go-flare-common/pkg/contracts/constants"
)

// TestContractConstants pins the key cap the derive stack takes from btcd to the contracts'
// MAX_MULTISIG_KEYS (BtcAddressDerivation), so the two sides bound a signer set identically.
func TestContractConstants(t *testing.T) {
	want, err := constants.Value("MAX_MULTISIG_KEYS")
	require.NoError(t, err)
	require.EqualValues(t, want, txscript.MaxPubKeysPerMultiSig)
}
