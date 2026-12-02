//go:build ignore

package consumer

import "example.com/modptr/filter"

func missed(in filter.Internal) bool { return in.Missed != nil }
