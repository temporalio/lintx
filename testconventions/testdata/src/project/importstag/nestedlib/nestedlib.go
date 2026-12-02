// Package nestedlib is imported only by another module's binary.
package nestedlib

import "testing"

var _ = testing.Short

func Run() {}
