package replication

import "errors"

var errStale = errors.New("stale")

func ApplyWrite(seq int) error { return errStale }

func WriteThing(seq int) error { return errStale }

// writeForward hands the write to the function that decides staleness.
func writeForward(seq int) error { return ApplyWrite(seq) }
