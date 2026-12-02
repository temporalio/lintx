// Package importstag has a helper outside a test file, which only tests
// import: no binary links it, so the tag would exclude nothing.
package importstag

import (
	"testing"

	"github.com/coder/quartz"
)

func Helper(t *testing.T) *quartz.Mock {
	return quartz.NewMock(t)
}
