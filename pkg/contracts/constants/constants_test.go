package constants_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/flare-foundation/go-flare-common/pkg/contracts/constants"
)

func TestValue(t *testing.T) {
	v, err := constants.Value("MAX_BIPS")
	require.NoError(t, err)
	require.EqualValues(t, 10000, v)

	_, err = constants.Value("NOT_A_CONSTANT")
	require.ErrorContains(t, err, "NOT_A_CONSTANT")
}
