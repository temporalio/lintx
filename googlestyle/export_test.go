package googlestyle

import "github.com/temporalio/lintx/internal/rule"

// NewAnalyzers returns a new copy of the package's analyzers, whose flags a
// test may set.
var NewAnalyzers = newAnalyzers

// RuleInfos describes the package's rules.
func RuleInfos() []rule.Info { return ruleInfos(rules()) }
