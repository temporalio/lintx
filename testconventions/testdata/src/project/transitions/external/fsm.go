package external

import "errors"

type Machine struct{}

func (Machine) TransitionA(to int) error { return errors.New("illegal") }

func TransitionB(to int) error { return errors.New("illegal") }

func transitionC(to int) error { return errors.New("illegal") }

type notNamed = struct{}

var TransitionVar = 1

// TransitionForward passes on another function's decision, so the test of
// that function covers it.
func TransitionForward(to int) error { return Machine{}.TransitionA(to) }
