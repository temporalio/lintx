// Package redis wraps a third-party package and imports a sibling.
package redis

import (
	"example.com/third/x"

	"example.com/noroot/postgres"
)

// R is a value.
const R = x.X + postgres.P

// MockClient is a test double in a module without a root domain package.
type MockClient struct{}
