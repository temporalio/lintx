// Package ruletest holds the test harness the rule packages share: loading
// testdata packages once for many analyzers, checking diagnostics against
// want comments, finding a rule's analyzer, and checking a package's
// catalog against its analyzers.
//
// It exists only for tests, so every file is built only with the test_dep
// tag.
package ruletest
