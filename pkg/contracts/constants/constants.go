// Package constants holds numeric constants of the flare-smart-contracts-v2 contracts, as
// abi_update.sh extracts them from the Solidity sources it lists in CONSTANT_SOURCES.
package constants

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"sync"
)

//go:embed constants.json
var raw []byte

// load parses the extracted constants once.
var load = sync.OnceValues(func() (map[string]uint64, error) {
	var all map[string]uint64
	if err := json.Unmarshal(raw, &all); err != nil {
		return nil, fmt.Errorf("parsing the extracted constants: %w", err)
	}
	return all, nil
})

// Value returns the contract constant named name, such as "MAX_BIPS". It returns an error if name
// is not among the extracted constants.
func Value(name string) (uint64, error) {
	all, err := load()
	if err != nil {
		return 0, err
	}
	v, ok := all[name]
	if !ok {
		return 0, fmt.Errorf("%s is not an extracted contract constant", name)
	}
	return v, nil
}
