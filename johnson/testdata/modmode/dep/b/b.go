// Package b wraps the third module and imports its sibling.
package b

import (
	"example.com/dep/a"
	"example.com/third/x"
)

// B comes from the third module and package a.
const B = x.X + a.A
