// Package ignoredlib is imported only by a binary the go command ignores.
package ignoredlib

import "testing"

var _ = testing.Short

func Run() {}
