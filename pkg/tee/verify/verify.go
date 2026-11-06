// Package verify defines the JSON messages of a verifier's /verify endpoint, which a relay calls
// for the response body of an attestation request.
package verify

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
)

// Status is a verifier's verdict on an attestation request.
type Status string

const (
	// Verified means the response carries the attestation's response body.
	Verified Status = "VERIFIED"
	// Retry means the verifier cannot answer yet, and the relay asks again.
	Retry Status = "RETRY"
	// Rejected means the verifier refuses the request for good.
	Rejected Status = "REJECTED"
)

// Request is the attestation request a relay sends to a verifier.
type Request struct {
	AttestationType common.Hash   `json:"attestationType"`
	SourceID        common.Hash   `json:"sourceId"`
	RequestBody     hexutil.Bytes `json:"requestBody"`
}

// Response is a verifier's answer to a Request. ResponseBody is nonempty exactly when Status is
// Verified. Message is the reason when Status is not Verified.
type Response struct {
	Status       Status        `json:"status"`
	ResponseBody hexutil.Bytes `json:"responseBody,omitempty"`
	Message      string        `json:"message,omitempty"`
}

// UnmarshalJSON decodes a response, reading a JSON null responseBody as absent. A malformed
// responseBody gives an error that names the field.
func (r *Response) UnmarshalJSON(b []byte) error {
	var aux struct {
		Status       Status          `json:"status"`
		ResponseBody json.RawMessage `json:"responseBody"`
		Message      string          `json:"message"`
	}
	if err := json.Unmarshal(b, &aux); err != nil {
		return err
	}
	*r = Response{Status: aux.Status, Message: aux.Message}
	if len(aux.ResponseBody) == 0 || bytes.Equal(aux.ResponseBody, []byte("null")) {
		return nil
	}
	if err := json.Unmarshal(aux.ResponseBody, &r.ResponseBody); err != nil {
		return fmt.Errorf("responseBody: %w", err)
	}
	return nil
}
