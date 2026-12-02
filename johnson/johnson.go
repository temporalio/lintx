package johnson

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/runcache"
	"github.com/temporalio/lintx/internal/setting"
	"github.com/temporalio/lintx/internal/syntax"
)

// The rule IDs.
const (
	rootStdlibID  = "root-stdlib-only"
	siblingsID    = "no-sibling-dependency-imports"
	wiringID      = "single-wiring-package"
	mockID        = "shared-mock-package"
	domainTypesID = "no-dependency-types-in-domain"
)

const (
	source      = "Ben Johnson, Standard Package Layout"
	mainPackage = "main"
	mockPackage = "mock"
	mockPrefix  = "Mock"
)

// catalog describes the package's rules.
func catalog() []rule.Info {
	return []rule.Info{
		{ID: rootStdlibID, Source: source, Summary: "the root domain package imports only the standard library"},
		{ID: siblingsID, Source: source, Summary: "dependency subpackages import the root domain package and never each other"},
		{ID: wiringID, Source: source, Summary: "only package main imports more than one dependency subpackage"},
		{ID: mockID, Source: source, Summary: "mocks live in one shared package named mock"},
		{ID: domainTypesID, Source: source, Summary: "the root domain package's declarations expose no types from outside the standard library"},
	}
}

// rootSettings holds the setting every rule in the package accepts.
type rootSettings struct {
	// Root is the path of the root domain package. Empty means the module
	// path.
	Root string `json:"root"`
}

// rootFinder returns the root domain package path for a pass, or "" when
// there is none and the rule does not apply. Only the main module has a root:
// packages of other modules never do.
type rootFinder func(pass *analysis.Pass) string

// Analyzers are the package's analyzers. Each reads its settings from its
// flags when it first runs.
var Analyzers = newAnalyzers()

// newAnalyzers returns a new copy of the package's analyzers. They share,
// within one run, the classifier that reads packages' source from disk.
func newAnalyzers() []*analysis.Analyzer {
	return syntax.WithFiles(buildAnalyzers())
}

// buildAnalyzers builds the package's analyzers.
func buildAnalyzers() []*analysis.Analyzer {
	classifiers := runcache.New(newClassifier)
	builders := []struct {
		id    string
		build func(rootFinder) *analysis.Analyzer
	}{
		{id: rootStdlibID, build: newRootStdlib},
		{id: siblingsID, build: func(root rootFinder) *analysis.Analyzer { return newSiblings(root, classifiers) }},
		{id: wiringID, build: func(root rootFinder) *analysis.Analyzer { return newWiring(root, classifiers) }},
		{id: mockID, build: newMock},
		{id: domainTypesID, build: newDomainTypes},
	}
	analyzers := make([]*analysis.Analyzer, 0, len(builders))
	for _, builder := range builders {
		var settings *setting.Settings[rootSettings, rootSettings]
		analyzer := builder.build(func(pass *analysis.Pass) string {
			// The analyzer's Run checked the settings before calling the
			// rule's.
			configured, _ := settings.Get()
			switch {
			case pass.Module.Version != "":
				return ""
			case configured.Root != "":
				return configured.Root
			case pass.Module.Path != "" && !classifiers.Get(pass.Fset).hasRootPackage(pass):
				return ""
			}
			return pass.Module.Path
		})
		settings = setting.Plain(analyzer, rootSettings{}, nil)
		run := analyzer.Run
		analyzer.Run = func(pass *analysis.Pass) (any, error) {
			if _, err := settings.Get(); err != nil {
				return nil, err
			}
			return run(pass)
		}
		analyzers = append(analyzers, analyzer)
	}
	return analyzers
}

// pathSeparator separates the elements of an import path.
const pathSeparator = "/"

func isStandard(path string) bool {
	first, _, _ := strings.Cut(path, pathSeparator)
	return !strings.Contains(first, ".")
}

func inTree(path, root string) bool {
	return path == root || strings.HasPrefix(path, root+pathSeparator)
}

func importPath(spec *ast.ImportSpec) string {
	return strings.Trim(spec.Path.Value, "`\"")
}

// classifiedNote says how the rules that classify imported packages do it.
const classifiedNote = " An imported package of the module is classified by reading the imports of its " +
	"non-test, non-generated source files, so the classification does not depend on which " +
	"packages are being checked."

