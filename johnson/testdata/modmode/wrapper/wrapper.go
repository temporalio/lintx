package wrapper

// The imports wrap another module's packages, each of which wraps a third
// module. They are not dependency subpackages of the main module.
import (
	"example.com/dep/a"
	"example.com/dep/b"

	"example.com/mainmod"
)

// Use uses everything it imports.
func Use() (mainmod.Thing, int) { return mainmod.Thing{}, a.A + b.B }
