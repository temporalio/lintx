package cheney_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/lintx/cheney"
	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/ruletest"
)

const wrapRule = "wrap-errors"

type cheneySuite struct {
	parallelsuite.Suite[*cheneySuite]
}

func TestCheneyExternal(t *testing.T) {
	parallelsuite.Run(t, &cheneySuite{})
}

func (s *cheneySuite) TestDesignRules() {
	t := s.T()
	ruletest.RunCasesOnce(t, cheney.NewAnalyzers,
		ruletest.Case{Rule: "no-type-in-name", Patterns: []string{"typeinname"}},
		ruletest.Case{Rule: "consistent-parameter-names", Patterns: []string{"consistentnames"}},
		ruletest.Case{Rule: "distinct-adjacent-parameters", Patterns: []string{"distinctparams", "distinctdep"}},
		ruletest.Case{Rule: "comment-why-not-what", Patterns: []string{"commentwhy"}},
		ruletest.Case{Rule: "rewrite-not-apologize", Patterns: []string{"apology"}},
		ruletest.Case{Rule: "name-not-comment", Patterns: []string{"longvarcomment"}},
		ruletest.Case{Rule: "return-early", Patterns: []string{"earlyreturn"}},
		ruletest.Case{Rule: "no-nil-arguments", Patterns: []string{"nilargs"}},
		ruletest.Case{Rule: "variadic-parameters", Patterns: []string{"variadic", "variadicmain", "variadictested"}},
		ruletest.Case{Rule: "narrow-parameters", Patterns: []string{"narrowparams"}},
		ruletest.Case{Rule: "useful-zero-value", Patterns: []string{"zerovalue"}},
		ruletest.Case{Rule: "functional-options", Patterns: []string{"functionaloptions"}},
	)
}

func (s *cheneySuite) TestErrorAndConcurrencyRules() {
	t := s.T()
	ruletest.RunCasesOnce(t, cheney.NewAnalyzers,
		ruletest.Case{Rule: "info-debug-only", Patterns: []string{"infodebug"}},
		ruletest.Case{Rule: "handle-errors-once", Patterns: []string{"handleonce", "handlebranch"}},
		ruletest.Case{Rule: wrapRule, Patterns: []string{"wraperrors"}},
		ruletest.Case{Rule: "no-error-text-inspection", Patterns: []string{"errortext"}},
		ruletest.Case{Rule: "no-exported-sentinel-errors", Patterns: []string{"exportedsentinels"}},
		ruletest.Case{Rule: "assert-error-behaviour", Patterns: []string{"assertbehaviour"}},
		ruletest.Case{Rule: "goroutine-exit", Patterns: []string{"goroutinestops", "goroutineexit"}},
		ruletest.Case{Rule: "synchronous-api", Patterns: []string{"synchronousapi"}},
		ruletest.Case{Rule: "no-self-wait", Patterns: []string{"selfwait"}},
		ruletest.Case{Rule: "no-nil-channel", Patterns: []string{"nilchannel"}},
		ruletest.Case{Rule: "sender-closes", Patterns: []string{"sendercloses"}},
	)
}

func (s *cheneySuite) TestConfiguredPackageRules() {
	t := s.T()
	ruletest.RunCasesOnce(t, cheney.NewAnalyzers,
		ruletest.Case{Rule: wrapRule, Settings: `{"extraIgnoreSigs": ["wrapdep.NewNotFound("]}`, Patterns: []string{"wrapextra"}},
		ruletest.Case{Rule: wrapRule, Settings: `{"ignoreSigs": ["wrapdep.New"]}`, Patterns: []string{"wrapreplace"}},
	)
}

func (s *cheneySuite) TestConsistentNamesInModule() {
	t := s.T()
	loaded := ruletest.LoadModule(t, filepath.Join(analysistest.TestData(), "modnames"))
	ruletest.Run(t, loaded, ruletest.Analyzer(t, cheney.NewAnalyzers, "", "consistent-parameter-names"), "example.com/modnames/b")
}

func (s *cheneySuite) TestWrapErrorsInModule() {
	t := s.T()
	loaded := ruletest.LoadModule(t, filepath.Join(analysistest.TestData(), "modwrap"))
	ruletest.Run(t, loaded, ruletest.Analyzer(t, cheney.NewAnalyzers, "", wrapRule), "example.com/modwrap/b")
}

func (s *cheneySuite) TestAnalyzers() {
	t := s.T()
	const source = "Dave Cheney"
	info := func(id, summary string) rule.Info {
		return rule.Info{ID: id, Source: source, Summary: summary}
	}
	rules := []rule.Info{
		info("no-type-in-name", "don't name variables after their types"),
		info("consistent-parameter-names", "don't change a variable's name between functions for the same concept"),
		info("distinct-adjacent-parameters", "APIs must be hard to misuse: no two adjacent parameters of the same type"),
		info("comment-why-not-what", "comments explain why, not what"),
		info("rewrite-not-apologize", "don't comment bad code; rewrite it"),
		info("name-not-comment", "a better name for a variable is hiding in its comment"),
		info("return-early", "return early: guard clauses, not nested ifs"),
		info("no-nil-arguments", "don't take nil as a meaningful argument"),
		info("variadic-parameters", "prefer variadic ...T over []T parameters when callers usually pass a few items"),
		info("narrow-parameters", "functions require only the behaviour they use: accept the narrowest interface"),
		info("useful-zero-value", "make the zero value useful"),
		info("functional-options", "use functional options for optional configuration"),
		info("info-debug-only", "use only two log levels, Info and Debug"),
		{ID: "handle-errors-once", Source: source + "; Bill Kennedy, Ardan Labs (Ultimate Go, Service)", Summary: "handle an error once: either log it or return it, never both"},
		info(wrapRule, "wrap errors with context when returning them up a layer"),
		info("no-error-text-inspection", "never inspect err.Error() text"),
		info("no-exported-sentinel-errors", "avoid sentinel errors as API"),
		info("assert-error-behaviour", "assert errors for behaviour, not type"),
		{ID: "goroutine-exit", Source: source + "; Go Code Review Comments", Summary: "never start a goroutine without knowing when it will stop"},
		info("synchronous-api", "leave concurrency to the caller: exported functions are synchronous"),
		info("no-self-wait", "if a function waits on its own goroutine, do the work directly"),
		info("no-nil-channel", "don't send to or receive from a nil channel"),
		info("sender-closes", "only the sender closes a channel"),
	}
	ruletest.CheckAnalyzers(t, rules, cheney.Analyzers, source)
}
