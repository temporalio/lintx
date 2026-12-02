// Package filter declares a type other packages of the module use.
package filter

// Filter is filled by callers; nil fields mean no condition.
type Filter struct {
	PageSize *int
	Limit    *int // want `pointer to built-in int`
	Offset   *int // want `pointer to built-in int`
	internal *int // want `pointer to built-in int`
	Pair, B  *int // want `pointer to built-in int`
}

func local(f Filter) bool { return f.internal == f.Limit }
