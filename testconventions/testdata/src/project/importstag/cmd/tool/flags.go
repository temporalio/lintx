package main

import "testing" // want "a file importing testing needs //go:build test_dep"

var _ = testing.Short
