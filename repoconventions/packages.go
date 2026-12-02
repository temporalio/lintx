package repoconventions

import (
	"go/ast"
	"go/token"
	"slices"
	"strings"

	"github.com/temporalio/lintx/internal/rule"
	"golang.org/x/tools/go/analysis"
)

// rapidPath is the import path of the property-testing library.
const rapidPath = "pgregory.net/rapid"

// nilName is the predeclared identifier nil.
const nilName = "nil"

// directory is the parsed Go files of one directory.
type directory struct {
	path  string
	code  []parsed
	tests []parsed
}

// logic returns the first file that has a function with logic over inputs,
// if any. A test-support file, which imports a test library, is harness,
// not logic under test. A function without parameters or a receiver, such
// as main, init or a code generator reflecting over one fixed type, has no
// input for a property to draw: the skill's properties all hold "for any
// input", and a computation over fixed data is one example, not a property.
func (d directory) logic() (parsed, bool) {
	for _, file := range d.code {
		if file.importsAny(testLibraries()) != "" {
			continue
		}
		for _, decl := range file.file.Decls {
			if function, ok := decl.(*ast.FuncDecl); ok && function.Body != nil && takesInput(function) && hasLogic(function.Body) {
				return file, true
			}
		}
	}
	return parsed{}, false
}

// takesInput reports whether a function has a receiver or a parameter.
func takesInput(function *ast.FuncDecl) bool {
	return function.Recv != nil || function.Type.Params.NumFields() > 0
}

// computingOperators are the binary operators that compute or order values.
func computingOperators() []token.Token {
	return []token.Token{
		token.ADD, token.SUB, token.MUL, token.QUO, token.REM, token.AND, token.OR, token.XOR,
		token.SHL, token.SHR, token.AND_NOT, token.LSS, token.GTR, token.LEQ, token.GEQ,
	}
}

// hasLogic reports whether a body makes a decision or computes something a
// property could state: a loop, a switch or select, an if other than one
// that propagates an error, or an arithmetic or ordering operator. A body
// that only maps its inputs onto a call and passes errors on has no logic.
func hasLogic(body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.ForStmt, *ast.RangeStmt, *ast.SwitchStmt, *ast.TypeSwitchStmt, *ast.SelectStmt:
			found = true
		case *ast.IfStmt:
			found = !propagatesError(node)
		case *ast.BinaryExpr:
			found = slices.Contains(computingOperators(), node.Op)
		case *ast.IncDecStmt:
			found = true
		}
		return !found
	})
	return found
}

// propagatesError reports whether an if statement only checks an error,
// as in if err != nil { return nil, err }: its condition compares an
// identifier whose name mentions err with nil, and it has no else.
func propagatesError(statement *ast.IfStmt) bool {
	condition, ok := statement.Cond.(*ast.BinaryExpr)
	if !ok || condition.Op != token.NEQ || !isIdent(condition.Y, nilName) || statement.Else != nil {
		return false
	}
	return isErrorName(condition.X)
}

// rapidSettings configures the property-test rule.
type rapidSettings struct {
	// Exclude are globs of directories the rule skips.
	Exclude []rule.Glob `json:"exclude"`
}

// rapidDoc explains what idRapidTests flags.
const rapidDoc = "Flags a package whose directory has a function with logic over inputs but no _test.go file that " +
	"runs a rapid property (calls rapid.Check, rapid.MakeCheck or rapid.MakeFuzz), at the package clause of the first " +
	"file with such a function. A function with logic over inputs has a receiver or a parameter, and a body with a loop, " +
	"a switch or select, an increment or decrement, an arithmetic or ordering operator, or an if other than one that only " +
	"passes on an error (if err != nil without else). Generated files, and files that import a test library, are not " +
	"considered. Directories, by their path relative to the module root, that match one of the exclude globs (setting " +
	"exclude) are skipped. The directory is read from disk, so files the build excludes count too."

// rapidTests returns rule 101's analyzer.
func rapidTests() *analysis.Analyzer {
	return directoryAnalyzer(idRapidTests, rapidDoc, rapidSettings{},
		func(files directoryFiles, settings rapidSettings) []directoryFinding {
			dir := files.directory()
			file, ok := dir.logic()
			if !ok || rule.MatchAny(settings.Exclude, files.path) || slices.ContainsFunc(dir.tests, hasRapidCheck) {
				return nil
			}
			return []directoryFinding{{file: file.name, message: "package " + file.file.Name.Name + " has logic but no " + rapidPath + " property test"}}
		})
}

// hasRapidCheck reports whether a test file runs a rapid property.
func hasRapidCheck(file parsed) bool {
	name := ""
	for _, spec := range file.file.Imports {
		if unquote(spec.Path.Value) == rapidPath {
			name = "rapid"
			if spec.Name != nil {
				name = spec.Name.Name
			}
		}
	}
	found := false
	ast.Inspect(file.file, func(node ast.Node) bool {
		selector, ok := node.(*ast.SelectorExpr)
		if ok && isIdent(selector.X, name) && slices.Contains([]string{"Check", "MakeCheck", "MakeFuzz"}, selector.Sel.Name) {
			found = true
		}
		return !found
	})
	return found
}

// isIdent reports whether expr is the identifier name.
func isIdent(expr ast.Expr, name string) bool {
	ident, ok := expr.(*ast.Ident)
	return ok && ident.Name == name
}

// testLibraries are the import paths, with everything below them, that
// mark a non-test file as test support, such as a shared test suite.
func testLibraries() []string {
	return []string{"testing", "github.com/stretchr/testify"}
}

// isErrorName reports whether expr is an identifier whose name mentions
// err.
func isErrorName(expr ast.Expr) bool {
	ident, ok := expr.(*ast.Ident)
	return ok && strings.Contains(strings.ToLower(ident.Name), "err")
}
