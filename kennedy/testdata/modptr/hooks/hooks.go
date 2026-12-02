// Package hooks declares interfaces other packages of the module use.
package hooks

// Hook is implemented by the users of the consumer package.
type Hook interface{ Run() }

// Other is referenced through a named import.
type Other interface{ Do() }

// Unused is referenced only by tests, generated code and ignored
// directories.
type Unused interface{ Stop() } // want `interface Unused is neither used nor implemented in its own package`

// Options is built by the consumer package.
type Options struct {
	N  int
	Fn func()
}

// Pair returns two values.
func Pair() (int, int) { return 1, 2 }

// Kind classifies options.
type Kind int

// First is the first kind.
const First Kind = 1

// Maybe returns a value that may be absent.
func Maybe() *int { return nil }
