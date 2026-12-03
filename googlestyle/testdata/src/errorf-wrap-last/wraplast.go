package wraplast

import (
	"errors"
	"fmt"
)

func f(err, other error, format string) {
	_ = fmt.Errorf("x: %w", err)
	_ = fmt.Errorf("%w", err)
	_ = fmt.Errorf("%w: x", err)               // want `put %w at the end of the format, after ": "`
	_ = fmt.Errorf("a: %w, b: %w", err, other) // want `put %w at the end of the format, after ": "`
	_ = fmt.Errorf("x %w", err)                // want `put %w at the end of the format, after ": "`
	_ = fmt.Errorf("plain")
	_ = fmt.Errorf(format, err)
	_ = errors.New("x %w")
}
