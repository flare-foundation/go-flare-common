package utils_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flare-foundation/go-flare-common/pkg/btc/utils"
)

func TestAmountVectors(t *testing.T) {
	raw, err := os.ReadFile("testdata/amount.json")
	require.NoError(t, err)
	var f struct {
		Cases []struct {
			In  string  `json:"in"`
			Sat *uint64 `json:"sat"`
		} `json:"cases"`
	}
	require.NoError(t, json.Unmarshal(raw, &f))
	require.NotEmpty(t, f.Cases)
	for _, v := range f.Cases {
		got, err := utils.ParseBTCAmount(v.In)
		if v.Sat == nil {
			assert.Error(t, err, "%q must be refused", v.In)
			continue
		}
		if assert.NoError(t, err, "%q", v.In) {
			assert.Equal(t, *v.Sat, got, "%q", v.In)
		}
	}
}

// TestParseBTCAmountBoundsTheEcho checks that an input longer than any amount is refused by length
// alone, so the error stays short and never carries the oversized input.
func TestParseBTCAmountBoundsTheEcho(t *testing.T) {
	long := strings.Repeat("9", 4096)
	_, err := utils.ParseBTCAmount(long)
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "99999999999")
	assert.Less(t, len(err.Error()), 128, "the error must not grow with the input")
}

func TestHashOrder(t *testing.T) {
	display := "00000000000000000001" + strings.Repeat("0", 42) + "ab"
	h, err := utils.DisplayHexToInternal(display)
	require.NoError(t, err)
	assert.Equal(t, byte(0xab), h[0], "the display form is byte-reversed")
	assert.Equal(t, byte(0x01), h[22])
	assert.Equal(t, display, utils.InternalToDisplayHex(h))

	_, err = utils.DisplayHexToInternal("abcd")
	assert.Error(t, err, "a short hash")
	_, err = utils.DisplayHexToInternal(strings.Repeat("zz", 32))
	assert.Error(t, err, "not hex")
}
