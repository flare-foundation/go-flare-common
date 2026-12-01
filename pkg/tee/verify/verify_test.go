package verify_test

import (
	"encoding/json"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/require"

	"github.com/flare-foundation/go-flare-common/pkg/tee/verify"
)

// TestRequestJSON checks the request's field names. InstructionID, BlockNumber and Timestamp are
// not omitted when zero, so a request always carries them.
func TestRequestJSON(t *testing.T) {
	b, err := json.Marshal(verify.Request{
		AttestationType: common.Hash{1}, SourceID: common.Hash{2}, RequestBody: []byte{3},
		InstructionID: common.Hash{4}, BlockNumber: 5, Timestamp: 6,
	})
	require.NoError(t, err)
	require.JSONEq(t, `{"attestationType":"`+common.Hash{1}.Hex()+`","sourceId":"`+common.Hash{2}.Hex()+`","requestBody":"0x03",
		"instructionId":"`+common.Hash{4}.Hex()+`","blockNumber":5,"timestamp":6}`, string(b))

	b, err = json.Marshal(verify.Request{AttestationType: common.Hash{1}, SourceID: common.Hash{2}, RequestBody: []byte{3}})
	require.NoError(t, err)
	require.JSONEq(t, `{"attestationType":"`+common.Hash{1}.Hex()+`","sourceId":"`+common.Hash{2}.Hex()+`","requestBody":"0x03",
		"instructionId":"`+common.Hash{}.Hex()+`","blockNumber":0,"timestamp":0}`, string(b))
}

// TestResponseJSON checks that a response round-trips, that an empty body and message are
// omitted, and that a null or absent body decodes as empty while malformed hex is an error naming
// the field.
func TestResponseJSON(t *testing.T) {
	full := verify.Response{Status: verify.Verified, ResponseBody: []byte{1, 2}}
	b, err := json.Marshal(full)
	require.NoError(t, err)
	var back verify.Response
	require.NoError(t, json.Unmarshal(b, &back))
	require.Equal(t, full, back)

	b, err = json.Marshal(verify.Response{Status: verify.Retry})
	require.NoError(t, err)
	require.JSONEq(t, `{"status":"RETRY"}`, string(b))

	for _, in := range []string{`{"status":"REJECTED","message":"no","responseBody":null}`, `{"status":"REJECTED","message":"no"}`} {
		var r verify.Response
		require.NoError(t, json.Unmarshal([]byte(in), &r), in)
		require.Equal(t, verify.Response{Status: verify.Rejected, Message: "no"}, r, in)
	}

	var r verify.Response
	require.ErrorContains(t, json.Unmarshal([]byte(`{"status":"VERIFIED","responseBody":"zz"}`), &r), "responseBody")
}
