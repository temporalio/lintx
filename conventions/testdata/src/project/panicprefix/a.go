package panicprefix

import _ "github.com/stretchr/testify/require"

type Logger struct{}

func (Logger) DPanic(string) {}

func stub(l Logger) { panic("x") }
