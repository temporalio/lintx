// Package tagonly is imported only by a file that builds with test_dep.
package tagonly

import "testing"

func Check(t *testing.T) {}
