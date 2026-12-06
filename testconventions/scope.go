package testconventions

import (
	"go/ast"
	"go/build/constraint"
	"go/types"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/syntax"
)

// The suffixes and tags that mark test code.
const (
	testFileSuffix  = "_test.go"
	testPackageTail = "_test"
	testBuildTag    = "test_dep"
	testingPackage  = "testing"
)

// dot separates a package path from the names qualified by it.
const dot = "."

// sourceFile is one hand-written file of the package under analysis.
type sourceFile struct {
	file *ast.File
	name string
	// testFile is true for a _test.go file.
	testFile bool
	// tagged is true for a file that builds only with the test_dep tag.
	tagged bool
}

// testCode reports whether the file is a test or a test-only helper.
func (s sourceFile) testCode() bool {
	return s.testFile || s.tagged
}

// testCodeFiles returns the package's hand-written test code: _test.go files
// and files that build only with the test_dep tag.
func testCodeFiles(pass *analysis.Pass) []sourceFile {
	return slices.DeleteFunc(sourceFiles(pass), func(source sourceFile) bool { return !source.testCode() })
}

// functionsIn returns the function and method declarations that have bodies
// in the files.
func functionsIn(sources []sourceFile) []*ast.FuncDecl {
	var functions []*ast.FuncDecl
	for _, source := range sources {
		for _, decl := range source.file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Body != nil {
				functions = append(functions, fn)
			}
		}
	}
	return functions
}

// sourceFiles returns the package's files that are not generated.
func sourceFiles(pass *analysis.Pass) []sourceFile {
	sources := make([]sourceFile, 0, len(pass.Files))
	for _, file := range pass.Files {
		if ast.IsGenerated(file) {
			continue
		}
		name := pass.Fset.File(file.Pos()).Name()
		sources = append(sources, sourceFile{
			file:     file,
			name:     name,
			testFile: strings.HasSuffix(name, testFileSuffix),
			tagged:   requiresTag(file, testBuildTag),
		})
	}
	return sources
}

// requiresTag reports whether the file's //go:build constraint is false
// without tag, both when every other tag is set and when none is.
func requiresTag(file *ast.File, tag string) bool {
	for _, group := range file.Comments {
		for _, comment := range group.List {
			expr, err := constraint.Parse(comment.Text)
			if err != nil {
				continue
			}
			withOthers := expr.Eval(func(other string) bool { return other != tag })
			withoutOthers := expr.Eval(func(string) bool { return false })
			return !withOthers && !withoutOthers
		}
	}
	return false
}

// baseName returns a file name without its directory or .go extension.
func baseName(name string) string {
	return strings.TrimSuffix(filepath.Base(name), ".go")
}

// importPath returns an import spec's path without quotes.
func importPath(spec *ast.ImportSpec) string {
	return strings.Trim(spec.Path.Value, "\"`")
}

// hasPathPrefix reports whether path is one of the prefixes or inside one.
func hasPathPrefix(path string, prefixes []string) bool {
	for _, prefix := range prefixes {
		if path == prefix || strings.HasPrefix(path, prefix+"/") {
			return true
		}
	}
	return false
}

// calleeOf returns the function or method a call invokes, or nil for calls
// of builtins, conversions and function values.
func calleeOf(info *types.Info, call *ast.CallExpr) *types.Func {
	fn, _ := typeutil.Callee(info, call).(*types.Func)
	return fn
}

// calleePackage returns the import path of the package declaring the
// function or method a call invokes, or "" when there is none.
func calleePackage(info *types.Info, call *ast.CallExpr) string {
	if callee := calleeOf(info, call); callee != nil {
		return packageOf(callee)
	}
	return ""
}

// packageOf returns the path of the package declaring obj, or "" for
// universe objects.
func packageOf(obj types.Object) string {
	if obj == nil || obj.Pkg() == nil {
		return ""
	}
	return obj.Pkg().Path()
}

// qualified names an object as "path.Name", where path is the import path
// of the package declaring it. Methods are named the same way, without
// their receiver type.
func qualified(obj types.Object) string {
	if packageOf(obj) == "" {
		return ""
	}
	return packageOf(obj) + dot + obj.Name()
}

// typeIs reports whether t is, points to, or aliases the named type written
// as "path.Name".
func typeIs(t types.Type, name string) bool {
	named := syntax.NamedOf(t)
	return named != nil && qualified(named.Obj()) == name
}

// forEachUse calls report for every identifier under root that refers to
// one of the named objects.
func forEachUse(pass *analysis.Pass, root ast.Node, names []string, report func(ident *ast.Ident, name string)) {
	wanted := map[string]bool{}
	for _, name := range names {
		wanted[name] = true
	}
	ast.Inspect(root, func(node ast.Node) bool {
		ident, ok := node.(*ast.Ident)
		if !ok {
			return true
		}
		if name := qualified(pass.TypesInfo.Uses[ident]); wanted[name] {
			report(ident, name)
		}
		return true
	})
}

// forEachCall calls visit for every call expression under root.
func forEachCall(root ast.Node, visit func(call *ast.CallExpr)) {
	ast.Inspect(root, func(node ast.Node) bool {
		if call, ok := node.(*ast.CallExpr); ok {
			visit(call)
		}
		return true
	})
}

// everyPackage is the default package scope of the rules that take one: all
// of them.
func everyPackage() []rule.Glob {
	return []rule.Glob{"**"}
}

// inScope reports whether the package's path, relative to its module,
// matches one of the globs.
func inScope(pass *analysis.Pass, packages []rule.Glob) bool {
	module := ""
	if pass.Module != nil {
		module = pass.Module.Path
	}
	return rule.MatchAny(packages, rule.ImportPath(pass.Pkg.Path()).Within(module))
}
