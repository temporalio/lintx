// Package rule holds what the rule packages share: rule metadata,
// the checks of other linters a rule mirrors, analyzer names, import paths
// relative to a module, and path globs.
package rule

import (
	"slices"
	"strings"
)

// Info describes one rule.
type Info struct {
	// ID is the rule's kebab-case identifier.
	ID string
	// Source names the document or person the rule comes from.
	Source string
	// Summary states the rule in one line.
	Summary string
	// Mirrors lists the checks of other linters that the rule reimplements,
	// whose suppression comments suppress the rule too.
	Mirrors []Mirror
}

// The linters whose own suppression comments are honored, by their
// golangci-lint names.
const (
	// Staticcheck is staticcheck, whose own directives are //lint:ignore and
	// //lint:file-ignore.
	Staticcheck = "staticcheck"
	// Revive is revive, whose own directives are //revive:disable and
	// //revive:enable.
	Revive = "revive"
)

// Mirror names a check of another linter that a rule reimplements. The
// suppression comments written for that check suppress the rule too, so a
// codebase's existing, deliberate suppressions keep meaning what they mean.
type Mirror struct {
	// Linter is the linter's name in golangci-lint, such as "staticcheck",
	// "revive" or "protogetter".
	Linter string
	// Check names the check within the linter the way the linter's own
	// directives name it, such as "SA1019" or "unchecked-type-assertion". It
	// is empty when the linter is a single check.
	Check string
}

// Mirroring returns the rule with the mirrored checks added.
func (r Info) Mirroring(mirrors ...Mirror) Info {
	r.Mirrors = append(slices.Clip(r.Mirrors), mirrors...)
	return r
}

// Whole names a linter that is a single check.
func Whole(linter string) Mirror {
	return Mirror{Linter: linter}
}

// Check names a check of a linter.
func Check(linter, check string) Mirror {
	return Mirror{Linter: linter, Check: check}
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
