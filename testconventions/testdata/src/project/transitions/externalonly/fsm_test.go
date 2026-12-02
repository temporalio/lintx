package externalonly

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTransition(t *testing.T) {
	require.Panics(t, func() { _ = Transition(-1) })
}
