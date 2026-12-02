package johnson

import (
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"testing"
)

// TestDirectoryWrapsUnreadable checks that a directory that cannot be read,
// or files that cannot be parsed, classify nothing rather than failing.
func TestDirectoryWrapsUnreadable(t *testing.T) {
	t.Parallel()
	if got := directoryWraps(filepath.Join(t.TempDir(), "missing"), "example.com/m"); got != "" {
		t.Errorf("directoryWraps(missing directory) = %q, want \"\"", got)
	}
	broken := t.TempDir()
	if err := os.WriteFile(filepath.Join(broken, "broken.go"), []byte("package\n\nimport \"example.com/dep\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := directoryWraps(broken, "example.com/m"); got != "" {
		t.Errorf("directoryWraps(unparsable file) = %q, want \"\"", got)
	}
}

// TestClassifierCaches checks that a package is read once: after its source
// is removed, the classifier still answers from its table.
func TestClassifierCaches(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	name := filepath.Join(dir, "sub.go")
	if err := os.WriteFile(name, []byte("package sub\n\nimport \"example.com/dep\"\n\nvar X = dep.X\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	file := fset.AddFile(name, -1, 100)
	file.SetLines([]int{0, 12, 13, 34, 35})
	pkg := types.NewPackage("example.com/m/sub", "sub")
	pkg.Scope().Insert(types.NewVar(file.Pos(35), pkg, "X", types.Typ[types.Int]))
	index := newClassifier()
	first := index.wraps(fset, pkg, "example.com/m")
	if err := os.Remove(name); err != nil {
		t.Fatal(err)
	}
	second := index.wraps(fset, pkg, "example.com/m")
	if first != "example.com/dep" || second != first {
		t.Errorf("wraps() = %q, then after removal %q; want example.com/dep both times", first, second)
	}
}
