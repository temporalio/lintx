package testconventions

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"github.com/temporalio/lintx/internal/presence"
	"github.com/temporalio/lintx/internal/syntax"
)

// errorAssertions are the testify assertions that a call fails or panics.
func errorAssertions() []string {
	return []string{
		"Error", "ErrorIs", "ErrorAs", "ErrorContains", "EqualError",
		"Panics", "PanicsWithError", "PanicsWithValue",
	}
}

// failures are the testing methods that fail a test.
func failures() []string {
	return []string{"Fatal", "Fatalf", "Error", "Errorf", "FailNow", "Fail"}
}

// assertsRejection reports whether body asserts that something fails: a
// testify error or panic assertion, or an "if err == nil" whose body fails
// the test. A testify Error assertion that only checks that some error
// occurred, which the specificerror analyzer reports, asserts no rejection:
// it passes for the wrong one.
func assertsRejection(info *types.Info, body *ast.BlockStmt) bool {
	unspecific := map[*ast.CallExpr]bool{}
	for _, assertion := range presence.Unspecific(info, body) {
		unspecific[assertion.Call] = true
	}
	found := false
	ast.Inspect(body, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.CallExpr:
			found = found || isErrorAssertion(info, node) && !unspecific[node]
		case *ast.IfStmt:
			found = found || failsOnNilError(info, node)
		}
		return !found
	})
	return found
}

func isErrorAssertion(info *types.Info, call *ast.CallExpr) bool {
	return isAssertionIn(info, call, errorAssertions())
}

// isAssertionIn reports whether call calls a function or method, outside
// package testing, named in names.
func isAssertionIn(info *types.Info, call *ast.CallExpr, names []string) bool {
	callee := calleeOf(info, call)
	if callee == nil || strings.HasPrefix(qualified(callee), testingPackage+dot) {
		return false
	}
	return slices.Contains(names, callee.Name())
}

func failsOnNilError(info *types.Info, statement *ast.IfStmt) bool {
	condition, ok := ast.Unparen(statement.Cond).(*ast.BinaryExpr)
	if !ok || condition.Op != token.EQL || !isNilError(info, condition) {
		return false
	}
	fails := false
	forEachCall(statement.Body, func(call *ast.CallExpr) {
		fails = fails || slices.Contains(failures(), syntax.CalleeName(call))
	})
	return fails
}

func isNilError(info *types.Info, condition *ast.BinaryExpr) bool {
	return nilAgainstError(info, condition.X, condition.Y) || nilAgainstError(info, condition.Y, condition.X)
}

// nilAgainstError reports whether candidate is nil and other is an error.
func nilAgainstError(info *types.Info, candidate, other ast.Expr) bool {
	return info.Types[candidate].IsNil() && types.Identical(info.TypeOf(other), errorType())
}
