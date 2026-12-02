package http // want `dependency subpackage wraps example.com/dep2 but does not import the root domain package example.com/sib`

import (
	"strings"

	"example.com/dep2"
	"example.com/sib/postgres" // want `dependency subpackage imports dependency subpackage example.com/sib/postgres; dependency subpackages must not import each other`
)

var (
	_ = strings.ToLower
	_ = dep2.Other{}
	_ = postgres.Thing
)

var Unused = 0
