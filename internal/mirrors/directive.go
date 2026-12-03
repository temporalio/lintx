package mirrors

import "slices"

// Position identifies a location in a file.
type Position struct {
	// File is the file's name.
	File string
	// Line is the 1-based line number.
	Line int
	// Column is the 1-based column number, or 0 when unknown.
	Column int
}

// Finding is one diagnostic of a rule.
type Finding struct {
	// RuleID identifies the rule.
	RuleID string
	// Pos is where the finding is.
	Pos Position
}

// DirectiveScope says which findings a suppression directive covers.
type DirectiveScope int

// The scopes a directive can have.
const (
	// RangeScope covers findings from the directive's line through its
	// EndLine.
	RangeScope DirectiveScope = iota
	// FileScope covers every finding in the directive's file.
	FileScope
)

// Directive is a suppression comment written for another linter, over the
// rules that mirror the checks it silences.
type Directive struct {
	// Pos is where the directive is written.
	Pos Position
	// Rules lists the suppressed rule IDs.
	Rules []string
	// Scope says which findings the directive covers.
	Scope DirectiveScope
	// EndLine is the last line a RangeScope directive covers.
	EndLine int
}

// Covers reports whether the directive suppresses the finding.
func (d Directive) Covers(finding Finding) bool {
	if d.Pos.File != finding.Pos.File || !slices.Contains(d.Rules, finding.RuleID) {
		return false
	}
	if d.Scope == FileScope {
		return true
	}
	return finding.Pos.Line >= d.Pos.Line && finding.Pos.Line <= d.EndLine
}

// Suppressed reports whether any of the directives covers the finding.
func Suppressed(finding Finding, directives []Directive) bool {
	return slices.ContainsFunc(directives, func(d Directive) bool { return d.Covers(finding) })
}
