package johnson

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
)

// testFileSuffix ends the name of every test file.
const testFileSuffix = "_test.go"

// classification is what a package's source says about it: the first
// dependency it wraps, or "" when it is not a dependency subpackage.
type classification struct {
	pkg  string
	root string
}

// classifier decides whether an imported package is a dependency subpackage
// by reading its source. Imported packages are loaded from export data,
// without syntax, so the classifier locates a package's directory from the
// position of one of its declarations and reads the imports of its non-test,
// non-generated files. Analyzer passes run concurrently, so the results are
// cached under a mutex.
type classifier struct {
	mu struct {
		sync.Mutex
		wrapped map[classification]string
		roots   map[string]bool
	}
}

func newClassifier() *classifier {
	index := &classifier{}
	index.mu.wrapped = map[classification]string{}
	index.mu.roots = map[string]bool{}
	return index
}

// hasRootPackage reports whether the module of the analyzed package has a
// package at its root: a non-test Go file in the module's directory. The
// layering rules describe a layout built around a root domain package, so a
// module without one does not use it and the rules do not apply.
func (c *classifier) hasRootPackage(pass *analysis.Pass) bool {
	if len(pass.Files) == 0 {
		return false
	}
	dir := filepath.Dir(pass.Fset.Position(pass.Files[0].Pos()).Filename)
	relative := rule.ImportPath(strings.TrimSuffix(pass.Pkg.Path(), "_test")).Within(pass.Module.Path)
	if relative != "." {
		for range strings.Count(relative, pathSeparator) + 1 {
			dir = filepath.Dir(dir)
		}
	}
	c.mu.Lock()
	found, ok := c.mu.roots[dir]
	c.mu.Unlock()
	if ok {
		return found
	}
	found = hasGoFiles(dir)
	c.mu.Lock()
	defer c.mu.Unlock()
	c.mu.roots[dir] = found
	return found
}

// hasGoFiles reports whether a directory holds a non-test Go file.
func hasGoFiles(dir string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, testFileSuffix) {
			return true
		}
	}
	return false
}

// wraps returns the dependency an imported package wraps, or "" when it is
// not a dependency subpackage of root: outside the root's tree, the root
// itself, or a package that declares nothing and so cannot be located.
func (c *classifier) wraps(fset *token.FileSet, pkg *types.Package, root string) string {
	if pkg.Path() == root || !inTree(pkg.Path(), root) {
		return ""
	}
	key := classification{pkg: pkg.Path(), root: root}
	c.mu.Lock()
	found, ok := c.mu.wrapped[key]
	c.mu.Unlock()
	if ok {
		return found
	}
	found = locateAndRead(fset, pkg, root)
	c.mu.Lock()
	defer c.mu.Unlock()
	c.mu.wrapped[key] = found
	return found
}

// locateAndRead finds a package's directory from one of its declarations and
// reads what it wraps.
func locateAndRead(fset *token.FileSet, pkg *types.Package, root string) string {
	scope := pkg.Scope()
	names := scope.Names()
	if len(names) == 0 {
		return ""
	}
	file := fset.Position(scope.Lookup(names[0]).Pos()).Filename
	return directoryWraps(filepath.Dir(file), root)
}

// directoryWraps returns the first import, in the non-test, non-generated Go
// files of a directory, of a package that is neither in the standard library
// nor in the root's tree. Files that cannot be read or parsed are skipped.
func directoryWraps(dir, root string) string {
	// A directory that cannot be read lists no entries and so classifies as
	// nothing; the compiler reports the package it cannot read.
	entries, _ := os.ReadDir(dir)
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, testFileSuffix) {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), filepath.Join(dir, name), nil, parser.ImportsOnly|parser.ParseComments)
		if err != nil || ast.IsGenerated(file) {
			continue
		}
		for _, spec := range file.Imports {
			if path := importPath(spec); !isStandard(path) && !inTree(path, root) {
				return path
			}
		}
	}
	return ""
}
