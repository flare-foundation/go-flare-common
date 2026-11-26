// Package contracttest pins the btc packages' Go mirrors of flare-smart-contracts-v2 constants to
// the values abi_update.sh extracts into contract_constants.json. It is a test helper, imported
// only from _test.go files.
package contracttest

import (
	_ "embed"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

//go:embed contract_constants.json
var constantsJSON []byte

// Constant returns the named contract constant as abi_update.sh extracted it, failing the test
// when name is not among the extracted constants.
func Constant(t *testing.T, name string) uint64 {
	t.Helper()
	var all map[string]uint64
	require.NoError(t, json.Unmarshal(constantsJSON, &all))
	v, ok := all[name]
	require.True(t, ok, "constant %s is not among the contracts' extracted constants", name)
	return v
}
