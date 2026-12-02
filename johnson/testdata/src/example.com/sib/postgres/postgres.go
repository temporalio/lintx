package postgres

import (
	"example.com/dep"
	"example.com/sib"
)

var (
	_ = dep.Thing{}
	_ = sib.User{}
	Thing = 1
)
