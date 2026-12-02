package testconventions

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/setting"
)

// rejectionEntry is one kind of function that needs a test asserting that
// it rejects bad input.
type rejectionEntry struct {
	// Name says what the functions reject, as in "<name> are rejected".
	Name string `json:"name"`
	// Functions matches the names of the functions and methods that need a
	// rejection test.
	Functions string `json:"functions"`
	// Packages, when not empty, matches the import paths of the packages
	// the entry applies to.
	Packages string `json:"packages"`
	// Mention, when not empty, must match the test's name, an identifier
	// in it, or a string literal in it.
	Mention string `json:"mention"`
}

// rejectionSettings lists the kinds of functions that need rejection tests.
type rejectionSettings struct {
	// Entries replaces the default list, which has one entry for illegal
	// state machine transitions.
	Entries []rejectionEntry `json:"entries"`
}

const coverageDoc = `Each of the "entries" names a kind of function that must have a test
asserting that it rejects bad input. By default there is one, illegal
transitions: functions and methods whose name starts with "transition",
ignoring case, in any package; the convention asks that every state machine
have a test asserting that illegal transitions are rejected. Others, such as
code that must reject cycles in a graph or stale writes, are configured as
entries with a name, a "functions" pattern, and optional "packages" and
"mention" patterns.

For an entry, a target is a function or method, declared outside test
files, whose name matches "functions", whose last result is an error, whose
package path matches "packages" (any package when empty), and which can
reject something itself: its body calls an error constructor (a function of
the errors or fmt package, or one named New..., with a single error result),
names a package-level error variable, or builds a value of an error type.
A function that only passes on nil or the errors of the functions it calls
delegates the decision and is not a target; the function that decides is.
A target is covered when
a function in a test file references it, asserts a rejection (a testify
Error, ErrorIs, ErrorAs, ErrorContains, EqualError or Panics family call,
or an "if err == nil" whose body fails the test; an Error call that only
checks that some error occurred, which specificerror reports, does not
count, as it passes for the wrong rejection), and, when "mention" is
set, has a name, identifier or string literal matching "mention".
Unexported targets must be covered by the package's internal tests.
Exported targets must be covered by the external (_test package) tests
when the package has any, and by the internal tests otherwise. Uncovered
targets are flagged.`

func rejectionTestedRule() entry {
	info := rule.Info{
		ID:      "rejection-tested",
		Source:  conventionSource,
		Summary: "code that must reject bad input, such as a state machine's illegal transitions, has a test asserting it does",
	}
	defaults := rejectionSettings{Entries: []rejectionEntry{{Name: "illegal transitions", Functions: `(?i)^transition`}}}
	built := compiledRule(info, coverageDoc, defaults, func(config rejectionSettings) (check, error) {
		checks := make([]coverageCheck, 0, len(config.Entries))
		for _, entry := range config.Entries {
			coverage, err := entry.compile()
			if err != nil {
				return nil, setting.Invalid("entries", fmt.Errorf("entry %q: %w", entry.Name, err))
			}
			checks = append(checks, coverage)
		}
		return func(pass *analysis.Pass) { runCoverage(pass, checks) }, nil
	})
	built.facts = []analysis.Fact{new(rejectsFact)}
	return built
}

// compile compiles an entry's patterns.
func (e rejectionEntry) compile() (coverageCheck, error) {
	coverage := coverageCheck{what: e.Name}
	sources := []struct {
		name    string
		pattern string
		into    **regexp.Regexp
	}{
		{name: "functions", pattern: e.Functions, into: &coverage.functions},
		{name: "packages", pattern: e.Packages, into: &coverage.packages},
		{name: "mention", pattern: e.Mention, into: &coverage.mention},
	}
	for _, source := range sources {
		compiled, err := regexp.Compile(source.pattern)
		if err != nil {
			return coverageCheck{}, fmt.Errorf("%s pattern: %w", source.name, err)
		}
		*source.into = compiled
	}
	return coverage, nil
}

