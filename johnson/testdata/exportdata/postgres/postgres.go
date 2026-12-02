// Package postgres wraps vendorlib.
package postgres

import (
	"example.com/exp"
	"example.com/vendorlib"
)

// Store stores things.
func Store(exp.Thing) int { return vendorlib.Value }
