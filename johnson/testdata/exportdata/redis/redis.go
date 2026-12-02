// Package redis wraps vendorlib and imports another dependency subpackage.
package redis

import (
	"example.com/exp"
	"example.com/exp/postgres"
	"example.com/vendorlib"
)

// Cache caches.
func Cache(thing exp.Thing) int { return postgres.Store(thing) + vendorlib.Value }
