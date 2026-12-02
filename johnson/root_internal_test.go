package johnson

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis"
)

// TestRootPackageUnknown checks that a module's root package is treated as
// absent when it cannot be located: a pass with no files, or a directory
// that cannot be read.
func TestRootPackageUnknown(t *testing.T) {
	t.Parallel()
	pass := &analysis.Pass{Module: &analysis.Module{Path: "example.com/m"}}
	if newClassifier().hasRootPackage(pass) {
		t.Error("hasRootPackage(pass with no files) = true, want false")
	}
	if hasGoFiles(filepath.Join(t.TempDir(), "missing")) {
		t.Error("hasGoFiles(missing directory) = true, want false")
	}
}