// wrappedDependency returns the first package outside the root's tree and
// the standard library that the package's source files import.
func wrappedDependency(pass *analysis.Pass, root string) string {
	for _, file := range syntax.Production(pass.Fset, pass.Files) {
		for _, spec := range file.Imports {
			if path := importPath(spec); !isStandard(path) && !inTree(path, root) {
				return path
			}
		}
	}
	return ""
}

// dependencyImports returns the import specs in the package's source files
// that import a dependency subpackage.
func dependencyImports(pass *analysis.Pass, index *classifier, root string) []*ast.ImportSpec {
	imported := map[string]*types.Package{}
	for _, pkg := range pass.Pkg.Imports() {
		imported[pkg.Path()] = pkg
	}
	var specs []*ast.ImportSpec
	for _, file := range syntax.Production(pass.Fset, pass.Files) {
		for _, spec := range file.Imports {
			pkg, ok := imported[importPath(spec)]
			if ok && index.wraps(pass.Fset, pkg, root) != "" {
				specs = append(specs, spec)
			}
		}
	}
	return specs
}

// ownWrapped returns what the package being analyzed wraps, from its own
// syntax, or "" when it is not a dependency subpackage of root.
func ownWrapped(pass *analysis.Pass, root string) string {
	if path := pass.Pkg.Path(); path == root || !inTree(path, root) {
		return ""
	}
	return wrappedDependency(pass, root)
}

func newRootStdlib(root rootFinder) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: rule.AnalyzerName(rootStdlibID),
		Doc: syntax.Cite("the root domain package imports only the standard library\n\n"+
			"Flags every import, in the root domain package's non-test, non-generated files, "+
			"of a path whose first element contains a dot.", catalog(), rootStdlibID),
		Run: func(pass *analysis.Pass) (any, error) {
			rootPath := root(pass)
			if rootPath == "" || pass.Pkg.Path() != rootPath {
				return nil, nil
			}
			for _, file := range syntax.Production(pass.Fset, pass.Files) {
				for _, spec := range file.Imports {
					if path := importPath(spec); !isStandard(path) {
						pass.Reportf(spec.Pos(), "root domain package imports %s; it may import only the standard library", path)
					}
				}
			}
			return nil, nil
		},
	}
}

func newSiblings(root rootFinder, classifiers *runcache.PerRun[classifier]) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: rule.AnalyzerName(siblingsID),
		Doc: syntax.Cite("dependency subpackages import the root domain package and never each other\n\n"+
			"In a dependency subpackage other than package main, flags each import of another "+
			"dependency subpackage, and flags the package clause when no source file imports the "+
			"root domain package. Whether the package is named after what it wraps is not checked."+classifiedNote, catalog(), siblingsID),
		Run: func(pass *analysis.Pass) (any, error) {
			rootPath := root(pass)
			if rootPath == "" {
				return nil, nil
			}
			wrapped := ownWrapped(pass, rootPath)
			if wrapped == "" || pass.Pkg.Name() == mainPackage {
				return nil, nil
			}
			for _, spec := range dependencyImports(pass, classifiers.Get(pass.Fset), rootPath) {
				pass.Reportf(spec.Pos(), "dependency subpackage imports dependency subpackage %s; dependency subpackages must not import each other", importPath(spec))
			}
			files := syntax.Production(pass.Fset, pass.Files)
			if !importsPath(files, rootPath) {
				pass.Reportf(files[0].Package, "dependency subpackage wraps %s but does not import the root domain package %s", wrapped, rootPath)
			}
			return nil, nil
		},
	}
}

func importsPath(files []*ast.File, path string) bool {
	for _, file := range files {
		for _, spec := range file.Imports {
			if importPath(spec) == path {
				return true
			}
		}
	}
	return false
}

func newWiring(root rootFinder, classifiers *runcache.PerRun[classifier]) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: rule.AnalyzerName(wiringID),
		Doc: syntax.Cite("only package main imports more than one dependency subpackage\n\n"+
			"Outside package main, flags every import of a dependency subpackage after the first."+classifiedNote, catalog(), wiringID),
		Run: func(pass *analysis.Pass) (any, error) {
			rootPath := root(pass)
			if rootPath == "" {
				return nil, nil
			}
			if pass.Pkg.Name() == mainPackage {
				return nil, nil
			}
			specs := dependencyImports(pass, classifiers.Get(pass.Fset), rootPath)
			for _, spec := range specs[min(1, len(specs)):] {
				pass.Reportf(spec.Pos(), "only package main may import more than one dependency subpackage; this package also imports %s", importPath(specs[0]))
			}
			return nil, nil
		},
	}
}

