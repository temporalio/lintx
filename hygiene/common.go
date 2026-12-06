package hygiene

import (
	"go/ast"
	"go/types"
	"go/version"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

// Strings the package's rules use in several places.
const (
	// testSuffix ends the name of every Go test file.
	testSuffix = "_test.go"
	// testTail ends the names of external test packages and of test files
	// without their extension.
	testTail = "_test"

	// newline separates lines.
	newline = "\n"
)

// fileName returns the name of the file holding node.
func fileName(pass *analysis.Pass, node ast.Node) string {
	return pass.Fset.File(node.Pos()).Name()
}

// go124 is the Go version that added testing.T.Context and testing.B.Loop.
const go124 = "go1.24"

// atLeastGo124 reports whether file is compiled at Go 1.24 or later.
func atLeastGo124(pass *analysis.Pass, file *ast.File) bool {
	return version.Compare(pass.TypesInfo.FileVersions[file], go124) >= 0
}

// calleeIs reports whether call calls the function or method name declared
// in the package with path packagePath.
func calleeIs(pass *analysis.Pass, call *ast.CallExpr, packagePath, name string) bool {
	callee, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	return ok && callee.Pkg() != nil && callee.Pkg().Path() == packagePath && callee.Name() == name
}

// isNamed reports whether t, after removing aliases and pointers, is the
// named type name declared in the package with path packagePath.
func isNamed(t types.Type, packagePath, name string) bool {
	if pointer, ok := types.Unalias(t).(*types.Pointer); ok {
		t = pointer.Elem()
	}
	named, ok := types.Unalias(t).(*types.Named)
	if !ok {
		return false
	}
	object := named.Obj()
	return object.Name() == name && object.Pkg() != nil && object.Pkg().Path() == packagePath
}
