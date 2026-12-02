package kennedy

import (
	"go/ast"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sync"

	"golang.org/x/tools/go/analysis"
)

// versionElement matches the last element of an import path that is a major
// version, which the package name does not repeat.
var versionElement = regexp.MustCompile(`^v[0-9]+$`)

// importerFile is what the module index keeps of one non-test, hand-written
// Go file of the module: the packages it imports, and the exported names it
// selects from each.
type importerFile struct {
	// selected maps an import path to the names the file selects from the
	// package, as in pkg.Name.
	selected map[string]map[string]bool
}

// moduleIndex is what the module's own source says about how its packages
// use each other. An analyzer sees one package; the index lets it see the
// uses of that package's exported names in the module's other packages,
// which are analyzed after it, if at all.
type moduleIndex struct {
	files []importerFile
}

// none is the empty string, when there is no answer.
const none = ""

// moduleIndexes caches one index per module directory, built once, for
// the analyzers of one call of Analyzers.
type moduleIndexes struct {
	byRoot sync.Map
}

// packageUses is the module index seen from one package: the uses of the
// package in the module's other packages.
type packageUses struct {
	index *moduleIndex
	// path is the package's import path.
	path string
}

// usesOf returns the module index for the pass's package. Outside a module,
// as in GOPATH mode, and when the go.mod that declares the module cannot be
// found, the index is empty: no other package is known.
func (indexes *moduleIndexes) usesOf(pass *analysis.Pass) packageUses {
	dir := filepath.Dir(pass.Fset.Position(pass.Files[0].Pos()).Filename)
	root, ok := none, false
	if pass.Module != nil && pass.Module.Path != none {
		root, ok = moduleRoot(dir, pass.Module.Path)
	}
	if !ok {
		return packageUses{index: &moduleIndex{}}
	}
	build, _ := indexes.byRoot.LoadOrStore(root, sync.OnceValue(func() *moduleIndex { return buildIndex(root) }))
	once, _ := build.(func() *moduleIndex)
	return packageUses{index: once(), path: pass.Pkg.Path()}
}

// moduleRoot returns the directory, dir or one above it, of the nearest
// go.mod, when it declares module.
func moduleRoot(dir, module string) (string, bool) {
	for {
		if _, err := os.Stat(filepath.Join(dir, goModFile)); err == nil {
			declared, ok := modulePath(os.DirFS(dir))
			return dir, ok && declared == module
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return none, false
		}
		dir = parent
	}
}

// buildIndex parses the non-test, hand-written Go files of the module in
// root. Files that cannot be read or parsed are left out: the compiler
// reports them.
func buildIndex(root string) *moduleIndex {
	files := os.DirFS(root)
	fset := token.NewFileSet()
	index := &moduleIndex{}
	// The walk function never returns an error other than fs.SkipDir, so
	// the walk cannot fail.
	_ = fs.WalkDir(files, rootDir, func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() && skipDir(files, name) {
			return fs.SkipDir
		}
		parsed, ok := parseGoFile(files, fset, name, entry)
		if ok && isSource(parsed) {
			index.files = append(index.files, indexFile(parsed))
		}
		return nil
	})
	return index
}

// importName returns the name a file refers to an import by: its explicit
// name, or the last element of its path that is not a major version.
func importName(spec *ast.ImportSpec) string {
	if spec.Name != nil {
		return spec.Name.Name
	}
	return defaultName(importPath(spec))
}

// defaultName returns the name a package is usually declared with: the
// last element of its import path that is not a major version.
func defaultName(imported string) string {
	base := path.Base(imported)
	if versionElement.MatchString(base) {
		base = path.Base(path.Dir(imported))
	}
	return base
}

// indexFile indexes a parsed file.
func indexFile(file goFile) importerFile {
	indexed := importerFile{selected: map[string]map[string]bool{}}
	imports := map[string]string{}
	for _, spec := range file.ast.Imports {
		imports[importName(spec)] = importPath(spec)
	}
	for _, spec := range file.ast.Imports {
		indexed.selected[importPath(spec)] = map[string]bool{}
	}
	ast.Inspect(file.ast, func(node ast.Node) bool {
		if node, ok := node.(*ast.SelectorExpr); ok {
			if ident, ok := node.X.(*ast.Ident); ok && imports[ident.Name] != none {
				indexed.selected[imports[ident.Name]][node.Sel.Name] = true
			}
		}
		return true
	})
	return indexed
}

// otherImporters returns the indexed files that refer to the package: files
// of other packages, since a package cannot import itself and the index
// holds no tests.
func (uses packageUses) otherImporters() []importerFile {
	var importers []importerFile
	for _, file := range uses.index.files {
		if _, ok := file.selected[uses.path]; ok {
			importers = append(importers, file)
		}
	}
	return importers
}

// selectedElsewhere reports whether a file of another package of the module
// refers to the package's exported name.
func (uses packageUses) selectedElsewhere(name string) bool {
	for _, file := range uses.otherImporters() {
		if file.selected[uses.path][name] {
			return true
		}
	}
	return false
}
