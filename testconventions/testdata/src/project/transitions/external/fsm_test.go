package external_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"project/transitions/external"
)

func TestTransitionA(t *testing.T) {
	require.ErrorIs(t, external.Machine{}.TransitionA(-1), errors.ErrUnsupported)
}

func TestTransitionB(t *testing.T) {
	_ = external.TransitionB(1)
}
