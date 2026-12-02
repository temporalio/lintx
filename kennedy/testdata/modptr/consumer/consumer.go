// Package consumer uses the filter package.
package consumer

import (
	"example.com/modptr/api/v1"
	named "example.com/modptr/filter"
	"example.com/modptr/hooks"
	alias "example.com/modptr/hooks"
)

func Apply(f named.Filter, pair named.Filter) bool {
	var hook hooks.Hook
	var other alias.Other
	_, _ = hook, other
	if nil == f.PageSize || f.Pair != nil {
		return false
	}
	var x *int
	return x == nil && f.Limit == pair.Limit
}

func Do(thing api.Thing) { thing.Do() }
