package csp

import "testing"

// FuzzDecodeDoesNotPanic checks that Decode returns without panicking on arbitrary input.
func FuzzDecodeDoesNotPanic(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0x00})
	f.Add(make([]byte, 32))
	f.Add(make([]byte, 1024))
	f.Fuzz(func(t *testing.T, data []byte) {
		_, _ = Decode(data)
	})
}

// FuzzDecodeConfirmedAttemptDoesNotPanic checks that decodeConfirmedAttempt,
// SplitConfirmedAttemptPackage and SplitPackage return without panicking on arbitrary input.
func FuzzDecodeConfirmedAttemptDoesNotPanic(f *testing.F) {
	f.Add([]byte{})
	f.Add(make([]byte, ConfirmedAttemptLen))
	f.Add(append(ConfirmedAttemptTag.Bytes(), make([]byte, ConfirmedAttemptLen+ProposerSigLen-32)...))
	f.Fuzz(func(t *testing.T, data []byte) {
		_, _ = decodeConfirmedAttempt(data)
		_, _, _ = SplitConfirmedAttemptPackage(data)
		_, _, _ = SplitPackage(data)
	})
}