// rejectsFact marks an exported function whose package was analyzed from
// source as a target of the entries it lists, so an external test package,
// which sees only its type, knows it originates errors.
type rejectsFact struct {
	// Entries are the names of the entries the function is a target of.
	Entries []string
}

// AFact marks rejectsFact as an analysis fact.
func (*rejectsFact) AFact() {}

// runCoverage runs each entry's check, and exports one fact for each
// function some entry targets.
func runCoverage(pass *analysis.Pass, checks []coverageCheck) {
	targeted := map[*types.Func]*rejectsFact{}
	var order []*types.Func
	for _, coverage := range checks {
		for _, fn := range coverage.run(pass) {
			if targeted[fn] == nil {
				targeted[fn] = &rejectsFact{}
				order = append(order, fn)
			}
			targeted[fn].Entries = append(targeted[fn].Entries, coverage.what)
		}
	}
	for _, fn := range order {
		pass.ExportObjectFact(fn, targeted[fn])
	}
}

type coverageCheck struct {
	functions *regexp.Regexp
	packages  *regexp.Regexp
	mention   *regexp.Regexp
	what      string
}

// target is a function that needs a rejection test.
type target struct {
	fn  *types.Func
	pos token.Pos
}

// run reports the entry's uncovered targets, and returns the package's
// targets.
func (c coverageCheck) run(pass *analysis.Pass) []*types.Func {
	// A dependency loaded from export data has no files to check.
	if len(pass.Files) == 0 || !c.packages.MatchString(pass.Pkg.Path()) {
		return nil
	}
	var tests []*ast.FuncDecl
	var targets []target
	for _, source := range sourceFiles(pass) {
		for _, decl := range source.file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			if source.testFile {
				tests = append(tests, fn)
			} else if object, isTarget := c.target(pass.TypesInfo.Defs[fn.Name]); isTarget && originatesErrors(pass.TypesInfo, fn.Body) {
				targets = append(targets, target{fn: object, pos: fn.Name.Pos()})
			}
		}
	}
	functions := make([]*types.Func, 0, len(targets))
	for _, candidate := range targets {
		functions = append(functions, candidate.fn)
	}
	if strings.HasSuffix(pass.Pkg.Name(), testPackageTail) {
		c.checkExternal(pass, tests)
		return functions
	}
	internal, external := testKinds(filepath.Dir(pass.Fset.File(pass.Files[0].Pos()).Name()))
	if len(tests) == 0 && internal {
		return functions
	}
	for _, candidate := range targets {
		if external && candidate.fn.Exported() || c.covered(pass.TypesInfo, tests, candidate.fn) {
			continue
		}
		pass.Reportf(candidate.pos, "%s has no test asserting that %s are rejected", candidate.fn.Name(), c.what)
	}
	return functions
}

// target returns object as a function when it needs a rejection test.
func (c coverageCheck) target(object types.Object) (*types.Func, bool) {
	fn, ok := object.(*types.Func)
	if !ok || !c.functions.MatchString(fn.Name()) {
		return nil, false
	}
	results := fn.Signature().Results()
	return fn, results.Len() > 0 && types.Identical(results.At(results.Len()-1).Type(), errorType())
}

// errorType returns the predeclared error type.
func errorType() types.Type {
	return types.Universe.Lookup("error").Type()
}

// isError reports whether values of t, or pointers to them, are errors.
func isError(t types.Type) bool {
	return types.AssignableTo(t, errorType()) || types.AssignableTo(types.NewPointer(t), errorType())
}

// originatesErrors reports whether code under root creates an error rather
// than only passing on the errors of the functions it calls: it calls an
// error constructor, names a package-level error variable, or builds a
// value of an error type.
func originatesErrors(info *types.Info, root ast.Node) bool {
	found := false
	ast.Inspect(root, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.CallExpr:
			found = found || constructsError(info, node)
		case *ast.Ident:
			variable, ok := info.Uses[node].(*types.Var)
			found = found || ok && variable.Parent() == variable.Pkg().Scope() && isError(variable.Type())
		case *ast.CompositeLit:
			found = found || isError(info.TypeOf(node))
		}
		return !found
	})
	return found
}

