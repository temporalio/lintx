package testconventions

import (
	"go/types"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestModuleRoot(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, dir, modulePath, importPath string
		want                              string
	}{
		{name: "module root", dir: "/m", modulePath: "example.com/m", importPath: "example.com/m", want: "/m"},
		{name: "in module", dir: "/m/a/b", modulePath: "example.com/m", importPath: "example.com/m/a/b", want: "/m"},
		{name: "gopath", dir: "/gopath/src/a/b", importPath: "a/b", want: "/gopath/src"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			pkg := types.NewPackage(test.importPath, "x")
			if got, want := moduleRoot(filepath.FromSlash(test.dir), pkg, test.modulePath), filepath.FromSlash(test.want); got != want {
				t.Errorf("moduleRoot(%q, %q, %q) = %q, want %q", test.dir, test.importPath, test.modulePath, got, want)
			}
		})
	}
}

// TestLinkedPackages builds a module whose root package is a binary.
func TestLinkedPackages(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	write := func(name, text string) {
		t.Helper()
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module example.com/m\n")
	write("main.go", "package main\n\nimport _ \"example.com/m/lib\"\n\nfunc main() {}\n")
	write("lib/lib.go", "package lib\n\nimport _ \"strings\"\n")
	write("helper/helper.go", "package helper\n\nimport _ \"testing\"\n")
	write("empty/README", "no Go files\n")
	got := linkedPackages(root, "example.com/m")
	want := map[string]bool{"example.com/m": true, "example.com/m/lib": true, "strings": true}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("linkedPackages() mismatch (-want +got):\n%s", diff)
	}
	if got := linkedPackages(filepath.Join(root, "missing"), "example.com/m"); len(got) != 0 {
		t.Errorf("linkedPackages() of a missing directory = %v, want none", got)
	}
}
