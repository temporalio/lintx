package externalonly_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"project/transitions/externalonly"
)

func TestExternal(t *testing.T) {
	require.ErrorContains(t, externalonly.Transition(-1), "illegal")
}
