// Package errs classifies errors for the layers that decide what to do about
// them.
//
// An adapter at a service's boundary (RPC, database, HTTP) marks a failure
// that a later attempt may not repeat, such as a timeout, a refused
// connection, an HTTP 5xx or a rate limit, with [Transient]. The layers above
// only wrap it, and a retry loop asks [IsTransient] and knows nothing else:
//
//	if isTimeout(err) {
//		return errs.Transient(fmt.Errorf("send tx: %w", err))
//	}
//
// An error that is not marked is permanent: a retry would fail the same way.
package errs

import (
	"errors"
	"fmt"
)

// ErrTransient marks an error that a later attempt may not repeat.
var ErrTransient = errors.New("transient")

// Transient returns err marked as transient, or nil when err is nil. The
// result still matches err with [errors.Is] and [errors.As].
func Transient(err error) error {
	if err == nil {
		return nil
	}

	return fmt.Errorf("%w: %w", ErrTransient, err)
}

// IsTransient reports whether err, or any error it wraps, was marked with
// [Transient].
func IsTransient(err error) bool {
	return errors.Is(err, ErrTransient)
}
