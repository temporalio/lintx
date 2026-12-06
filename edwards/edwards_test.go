package edwards_test

import (
	"testing"

	"go.temporal.io/testx/parallelsuite"

	"github.com/temporalio/lintx/edwards"
	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/ruletest"
)

const timeoutsRule = "server-timeouts"

type edwardsSuite struct {
	parallelsuite.Suite[*edwardsSuite]
}

func TestEdwards(t *testing.T) {
	parallelsuite.Run(t, &edwardsSuite{})
}

func (s *edwardsSuite) TestAnalyzers() {
	t := s.T()
	ruletest.RunCasesOnce(t, edwards.NewAnalyzers,
		ruletest.Case{Rule: timeoutsRule, Patterns: []string{"timeouts/app", "timeouts/plain"}},
		ruletest.Case{Rule: "no-listen-and-serve", Patterns: []string{"listen/app"}},
		ruletest.Case{Rule: "client-timeout", Patterns: []string{"client/app"}},
		ruletest.Case{Rule: "no-default-mux", Patterns: []string{"mux/app"}},
		ruletest.Case{Rule: "disallow-unknown-fields", Patterns: []string{"decoders/app"}},
		ruletest.Case{Rule: "trailing-json", Patterns: []string{"trailing/app"}},
		ruletest.Case{Rule: "db-context", Patterns: []string{"dbctx/app"}},
		ruletest.Case{Rule: "server-error-helper", Patterns: []string{"errhelper/app", "errhelper/single", "errhelper/twohelpers"}},
		ruletest.Case{Rule: "no-global-dependencies", Patterns: []string{"globals/app"}},
	)
}

func (s *edwardsSuite) TestSettings() {
	t := s.T()
	ruletest.RunCasesOnce(t, edwards.NewAnalyzers,
		ruletest.Case{Rule: timeoutsRule, Settings: `{"fields": ["ReadTimeout"]}`, Patterns: []string{"timeouts/custom"}},
		ruletest.Case{Rule: "no-global-dependencies", Settings: `{"immutableInitializers": ["globals/custom.newHandlers"]}`, Patterns: []string{"globals/custom"}},
	)
}

func (s *edwardsSuite) TestAnalyzersDocumented() {
	t := s.T()
	letsGo, further := `Alex Edwards, "Let's Go"`, `Alex Edwards, "Let's Go Further"`
	rules := []rule.Info{
		{ID: timeoutsRule, Source: letsGo, Summary: "every http.Server sets ReadTimeout, ReadHeaderTimeout, WriteTimeout and IdleTimeout"},
		{ID: "no-listen-and-serve", Source: letsGo, Summary: "no http.ListenAndServe or http.ListenAndServeTLS package functions"},
		{ID: "client-timeout", Source: letsGo, Summary: "no http.Get, http.Post or http.DefaultClient; use a client with a timeout"},
		{ID: "no-default-mux", Source: letsGo, Summary: "no http.Handle or http.HandleFunc on DefaultServeMux; use your own mux"},
		{ID: "disallow-unknown-fields", Source: further, Summary: "JSON decoders of request bodies call DisallowUnknownFields()"},
		{ID: "trailing-json", Source: further, Summary: "after decoding, check for trailing data (a second Decode returns io.EOF)"},
		{ID: "db-context", Source: letsGo, Summary: "database calls use the *Context variants with a deadline"},
		{ID: "server-error-helper", Source: letsGo, Summary: "server errors go through one central helper that logs details and hides them from the client"},
		{ID: "no-global-dependencies", Source: letsGo, Summary: "dependencies live on an application struct, injected rather than global"},
	}
	ruletest.CheckAnalyzers(t, rules, edwards.Analyzers, "Alex Edwards")
}
