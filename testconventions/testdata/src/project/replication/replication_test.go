package replication

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestApplyWrite(t *testing.T) {
	require.ErrorIs(t, ApplyWrite(0), errStale, "stale sequence")
}
