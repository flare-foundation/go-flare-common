package errs

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTransientSurvivesWrapping(t *testing.T) {
	err := fmt.Errorf("submit1: %w", Transient(fmt.Errorf("send tx: %w", context.DeadlineExceeded)))

	require.True(t, IsTransient(err))
	require.ErrorIs(t, err, context.DeadlineExceeded, "the cause is still matched")
	require.Equal(t, "submit1: transient: send tx: context deadline exceeded", err.Error())
}

func TestUnmarkedErrorsArePermanent(t *testing.T) {
	require.False(t, IsTransient(errors.New("execution reverted")))
	require.False(t, IsTransient(nil))
}

func TestTransientOfNilIsNil(t *testing.T) {
	require.NoError(t, Transient(nil))
}

type statusError struct{ code int }

func (e *statusError) Error() string { return fmt.Sprintf("status %d", e.code) }

func TestTransientKeepsErrorsAs(t *testing.T) {
	err := Transient(&statusError{code: 503})

	var status *statusError
	require.ErrorAs(t, err, &status)
	require.Equal(t, 503, status.code)
}
