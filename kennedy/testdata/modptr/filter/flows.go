package filter

import (
	"fmt"

	"example.com/modptr/hooks"
)

// Context carries an optional task ID that other packages report.
type Context struct {
	TaskID *int64
	Shard  *int64 // want `pointer to built-in int64`
}

// Input is reported; nil fields are left out.
type Input struct {
	TaskID *int64
	Shard  *int64 // want `pointer to built-in int64`
}

// Report prints the input's present fields.
func Report(in Input) {
	if in.TaskID != nil {
		fmt.Println(*in.TaskID)
	}
	fmt.Println(*in.Shard)
}

// Policy is passed by pointer where nil means no policy.
type Policy int

// Active is the usual policy.
const Active Policy = 1

// Ptr returns a pointer to the policy, for callers that take an optional
// one.
func (p Policy) Ptr() *Policy { return &p }

// Must returns a pointer to the policy that no caller compares.
func (p Policy) Must() *Policy { return &p } // want `pointer to built-in Policy`

// Update says whether it was applied by setting Applied, when not nil.
type Update struct {
	Applied *bool
	Missed  *bool // want `pointer to built-in bool`
}

// Internal is what stores see of an update.
type Internal struct {
	Applied *bool
	Missed  *bool // want `pointer to built-in bool`
}

// Convert hands an update to the stores.
func Convert(u Update) Internal { return Internal{Applied: u.Applied, Missed: u.Missed} }

// Visit is called with a node that a traversal's callers choose.
type Visit func(node *int)

// Walk walks with a function its callers give a visit function.
func Walk(traverse func(visit Visit)) { traverse(nil) }

// Labeled is described.
type Labeled struct {
	Label *int // want `pointer to built-in int`
}

// Describe prints a value.
func Describe(v any) { fmt.Println(v) }

// Show describes the label.
func Show(l Labeled) { Describe(l.Label) }

// Boxes holds a hint that callers see boxed.
type Boxes struct {
	Hint *int
}

// Boxed returns the hint as an interface, which callers compare to nil.
func Boxed(b Boxes) any { return b.Hint }

// Range has a lower bound the package checks and an upper bound its callers
// check.
type Range struct {
	Low, High *int
}

// Bounded reports whether the range has a lower bound.
func Bounded(r Range) bool { return r.Low != nil }

// New returns an empty filter.
func New() *Filter { return &Filter{} }

// Use uses a filter.
func Use(f *Filter) { _ = f }

// Present reports whether a value is present.
func Present(v any) bool { return v != nil }

// Optional reports whether the hooks have an optional value.
func Optional() bool { return hooks.Maybe() != nil }

// Count counts what a pointer left nil does not hold.
func Count() int {
	var n *int
	if n == nil {
		return 0
	}
	return *n
}

// Ends are swapped in place.
type Ends struct {
	A, B  *int // want `pointer to built-in int`
	Start *int // want `pointer to built-in int`
}

// Reset moves the first end to the start.
func (e *Ends) Reset() { e.A = e.Start }

// Swap swaps the ends.
func (e *Ends) Swap() { e.A, e.B = e.B, e.A }
