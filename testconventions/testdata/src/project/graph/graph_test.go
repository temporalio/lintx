package graph

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAddEdge(t *testing.T) {
	require.Error(t, AddEdge(1, 1))
}

func TestIngestBatchRejectsCycles(t *testing.T) {
	require.ErrorIs(t, IngestBatch(1), errCycle)
}

func TestLink(t *testing.T) {
	require.ErrorIs(t, Link(1), errCycle, "a self-link forms a cycle")
}
