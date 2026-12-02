package externalonly

import "errors"

func Transition(to int) error { return errors.New("illegal") }
