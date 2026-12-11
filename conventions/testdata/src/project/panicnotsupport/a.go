package panicnotsupport

import _ "testingx"

type Logger struct{}

func (Logger) DPanic(string) {}

func run(l Logger) { panic("x") } // want "use the logger's DPanic instead of panic"
