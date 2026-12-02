package cheney

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
	"golang.org/x/tools/go/analysis"
)

func TestSplitWords(t *testing.T) {
	t.Parallel()
	tests := map[string][]string{
		"":                 nil,
		"x":                {"x"},
		"parseHTTPRequest": {"parse", "http", "request"},
		"ID":               {"id"},
		"userID":           {"user", "id"},
		"snake_case_name":  {"snake", "case", "name"},
		"v2Name":           {"v", "name"},
		"_leading":         {"leading"},
		"trailing_":        {"trailing"},
		"HTTPServer":       {"http", "server"},
	}
	for name, want := range tests {
		if diff := cmp.Diff(want, splitWords(name)); diff != "" {
			t.Errorf("splitWords(%q) mismatch (-want +got):\n%s", name, diff)
		}
	}
}

func TestTestedElsewhere(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		files map[string]string
		want  bool
	}{
		{name: "no directory", want: false},
		{name: "internal tests", files: map[string]string{"a_test.go": "package a"}, want: true},
		{name: "external tests only", files: map[string]string{"a_test.go": "package a_test", "b.go": "package a"}, want: false},
		{name: "unparsable test", files: map[string]string{"a_test.go": "not go"}, want: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			dir := filepath.Join(t.TempDir(), "missing")
			if test.files != nil {
				dir = filepath.Dir(dir)
			}
			for name, content := range test.files {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
					t.Fatalf("WriteFile(%s) error = %v", name, err)
				}
			}
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, filepath.Join(dir, "a.go"), "package a", parser.PackageClauseOnly)
			if err != nil {
				t.Fatalf("ParseFile() error = %v", err)
			}
			pass := &analysis.Pass{Fset: fset, Files: []*ast.File{file}, Pkg: types.NewPackage("a", "a")}
			if got := testedElsewhere(pass); got != test.want {
				t.Errorf("testedElsewhere() = %v, want %v", got, test.want)
			}
		})
	}
}
