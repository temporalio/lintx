package internal

import (
	"errors"
	"fmt"
)

// ErrIllegal is a sentinel the transitions return.
var ErrIllegal = errors.New("illegal")

// Unrelated is a package-level variable that is not an error.
var Unrelated = 1

type illegalError struct{ to int }

func (e *illegalError) Error() string { return fmt.Sprint("illegal ", e.to) }

type state struct{ to int }

func Transition(to int) error {
	if to < 0 {
		return errors.New("illegal")
	}
	return nil
}

func TransitionPlain(to int) error {
	if to < 0 {
		return fmt.Errorf("illegal transition to %d", to)
	}
	return nil
}

func transitionUntested(to int) error { return ErrIllegal }

func TransitionNoReject(to int) error { return &illegalError{to: to} }

func transitionByConstructor(to int) error { return NewIllegal(to) }

// NewIllegal makes the error for an illegal transition.
func NewIllegal(to int) error { return &illegalError{to: to} }

// NewState makes a state, not an error.
func NewState(to int) state { return state{to: to} }

// NewStateChecked makes a state or fails, so it has two results.
func NewStateChecked(to int) (state, error) { return state{to: to}, nil }

// transitionForward only passes on the errors of what it calls.
func transitionForward(to int) error {
	if err := Transition(to); err != nil {
		return err
	}
	_, err := NewStateChecked(to)
	return err
}

// transitionNever never fails, whatever it computes.
func transitionNever(to int) error {
	_ = NewState(to)
	_ = fmt.Sprint(to, Unrelated)
	var local error
	_ = state{to: to}
	_ = func() {}
	_ = len("x")
	return local
}

// TransitionChecked rejects a negative state with ErrIllegal.
func TransitionChecked(to int) error {
	if to < 0 {
		return ErrIllegal
	}
	return nil
}
