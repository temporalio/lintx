package googlestyle_test

import (
	"fmt"
	"strings"
	"testing"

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
		{ID: genericID, Source: google + "; Dave Cheney; Bill Kennedy, Ardan Labs (Ultimate Go, Service)", Summary: "no package named util, common, helpers, misc, base, types, interfaces or models"},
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
func TestAnalyzers(t *testing.T) {
	t.Parallel()
	byName := map[string]*analysis.Analyzer{}
	for _, a := range googlestyle.NewAnalyzers() {
		byName[a.Name] = a
	}
	var patterns []string
	for _, info := range rules() {
		if info.ID != genericID {
			patterns = append(patterns, info.ID+"/...")
		}
	}
	router := &analysis.Analyzer{
		Name: "router",
		Doc:  "runs the rule each testdata package exercises",
		Run: func(pass *analysis.Pass) (any, error) {
			path := strings.TrimSuffix(strings.TrimSuffix(pass.Pkg.Path(), ".test"), "_test")
			directory, _, _ := strings.Cut(path, "/")
			entry, ok := byName[rule.AnalyzerName(directory)]
			if !ok {
				return nil, fmt.Errorf("no rule for testdata package %s", pass.Pkg.Path())
			}
			return entry.Run(pass)
		},
	}
	analysistest.Run(t, analysistest.TestData(), router, patterns...)
}

func TestGenericName(t *testing.T) {
	t.Parallel()
	ruletest.RunCases(t, googlestyle.NewAnalyzers,
		ruletest.Case{Rule: genericID, Settings: `{"exemptPaths": ["generic/models"]}`, Patterns: []string{"generic/types", "generic/models", "generic/okay"}},
		ruletest.Case{Rule: genericID, Settings: `{"names": ["models"]}`, Patterns: []string{"generic/okay", "package-name-form/fine"}},
	)
}

func TestFlags(t *testing.T) {
	t.Parallel()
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

func TestAnalyzerDocs(t *testing.T) {
	t.Parallel()
	ruletest.CheckAnalyzers(t, rules(), googlestyle.Analyzers, "")
}
