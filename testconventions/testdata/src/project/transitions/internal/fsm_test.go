package internal

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestTransition asserts only that some error occurred, which passes for
// the wrong rejection too, so it does not cover Transition.
func TestTransition(t *testing.T) {
	require.Error(t, Transition(-1))
}

// TestTransitionChecked checks which error it gets after require.Error, so
// it covers TransitionChecked.
func TestTransitionChecked(t *testing.T) {
	err := TransitionChecked(-1)
	require.Error(t, err)
	require.Equal(t, ErrIllegal, err)
}

func TestTransitionPlain(t *testing.T) {
	if err := TransitionPlain(-1); err == nil {
		t.Fatal("TransitionPlain(-1) = nil, want an error")
	}
}

func TestTransitionNoReject(t *testing.T) {
	if err := TransitionNoReject(1); err != nil {
		t.Fatal(err)
	}
	if err := TransitionNoReject(2); err == nil {
		t.Log("no failure reported")
	}
	if TransitionNoReject(3) == nil && true {
		t.Fatal("not a nil check")
	}
	var count int
	if count == 0 {
		t.Fatal("not an error")
	}
}

func TestTransitionUntestedByErrorf(t *testing.T) {
	t.Error("transitionUntested is mentioned only in this string")
}