func isMockName(name string) bool {
	rest, ok := strings.CutPrefix(name, mockPrefix)
	if !ok {
		return false
	}
	next, _ := utf8.DecodeRuneInString(rest)
	return rest == "" || !unicode.IsLower(next)
}

func newMock(root rootFinder) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: rule.AnalyzerName(mockID),
		Doc: syntax.Cite("mocks live in one shared package named mock\n\n"+
			"Flags type declarations named Mock, or Mock followed by anything but a lower-case "+
			"letter, outside packages named mock, in test and non-test files but not generated ones. "+
			"Johnson's shared mock package holds mocks of the root domain package's interfaces, so, "+
			"like the layering rules, this applies only to a module that uses the layout: one with "+
			"a root domain package, named by the \"root\" setting or else the module path when the "+
			"module has a Go package at its root. Packages of other modules are not checked.", catalog(), mockID),
		Run: func(pass *analysis.Pass) (any, error) {
			if root(pass) == "" || pass.Pkg.Name() == mockPackage {
				return nil, nil
			}
			for _, file := range pass.Files {
				if ast.IsGenerated(file) {
					continue
				}
				ast.Inspect(file, func(node ast.Node) bool {
					if spec, ok := node.(*ast.TypeSpec); ok && isMockName(spec.Name.Name) {
						pass.Reportf(spec.Pos(), "mock %s belongs in the shared mock package", spec.Name.Name)
					}
					return true
				})
			}
			return nil, nil
		},
	}
}

// exposedPackages returns the paths of the packages whose types appear in
// the declaration of obj, sorted.
func exposedPackages(obj types.Object) []string {
	seen := map[string]bool{}
	qualifier := func(pkg *types.Package) string {
		seen[pkg.Path()] = true
		return pkg.Name()
	}
	named, isNamed := obj.Type().(*types.Named)
	if _, isType := obj.(*types.TypeName); isType && isNamed {
		types.TypeString(named.Underlying(), qualifier)
		for method := range named.Methods() {
			if method.Exported() {
				types.TypeString(method.Type(), qualifier)
			}
		}
	} else {
		types.TypeString(types.Unalias(obj.Type()), qualifier)
	}
	paths := make([]string, 0, len(seen))
	for path := range seen {
		paths = append(paths, path)
	}
	slices.Sort(paths)
	return paths
}

// declaredInSource reports whether pos is in one of the files.
func declaredInSource(fset *token.FileSet, files []*ast.File, pos token.Pos) bool {
	name := fset.Position(pos).Filename
	return slices.ContainsFunc(files, func(file *ast.File) bool { return fset.Position(file.Package).Filename == name })
}

func newDomainTypes(root rootFinder) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: rule.AnalyzerName(domainTypesID),
		Doc: syntax.Cite("the root domain package's declarations expose no types from outside the standard library\n\n"+
			"For each exported package-level declaration in the root domain package's non-test, "+
			"non-generated files, flags every package other than the root and the standard library "+
			"whose types appear in it: in a type's underlying type (including unexported fields) and "+
			"exported methods, or in a function's, variable's or constant's type.", catalog(), domainTypesID),
		Run: func(pass *analysis.Pass) (any, error) {
			rootPath := root(pass)
			if rootPath == "" || pass.Pkg.Path() != rootPath {
				return nil, nil
			}
			files := syntax.Production(pass.Fset, pass.Files)
			scope := pass.Pkg.Scope()
			for _, name := range scope.Names() {
				obj := scope.Lookup(name)
				if !obj.Exported() || !declaredInSource(pass.Fset, files, obj.Pos()) {
					continue
				}
				for _, path := range exposedPackages(obj) {
					if path != rootPath && !isStandard(path) {
						pass.Reportf(obj.Pos(), "domain declaration %s exposes types from %s", name, path)
					}
				}
			}
			return nil, nil
		},
	}
}
