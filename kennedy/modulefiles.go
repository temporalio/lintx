package kennedy

import (
	"bufio"
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path"
	"strings"
)

const (
	goModFile = "go.mod"
	// rootDir is the module root, as io/fs names it.
	rootDir = "."
)

// goFile is one parsed Go file of the module.
type goFile struct {
	dir  string
	name string
	ast  *ast.File
}

// modulePath returns the module path declared in go.mod, and false when
// there is no go.mod or it declares no module.
func modulePath(files fs.FS) (string, bool) {
	content, err := fs.ReadFile(files, goModFile)
	if err != nil {
		return "", false
	}
	scanner := bufio.NewScanner(bytes.NewReader(content))
	for scanner.Scan() {
		if rest, ok := strings.CutPrefix(strings.TrimSpace(scanner.Text()), "module "); ok {
			return strings.Trim(strings.TrimSpace(rest), `"`), true
		}
	}
	return "", false
}

// skipDir reports whether a directory is outside the module's packages:
// testdata, vendor, hidden directories and nested modules.
func skipDir(files fs.FS, dir string) bool {
	if dir == rootDir {
		return false
	}
	base := path.Base(dir)
	if base == "testdata" || base == "vendor" || strings.HasPrefix(base, ".") {
		return true
	}
	_, err := fs.Stat(files, path.Join(dir, goModFile))
	return err == nil
}

// parseGoFile parses one Go file. It reports false for directories, other
// files, and files that cannot be read or parsed.
func parseGoFile(files fs.FS, fset *token.FileSet, name string, entry fs.DirEntry) (goFile, bool) {
	if entry.IsDir() || !strings.HasSuffix(name, ".go") {
		return goFile{}, false
	}
	content, err := fs.ReadFile(files, name)
	if err != nil {
		return goFile{}, false
	}
	file, err := parser.ParseFile(fset, name, content, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return goFile{}, false
	}
	return goFile{dir: path.Dir(name), name: name, ast: file}, true
}

func isSource(file goFile) bool {
	return !strings.HasSuffix(file.name, testSuffix) && !ast.IsGenerated(file.ast)
}
