package consumer

import (
	"example.com/modptr/filter"
	"example.com/modptr/hooks"
)

// Forward reports the context's task ID, which may be absent.
func Forward(ctx filter.Context) {
	filter.Report(filter.Input{TaskID: ctx.TaskID, Shard: ctx.Shard})
}

// Choose compares its optional policy to nil.
func Choose(policy *filter.Policy) bool { return policy != nil }

// Defaults passes a policy that may be absent.
func Defaults() bool { return Choose(filter.Active.Ptr()) && *filter.Active.Must() == 1 }

// Store sets an internal update's flag when it wants one.
func Store(in filter.Internal) {
	if in.Applied != nil {
		*in.Applied = true
	}
	*in.Missed = false
}

// Configure builds options of a package the filter package does not
// import.
func Configure() []hooks.Options {
	a, b := hooks.Pair()
	return []hooks.Options{{N: a + b, Fn: func() {
		var p *int
		_ = p
	}}}
}

// kinds is keyed by a type of a package the filter package does not import.
var kinds = map[hooks.Kind][]hooks.Kind{hooks.First: {hooks.First}}

// actions holds function literals keyed by a type the filter package does
// not import.
var actions = map[hooks.Kind]func(){hooks.First: func() {}}

// Walk walks with a function whose signature Walk's declaration chose.
func Walk() { filter.Walk(func(filter.Visit) {}) }

// Hinted reports whether the boxes have a hint.
func Hinted(b filter.Boxes) bool { return filter.Boxed(b) != nil }

// Capped reports whether the range has an upper bound.
func Capped(r filter.Range) bool { return r.High != nil }

// Fresh uses a new filter.
func Fresh() { filter.Use(filter.New()) }
