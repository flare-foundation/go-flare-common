package augment_test

import (
	"encoding/json"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/require"

	"github.com/flare-foundation/go-flare-common/pkg/tee/augment"
)

// TestRequestJSON checks the request's field names.
func TestRequestJSON(t *testing.T) {
	b, err := json.Marshal(augment.Request{
		OPType: common.Hash{1}, OPCommand: common.Hash{2}, InstructionID: common.Hash{3}, Timestamp: 4, OriginalMessage: []byte{5},
	})
	require.NoError(t, err)
	var fields map[string]any
	require.NoError(t, json.Unmarshal(b, &fields))
	require.ElementsMatch(t, []string{"opType", "opCommand", "instructionId", "timestamp", "originalMessage"}, keys(fields))
	require.Equal(t, "0x05", fields["originalMessage"])
}

// TestResponseJSON checks that a response round-trips, that empty byte fields and message are
// omitted, and that a null or absent byte field decodes as empty while malformed hex is an error
// naming the field.
func TestResponseJSON(t *testing.T) {
	full := augment.Response{Status: augment.Success, AdditionalFixedMessage: []byte{1}, AdditionalVariableMessage: []byte{2}}
	b, err := json.Marshal(full)
	require.NoError(t, err)
	var back augment.Response
	require.NoError(t, json.Unmarshal(b, &back))
	require.Equal(t, full, back)

	b, err = json.Marshal(augment.Response{Status: augment.Retry})
	require.NoError(t, err)
	require.JSONEq(t, `{"status":"RETRY"}`, string(b))

	for _, in := range []string{
		`{"status":"REJECTED","message":"no","additionalFixedMessage":null,"additionalVariableMessage":null}`,
		`{"status":"REJECTED","message":"no"}`,
	} {
		var r augment.Response
		require.NoError(t, json.Unmarshal([]byte(in), &r), in)
		require.Equal(t, augment.Response{Status: augment.Rejected, Message: "no"}, r, in)
	}

	var r augment.Response
	require.ErrorContains(t, json.Unmarshal([]byte(`{"status":"SUCCESS","additionalFixedMessage":"zz"}`), &r), "additionalFixedMessage")
	require.ErrorContains(t, json.Unmarshal([]byte(`{"status":"SUCCESS","additionalVariableMessage":"zz"}`), &r), "additionalVariableMessage")
}

func keys(m map[string]any) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}
