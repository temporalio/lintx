package notreplication

import "errors"

func ApplyWrite(seq int) error { return errors.New("stale") }
