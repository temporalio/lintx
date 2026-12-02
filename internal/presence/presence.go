// Package presence finds Testify assertions that only check that an error
// occurred, which pass for any rejection including the wrong one. Other
// uses of the same value count as evidence that the test checks it, except
// for presence and size checks such as NoError, Nil, Empty and Len.
package presence

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/types/typeutil"
)

var (
	// assertionPackages declare the assertion functions and methods.
	assertionPackages = map[string]bool{
		"github.com/stretchr/testify/require": true,
		"github.com/stretchr/testify/assert":  true,
	}
	// weakAssertions pass for any rejection and are reported.
	weakAssertions = map[string]bool{"Error": true, "NotNil": true, "NotEmpty": true}
	// presenceAssertions check presence or size only; they do not count as identifying uses.
	presenceAssertions = map[string]bool{"NoError": true, "Nil": true, "Empty": true, "Len": true}
)

// Assertion is a presence-only assertion whose checked error has no
// identifying use.
type Assertion struct {
	// Call is the assertion.
	Call *ast.CallExpr
	// Name is the assertion's name, such as Error or NotNilf.
	Name string
}

// Unspecific returns the assertions in body, including in literal callbacks,
// that check only that an error occurred: Error, NotNil and NotEmpty, and
// their f forms, of testify's assert and require, on a value with no
// identifying use, or on a call's result.
func Unspecific(info *types.Info, body *ast.BlockStmt) []Assertion {
	flow := errorFlow{
		info:     info,
		initial:  make(valueSet),
		neutral:  make(map[ast.Expr]bool),
		receive:  make(map[*ast.AssignStmt]bool),
		checks:   make(map[*ast.CallExpr]errorCheck),
		observed: make(valueSet),
	}
	assertions := flow.collect(body)
	if len(flow.initial) > 0 {
		flow.scan(body, flow.initial)
	}
	var found []Assertion
	for _, a := range assertions {
		if _, inline := ast.Unparen(a.arg).(*ast.CallExpr); inline || flow.unobserved(a.call) {
			found = append(found, Assertion{Call: a.call, Name: a.name})
		}
	}
	return found
}

// assertion is a presence-only assertion call and the result it checks.
type assertion struct {
	call *ast.CallExpr
	name string
	arg  ast.Expr
	weak bool
}

// presenceAssertion returns call as an assertion from presenceAssertions or weakAssertions.
func presenceAssertion(info *types.Info, call *ast.CallExpr) (assertion, bool) {
	fn, ok := typeutil.Callee(info, call).(*types.Func)
	if !ok || fn.Pkg() == nil || !assertionPackages[fn.Pkg().Path()] {
		return assertion{}, false
	}
	name := fn.Name()
	baseName := strings.TrimSuffix(name, "f")
	weak := weakAssertions[baseName]
	if !weak && !presenceAssertions[baseName] {
		return assertion{}, false
	}
	index := 1
	if selector, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok {
		if selection := info.Selections[selector]; selection != nil && selection.Kind() == types.MethodVal {
			index = 0
		}
	}
	if len(call.Args) <= index {
		return assertion{}, false
	}
	return assertion{call: call, name: name, arg: call.Args[index], weak: weak}, true
}
