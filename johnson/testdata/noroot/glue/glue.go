// Package glue imports two packages that wrap dependencies.
package glue

import (
	"example.com/noroot/postgres"
	"example.com/noroot/redis"
)

// G is a value.
const G = postgres.P + redis.R
