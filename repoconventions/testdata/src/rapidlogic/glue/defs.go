package p

// Key identifies something.
type Key struct{ ID int }

var lastErr error

func g(Key) error { return nil }
