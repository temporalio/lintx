package assertion

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert" // want `compare with cmp and report with t.Errorf instead of importing github.com/stretchr/testify/assert`
	tools "gotest.tools/v3/assert"       // want `compare with cmp and report with t.Errorf instead of importing gotest.tools/v3/assert`
)

func TestX(t *testing.T) {
	assert.True(t, true)
	tools.Assert(t, true)
	fmt.Println()
}
