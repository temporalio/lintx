// Package glue wires dependency subpackages together outside package main.
package glue

import (
	"example.com/exp"
	"example.com/exp/generated"
	"example.com/exp/httpx"
	"example.com/exp/postgres"
	"example.com/exp/testonly"

	_ "example.com/exp/empty"
)

// Run wires.
func Run() int {
	return postgres.Store(exp.Thing{}) + httpx.Serve() + generated.Value + testonly.Value
}
