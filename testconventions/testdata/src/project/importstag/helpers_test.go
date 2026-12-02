package importstag

import (
	"testing"

	"github.com/coder/quartz"
)

func TestHelper(t *testing.T) {
	_ = quartz.NewMock(t)
	_ = Helper(t)
}
