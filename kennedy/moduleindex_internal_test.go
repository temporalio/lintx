package kennedy

import (
	"os"
	"path/filepath"
	"testing"
)

func TestModuleRoot(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, goModFile), []byte("module example.com/other\n"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	nested := filepath.Join(dir, "a", "b")
	if err := os.MkdirAll(nested, 0o700); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	tests := []struct {
		name   string
		dir    string
		module string
		want   bool
	}{
		{name: "declared above", dir: nested, module: "example.com/other", want: true},
		{name: "another module", dir: nested, module: "example.com/mine", want: false},
		{name: "no go.mod", dir: "/nonexistent/directory", module: "example.com/mine", want: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			if _, got := moduleRoot(test.dir, test.module); got != test.want {
				t.Errorf("moduleRoot(%q, %q) = %v, want %v", test.dir, test.module, got, test.want)
			}
		})
	}
}
