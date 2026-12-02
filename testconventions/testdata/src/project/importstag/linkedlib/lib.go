// Package linkedlib is linked into the tool binary.
package linkedlib

import (
	"testing" // want "a file importing testing needs //go:build test_dep"

	"project/importstag/deep"
)

var _ = testing.Short

func Run() { deep.Run() }
