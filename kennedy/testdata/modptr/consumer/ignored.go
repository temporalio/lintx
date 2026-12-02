//go:build ignore

package other

import "example.com/modptr/filter"

func shard(ctx filter.Context) bool { return ctx.Shard != nil }
