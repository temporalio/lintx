package untested

import "errors"

type Machine struct{}

func (m *Machine) Transition(to int) error { return errors.New("illegal") }

func transitionTo(to int) error { return errors.New("illegal") }

func TransitionQuietly(to int) {}

func Other() error { return errors.New("other") }

var transitionValue = func() error { return errors.New("illegal") }
