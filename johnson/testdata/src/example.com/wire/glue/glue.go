package glue

import (
	"example.com/wire/a"
	"example.com/wire/b" // want `only package main may import more than one dependency subpackage; this package also imports example.com/wire/a`
)

var (
	_ = a.Value
	_ = b.Value
)
