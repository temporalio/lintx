// Package rule holds what the rule packages share: rule metadata,
// analyzer names, import paths relative to a module, and path globs.
package rule

import "strings"

// Info describes one rule.
type Info struct {
	// ID is the rule's kebab-case identifier.
	ID string
	// Source names the document or person the rule comes from.
	Source string
	// Summary states the rule in one line.
	Summary string
}

// AnalyzerName converts a rule ID into the name of the analyzer that
// implements it. Analyzer names must be identifiers, so hyphens become
// underscores.
func AnalyzerName(ruleID string) string {
	return strings.ReplaceAll(ruleID, "-", "_")
}

// ImportPath is a package's import path.
type ImportPath string

// Within returns the import path relative to the module path. A package
// outside the module keeps its full path, and the module's root package is
// ".".
func (p ImportPath) Within(modulePath string) string {
	if modulePath == "" {
		return string(p)
	}
	if string(p) == modulePath {
		return "."
	}
	return strings.TrimPrefix(string(p), modulePath+"/")
}
