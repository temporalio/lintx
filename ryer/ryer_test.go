package ryer_test

import (
	"testing"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/ruletest"
	"github.com/temporalio/lintx/ryer"
)

func TestAnalyzers(t *testing.T) {
	t.Parallel()
	ruletest.RunCases(t, ryer.NewAnalyzers,
		ruletest.Case{Rule: "main-calls-run", Patterns: []string{
			"mainrun/ok", "mainrun/status", "mainrun/bad", "mainrun/norun", "mainrun/lib", "mainrun/nomain",
			"mainrun/noparams", "mainrun/tworesults", "mainrun/wrongresult",
			"mainrun/delegates", "mainrun/delegatesapp", "mainrun/delegateschain", "mainrun/delegatesindex", "mainrun/nodelegate/...",
		}},
		ruletest.Case{Rule: "no-os-globals", Patterns: []string{"osglobals/lib", "osglobals/cmd"}},
		ruletest.Case{Rule: "signal-notify-context", Patterns: []string{
			"notify/inmain", "notify/inrun", "notify/missing", "notify/norun", "notify/notify", "notify/nomain", "notify/lib",
			"notify/generator", "notify/server", "notify/twofiles",
		}},
		ruletest.Case{Rule: "new-server", Patterns: []string{"newserver/ok", "newserver/bad", "newserver/nohttp", "newserver/grpc"}},
		ruletest.Case{Rule: "routes-file", Patterns: []string{"routes/app", "routes/single", "routes/pair"}},
		ruletest.Case{Rule: "middleware-shape", Patterns: []string{"middleware/app"}},
		ruletest.Case{Rule: "json-helpers", Patterns: []string{"jsonhelpers/app", "jsonhelpers/single", "jsonhelpers/pair"}},
		ruletest.Case{Rule: "valid-method", Patterns: []string{"valid/app"}},
		ruletest.Case{Rule: "line-of-sight", Patterns: []string{"sight/lib"}},
		ruletest.Case{Rule: "test-through-run", Patterns: []string{
			"testrun/tested", "testrun/untested", "testrun/notests", "testrun/norun", "testrun/lib",
		}},
	)
}

func TestSettings(t *testing.T) {
	t.Parallel()
	ruletest.RunCases(t, ryer.NewAnalyzers,
		ruletest.Case{Rule: "main-calls-run", Settings: `{"function": "start"}`, Patterns: []string{"mainrun/custom"}},
		ruletest.Case{Rule: "routes-file", Settings: `{"file": "routing.go"}`, Patterns: []string{"routes/custom"}},
	)
}

func TestSharedFunctionFlag(t *testing.T) {
	t.Parallel()
	for _, ruleID := range []string{"main-calls-run", "signal-notify-context", "test-through-run"} {
		analyzer := ruletest.Analyzer(t, ryer.NewAnalyzers, "", ruleID)
		if f := analyzer.Flags.Lookup("function"); f == nil || f.DefValue != "run" {
			t.Errorf("%s: flag function = %v, want one defaulting to run", ruleID, f)
		}
	}
}

func TestAnalyzersDocumented(t *testing.T) {
	t.Parallel()
	service, tricks := `Mat Ryer, "How I write HTTP services in Go after 13 years"`, `Mat Ryer, "Idiomatic Go tricks"`
	rules := []rule.Info{
		{ID: "main-calls-run", Source: service, Summary: "main only calls run(ctx, args, getenv, stdin, stdout, stderr) and exits non-zero on error"},
		{ID: "no-os-globals", Source: service, Summary: "outside main, don't touch os.Args, os.Getenv, os.Stdin, os.Stdout or os.Stderr; use the injected values"},
		{ID: "signal-notify-context", Source: service, Summary: "handle termination with signal.NotifyContext in run"},
		{ID: "new-server", Source: service, Summary: "NewServer takes every dependency as an argument and returns an http.Handler"},
		{ID: "routes-file", Source: service, Summary: "all routes are registered in one routes.go file"},
		{ID: "middleware-shape", Source: service, Summary: "middleware has the form func(http.Handler) http.Handler"},
		{ID: "json-helpers", Source: service, Summary: "JSON is encoded and decoded through shared generic helpers, not inline in each handler"},
		{ID: "valid-method", Source: service, Summary: "request types validate themselves with Valid(ctx) map[string]string"},
		{ID: "line-of-sight", Source: tricks, Summary: "line of sight: the happy path stays at the left margin"},
		{ID: "test-through-run", Source: service, Summary: "tests drive the program through run() end to end"},
	}
	ruletest.CheckAnalyzers(t, rules, ryer.Analyzers, "Mat Ryer")
}