// constructsError reports whether a call makes a new error: its single
// result is an error and its callee belongs to the errors or fmt package or
// is named New....
func constructsError(info *types.Info, call *ast.CallExpr) bool {
	callee := calleeOf(info, call)
	if callee == nil {
		return false
	}
	results := callee.Signature().Results()
	constructor := slices.Contains([]string{"errors", "fmt"}, packageOf(callee)) || strings.HasPrefix(callee.Name(), "New")
	return constructor && results.Len() == 1 && isError(results.At(0).Type())
}

// checkExternal checks the exported targets of the package an external test
// package tests.
func (c coverageCheck) checkExternal(pass *analysis.Pass, tests []*ast.FuncDecl) {
	tested := strings.TrimSuffix(pass.Pkg.Path(), testPackageTail)
	for _, imported := range pass.Pkg.Imports() {
		if imported.Path() != tested {
			continue
		}
		for _, candidate := range exportedFuncs(imported.Scope()) {
			_, isTarget := c.target(candidate)
			fact := new(rejectsFact)
			if isTarget && pass.ImportObjectFact(candidate, fact) && slices.Contains(fact.Entries, c.what) && !c.covered(pass.TypesInfo, tests, candidate) {
				pass.Reportf(pass.Files[0].Package, "%s has no test asserting that %s are rejected", candidate.Name(), c.what)
			}
		}
	}
}

// exportedFuncs returns a scope's exported functions and the exported
// methods of its named types.
func exportedFuncs(scope *types.Scope) []*types.Func {
	var funcs []*types.Func
	for _, name := range scope.Names() {
		switch object := scope.Lookup(name).(type) {
		case *types.Func:
			funcs = append(funcs, object)
		case *types.TypeName:
			if named, ok := object.Type().(*types.Named); ok {
				for method := range named.Methods() {
					funcs = append(funcs, method)
				}
			}
		}
	}
	var exported []*types.Func
	for _, fn := range funcs {
		if fn.Exported() {
			exported = append(exported, fn)
		}
	}
	return exported
}

func (c coverageCheck) covered(info *types.Info, tests []*ast.FuncDecl, fn *types.Func) bool {
	for _, test := range tests {
		if references(info, test.Body, fn) && assertsRejection(info, test.Body) && c.mentions(test) {
			return true
		}
	}
	return false
}

func references(info *types.Info, root ast.Node, fn *types.Func) bool {
	found := false
	ast.Inspect(root, func(node ast.Node) bool {
		if ident, ok := node.(*ast.Ident); ok {
			used, isFunc := info.Uses[ident].(*types.Func)
			found = found || isFunc && used.Origin() == fn.Origin()
		}
		return !found
	})
	return found
}

func (c coverageCheck) mentions(test *ast.FuncDecl) bool {
	found := false
	ast.Inspect(test, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.Ident:
			found = found || c.mention.MatchString(node.Name)
		case *ast.BasicLit:
			found = found || node.Kind == token.STRING && c.mention.MatchString(node.Value)
		}
		return !found
	})
	return found
}

// testKinds reports whether dir holds internal and external test files. A
// directory that cannot be read holds neither.
func testKinds(dir string) (bool, bool) {
	internal, external := false, false
	// A directory that cannot be read has no tests to account for.
	entries, _ := os.ReadDir(dir)
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), testFileSuffix) {
			continue
		}
		// An unreadable file declares no package and counts as internal.
		content, _ := os.ReadFile(filepath.Join(dir, entry.Name()))
		if externalTestFile(string(content)) {
			external = true
		} else {
			internal = true
		}
	}
	return internal, external
}

// externalTestFile reports whether a Go file declares an external test
// package.
func externalTestFile(content string) bool {
	const (
		lineBreak = "\n"
		space     = " "
	)
	_, clause, _ := strings.Cut(lineBreak+content, lineBreak+"package"+space)
	name, _, _ := strings.Cut(clause, lineBreak)
	name, _, _ = strings.Cut(strings.TrimSpace(name), space)
	return strings.HasSuffix(name, testPackageTail)
}
