// Package temporalworkflowcheck reports non-deterministic code in Temporal workflows.
package temporalworkflowcheck

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"regexp"
	"strings"

	"go.temporal.io/sdk/contrib/tools/workflowcheck/determinism"
	"go.temporal.io/sdk/contrib/tools/workflowcheck/workflow"
	"golang.org/x/tools/go/analysis"
)

// Analyzers contains the workflowcheck analyzer.
var Analyzers = []*analysis.Analyzer{newAnalyzer()}

func newAnalyzer() *analysis.Analyzer {
	checker := workflow.NewChecker(workflow.Config{})
	// NewChecker ignores Config.SingleLine in v0.6.0.
	checker.SingleLine = true
	a := checker.NewAnalyzer()
	a.Flags = flag.FlagSet{}
	a.Flags.Func("decls", "JSON object mapping qualified declarations to booleans (true marks non-deterministic)", func(value string) error {
		decls, err := declarations(value)
		if err != nil {
			return err
		}
		checker.Determinism.IdentRefs.SetAll(decls)
		return nil
	})
	a.Flags.Func("skip", "file path regexp or JSON array of regexps to skip", func(value string) error {
		patterns, err := skipPatterns(value)
		if err != nil {
			return err
		}
		checker.Determinism.SkipFiles = append(checker.Determinism.SkipFiles, patterns...)
		return nil
	})
	run := a.Run
	a.Run = func(pass *analysis.Pass) (any, error) {
		// golangci-lint cannot place a package fact from a package with no files.
		if len(pass.Files) == 0 {
			return nil, nil
		}
		return run(pass)
	}
	return a
}

func declarations(value string) (determinism.IdentRefs, error) {
	var values map[string]*bool
	if err := json.Unmarshal([]byte(value), &values); err != nil {
		return nil, fmt.Errorf("parsing declaration overrides: %w", err)
	}
	if values == nil {
		return nil, errors.New("decls must be a JSON object")
	}
	decls := make(determinism.IdentRefs, len(values))
	for name, enabled := range values {
		if enabled == nil {
			return nil, fmt.Errorf("decls entry %q must be true or false", name)
		}
		decls[name] = *enabled
	}
	return decls, nil
}

func skipPatterns(value string) ([]*regexp.Regexp, error) {
	values := []*string{&value}
	if strings.HasPrefix(strings.TrimSpace(value), "[") && json.Valid([]byte(value)) {
		if err := json.Unmarshal([]byte(value), &values); err != nil {
			return nil, fmt.Errorf("parsing skip patterns: %w", err)
		}
	}
	patterns := make([]*regexp.Regexp, 0, len(values))
	for _, pattern := range values {
		if pattern == nil {
			return nil, errors.New("skip entries must be strings")
		}
		re, err := regexp.Compile(*pattern)
		if err != nil {
			return nil, fmt.Errorf("compiling skip pattern %q: %w", *pattern, err)
		}
		patterns = append(patterns, re)
	}
	return patterns, nil
}
