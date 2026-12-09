package googlestyle_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/lintx/googlestyle"
	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/ruletest"
)

const genericID = "generic-package-name"

// rules returns the package's rules.
func rules() []rule.Info {
	const (
		google    = "Google Go Style Guide"
		effective = "Effective Go"
	)
	return []rule.Info{
		{ID: genericID, Source: google + "; Dave Cheney; Bill Kennedy, Ardan Labs (Ultimate Go, Service)", Summary: "a package is named for what it provides, never with a generic word"},
		{ID: "no-get-prefix", Source: google, Summary: "getters are named X, not GetX"},
		{ID: "duration-type", Source: google, Summary: "durations are time.Duration, never a bare number such as timeoutSecs"},
		{ID: "constructor-name", Source: effective, Summary: "a constructor of type T is named NewT, or New for the package's own type"},
		{ID: "test-table-driven", Source: google, Summary: "prefer table-driven tests for many inputs to the same logic"},
		{ID: "test-compare-cmp", Source: google, Summary: "compare structs with cmp.Diff and protos with protocmp, not hand-written field checks"},
		{ID: "no-assertion-library", Source: google, Summary: "no assertion libraries in tests"},
		{ID: "errorf-wrap-last", Source: google, Summary: "put %w at the end: \"...: %w\""},
		{ID: "error-compare-is", Source: google, Summary: "compare errors with errors.Is and errors.As, never == or a type assertion"},
		{ID: "error-typed-nil", Source: google, Summary: "do not return a typed nil pointer as an error"},
		{ID: "init-only-for-setup", Source: effective, Summary: "use init only for initialization that declarations cannot express"},
		{ID: "mutable-globals", Source: google, Summary: "no mutable package-level variables"},
		{ID: "must-functions", Source: google, Summary: "a Must function panics on failure and is called only at package initialization or in tests"},
		{ID: "no-library-panic", Source: effective, Summary: "keep panic out of library code; return errors"},
		{ID: "no-constructor-goroutine", Source: google, Summary: "do not spawn goroutines in constructors or init"},
		{ID: "format-quote-verb", Source: google, Summary: "use %q for strings that need quoting"},
		{ID: "channel-direction", Source: google, Summary: "channel parameters are directional when the function only sends or only receives"},
		{ID: "unexported-default", Source: google, Summary: "unexported is the default; export only what other packages use"},
	}
}

// TestAnalyzers runs every rule but the generic-name rule, which has tests of
// its own, over the testdata packages under the directory named after the
// rule. One load covers them all: a router analyzer runs, for each package,
// the rule its directory names.
func (s *googlestyleSuite) TestAnalyzers() {
	t := s.T()
	byName := map[string]*analysis.Analyzer{}
	var facts []analysis.Fact
	for _, a := range googlestyle.NewAnalyzers() {
		byName[a.Name] = a
		facts = append(facts, a.FactTypes...)
	}
	var patterns []string
	for _, entry := range rules() {
		if entry.ID != genericID {
			patterns = append(patterns, entry.ID+"/...")
		}
	}
	router := &analysis.Analyzer{
		Name: "router",
		Doc:  "runs the rule each testdata package exercises",
		// The rules' facts, so that a rule's facts flow from a testdata
		// package to the testdata packages that import it.
		FactTypes: facts,
		Run: func(pass *analysis.Pass) (any, error) {
			path := strings.TrimSuffix(strings.TrimSuffix(pass.Pkg.Path(), ".test"), "_test")
			directory, _, _ := strings.Cut(path, "/")
			analyzer, ok := byName[rule.AnalyzerName(directory)]
			if !ok {
				return nil, nil // a package the testdata packages import
			}
			return analyzer.Run(pass)
		},
	}
	analysistest.Run(t, analysistest.TestData(), router, patterns...)
}

func (s *googlestyleSuite) TestTupleCalls() {
	for _, tc := range []struct{ name, rule, pattern string }{
		{"assert method", "duration-type", "tuple-duration/method"},
		{"require function", "duration-type", "tuple-duration/function"},
		{"require guard", "error-typed-nil", "tuple-typed-nil"},
	} {
		s.Run(tc.name, func(s *googlestyleSuite) {
			t := s.T()
			analyzer := ruletest.Analyzer(t, googlestyle.NewAnalyzers, "", tc.rule)
			analysistest.Run(t, analysistest.TestData(), analyzer, tc.pattern)
		})
	}
}

func (s *googlestyleSuite) TestGenericName() {
	t := s.T()
	ruletest.RunCases(t, googlestyle.NewAnalyzers,
		ruletest.Case{Rule: genericID, Settings: `{"exemptPaths": ["generic/models"]}`, Patterns: []string{"generic/types", "generic/models", "generic/okay"}},
		ruletest.Case{Rule: genericID, Settings: `{"names": ["models"]}`, Patterns: []string{"generic/okay", "package-name-form/fine"}},
	)
}

func (s *googlestyleSuite) TestFlags() {
	t := s.T()
	analyzer := googlestyle.NewAnalyzers()[0]
	want := map[string]string{
		"names":       "util,utils,common,helper,helpers,misc,base,types,interfaces,models",
		"exemptPaths": "",
	}
	for name, value := range want {
		if f := analyzer.Flags.Lookup(name); f == nil || f.DefValue != value {
			t.Errorf("flag %s.%s = %v, want default %q", analyzer.Name, name, f, value)
		}
	}
}

// TestMalformedExemptPath checks that a malformed exempt path glob fails
// the analyzer with an error naming the flag, rather than exempting nothing,
// and that a well-formed one does not.
func (s *googlestyleSuite) TestMalformedExemptPath() {
	t := s.T()
	for value, want := range map[string]string{
		"generic/[models": `flag generic_package_name.exemptPaths: glob "generic/[models": segment "[models" is malformed`,
		"generic/models":  "",
	} {
		analyzer := googlestyle.NewAnalyzers()[0]
		if err := analyzer.Flags.Set("exemptPaths", value); err != nil {
			t.Fatal(err)
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, "x.go", "package x", 0)
		if err != nil {
			t.Fatal(err)
		}
		pass := &analysis.Pass{Fset: fset, Files: []*ast.File{file}, Pkg: types.NewPackage("x", "x")}
		_, err = analyzer.Run(pass)
		got := ""
		if err != nil {
			got = err.Error()
		}
		if got != want {
			t.Errorf("exemptPaths %q: error = %q, want %q", value, got, want)
		}
	}
}

func (s *googlestyleSuite) TestAnalyzerDocs() {
	t := s.T()
	ruletest.CheckAnalyzers(t, rules(), googlestyle.Analyzers, "")
}
