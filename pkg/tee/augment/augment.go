// Package augment defines the JSON messages of an augmentor's /augment endpoint, which a relay
// calls to attach data to an instruction before the TEEs process it.
package augment

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
)

// Status is an augmentor's verdict on an instruction.
type Status string

const (
	// Success means the response carries the data to attach.
	Success Status = "SUCCESS"
	// Retry means the augmentor cannot answer yet, and the relay asks again.
	Retry Status = "RETRY"
	// Rejected means the augmentor refuses the instruction for good.
	Rejected Status = "REJECTED"
)

// Request is the instruction a relay sends to its augmentor.
type Request struct {
	OPType          common.Hash   `json:"opType"`
	OPCommand       common.Hash   `json:"opCommand"`
	InstructionID   common.Hash   `json:"instructionId"`
	Timestamp       uint64        `json:"timestamp"`
	OriginalMessage hexutil.Bytes `json:"originalMessage"`
}

// Response is an augmentor's answer to a Request. AdditionalFixedMessage is nonempty exactly when
// Status is Success, and AdditionalVariableMessage may be set only then. Message is the reason
// when Status is not Success.
type Response struct {
	Status                    Status        `json:"status"`
	AdditionalFixedMessage    hexutil.Bytes `json:"additionalFixedMessage,omitempty"`
	AdditionalVariableMessage hexutil.Bytes `json:"additionalVariableMessage,omitempty"`
	Message                   string        `json:"message,omitempty"`
}

// UnmarshalJSON decodes a response, reading a JSON null byte field as absent. A malformed byte field
// gives an error that names the field.
func (r *Response) UnmarshalJSON(b []byte) error {
	var aux struct {
		Status                    Status          `json:"status"`
		AdditionalFixedMessage    json.RawMessage `json:"additionalFixedMessage"`
		AdditionalVariableMessage json.RawMessage `json:"additionalVariableMessage"`
		Message                   string          `json:"message"`
	}
	if err := json.Unmarshal(b, &aux); err != nil {
		return err
	}
	fixed, err := optionalBytes("additionalFixedMessage", aux.AdditionalFixedMessage)
	if err != nil {
		return err
	}
	variable, err := optionalBytes("additionalVariableMessage", aux.AdditionalVariableMessage)
	if err != nil {
		return err
	}
	*r = Response{Status: aux.Status, AdditionalFixedMessage: fixed, AdditionalVariableMessage: variable, Message: aux.Message}
	return nil
}

// optionalBytes decodes the hex byte field named field, absent or null meaning empty.
func optionalBytes(field string, raw json.RawMessage) (hexutil.Bytes, error) {
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return nil, nil
	}
	var b hexutil.Bytes
	if err := json.Unmarshal(raw, &b); err != nil {
		return nil, fmt.Errorf("%s: %w", field, err)
	}
	return b, nil
}
