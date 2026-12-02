package ignored

import (
	"example.com/modptr/filter"
	"example.com/modptr/hooks"
)

var _ hooks.Unused

func limited(f filter.Filter) bool { return f.Limit != nil }
