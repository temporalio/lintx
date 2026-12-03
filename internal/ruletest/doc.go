// Package ruletest holds the test harness the rule packages share: loading
// testdata packages once for many analyzers, checking diagnostics against
// want comments, building a rule's analyzer with its flags set, and checking
// a package's analyzers and the suppression comments its rules honour.
package ruletest
