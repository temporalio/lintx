package testconventions

import (
	"go/build"
	"go/types"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"golang.org/x/tools/go/analysis"
)

// mainPackage is the name of a package that builds a binary.
const mainPackage = "main"

// linkCache holds, for each module root, the import paths of the packages
// a binary built from the module links, worked out once.
type linkCache struct {
	mu struct {
		sync.Mutex
		roots map[string]func() map[string]bool
	}
}

// linked reports whether a binary links the package checked by pass, whose
// file is in dir: a main package of the module imports it, directly or
// through other packages, in the files a build without test_dep compiles.
// The module's packages are read from the file system, since the analyzer
// sees only the packages it checks and their dependencies, not their
// importers.
func (c *linkCache) linked(pass *analysis.Pass, dir string) bool {
	modulePath := ""
	if pass.Module != nil {
		modulePath = pass.Module.Path
	}
	root := moduleRoot(dir, pass.Pkg, modulePath)
	c.mu.Lock()
	if c.mu.roots == nil {
		c.mu.roots = map[string]func() map[string]bool{}
	}
	packages, ok := c.mu.roots[root]
	if !ok {
		packages = sync.OnceValue(func() map[string]bool { return linkedPackages(root, modulePath) })
		c.mu.roots[root] = packages
	}
	c.mu.Unlock()
	return packages()[pass.Pkg.Path()]
}

// moduleRoot returns the directory of the module, or of the GOPATH source
// tree when modulePath is empty, holding pkg in dir: dir without the
// elements pkg's path has below modulePath.
func moduleRoot(dir string, pkg *types.Package, modulePath string) string {
	rel := strings.TrimPrefix(strings.TrimPrefix(pkg.Path(), modulePath), "/")
	if rel == "" {
		return dir
	}
	for range strings.Split(rel, "/") {
		dir = filepath.Dir(dir)
	}
	return dir
}

// linkedPackages returns the import paths of the packages the module's
// main packages link: they and everything they import, directly or through
// other packages, in the files a build without test_dep compiles.
func linkedPackages(root, modulePath string) map[string]bool {
	imports := map[string][]string{}
	var pending []string
	// The walk reports no error of its own: a directory it cannot read is
	// skipped, which can only miss a link.
	_ = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || !entry.IsDir() {
			return nil
		}
		if path != root && skippedDir(path, entry.Name()) {
			return filepath.SkipDir
		}
		if pkg, ok := packageIn(path); ok {
			importPath := importPathOf(root, path, modulePath)
			imports[importPath] = pkg.Imports
			if pkg.Name == mainPackage {
				pending = append(pending, importPath)
			}
		}
		return nil
	})
	linked := map[string]bool{}
	for len(pending) > 0 {
		last := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		if !linked[last] {
			linked[last] = true
			pending = append(pending, imports[last]...)
		}
	}
	return linked
}

// packageIn returns the package in dir, built without test_dep, if it has
// one: a directory without a package has nothing to link.
func packageIn(dir string) (*build.Package, bool) {
	pkg, err := build.Default.ImportDir(dir, 0)
	return pkg, err == nil
}

// skippedDir reports whether the go command ignores the directory, or it
// holds a module of its own.
func skippedDir(path, name string) bool {
	if name == "testdata" || name == "vendor" || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") {
		return true
	}
	_, err := os.Stat(filepath.Join(path, "go.mod"))
	return err == nil
}

// importPathOf returns the import path of the package in path, a directory
// under root.
func importPathOf(root, path, modulePath string) string {
	// path is under root, so it has a path relative to root.
	rel, _ := filepath.Rel(root, path)
	rel = filepath.ToSlash(rel)
	switch {
	case rel == dot:
		return modulePath
	case modulePath == "":
		return rel
	}
	return modulePath + "/" + rel
}
