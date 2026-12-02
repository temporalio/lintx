package main

import (
	"example.com/dep"
	"example.com/sib/http"
	"example.com/sib/postgres"
)

var (
	_ = dep.Thing{}
	_ = http.Unused
	_ = postgres.Thing
)

func main() {}
