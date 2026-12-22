package escrow_test

import (
	"bytes"
	"testing"

	"github.com/btcsuite/btcd/txscript"
	"github.com/btcsuite/btcd/wire"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flare-foundation/go-flare-common/pkg/btc/escrow"
	"github.com/flare-foundation/go-flare-common/pkg/btc/utils"
)

// TestTimeoutPathExtraWeight builds the timeout-path witness and the plain k-of-n witness of the
// same keys and signatures, and holds their difference to TimeoutPathExtraWeight: equal for an
// expiry whose push takes five bytes, one less for one that takes four.
func TestTimeoutPathExtraWeight(t *testing.T) {
	for _, kn := range [][2]int{{1, 1}, {2, 3}, {3, 5}, {4, 6}, {5, 7}, {7, 10}, {11, 15}, {15, 20}} {
		k, n := kn[0], kn[1]
		keys := vectorKeys(n)
		plain, err := utils.AddMultisig(txscript.NewScriptBuilder(), k, keys).Script()
		require.NoError(t, err)
		sigs := make([][]byte, k)
		for i := range sigs {
			sigs[i] = bytes.Repeat([]byte{0x30}, 73)
		}
		plainWitness := append(append(wire.TxWitness{nil}, sigs...), plain)

		extra, err := escrow.TimeoutPathExtraWeight(k, n)
		require.NoError(t, err)
		for _, c := range []struct {
			expiresAt uint64
			short     int64
		}{
			{1_700_000_000, 1}, // four-byte push
			{2_500_000_000, 0}, // five-byte push
		} {
			terms := vectorTerms()
			terms.ExpiresAt = c.expiresAt
			script, err := escrow.Script(terms, keys, k)
			require.NoError(t, err)
			diff := int64(escrow.TimeoutPathWitness(sigs, script).SerializeSize() - plainWitness.SerializeSize())
			assert.Equal(t, extra-c.short, diff, "%d-of-%d, expiry %d", k, n, c.expiresAt)
		}
	}
}

func TestTimeoutPathExtraWeightRefusesAnInvalidSignerSet(t *testing.T) {
	for _, kn := range [][2]int{{0, 3}, {-1, 3}, {4, 3}, {1, -1}, {2, 21}} {
		_, err := escrow.TimeoutPathExtraWeight(kn[0], kn[1])
		assert.Error(t, err, "%d-of-%d", kn[0], kn[1])
	}
}
