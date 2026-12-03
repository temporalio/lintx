package contextkey

import "context"

func f(ctx context.Context) {
	_ = context.WithValue(ctx, "k", 1) // want "context key should have an unexported named type"
	_ = context.WithValue(ctx, "k", 1) //nolint:revive // a shared key
}
