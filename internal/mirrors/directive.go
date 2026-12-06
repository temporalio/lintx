package mirrors

import "slices"

// location identifies a line of a file.
type location struct {
	// File is the file's name.
	File string
	// Line is the 1-based line number.
	Line int
	// Column is the 1-based column number, or 0 when unknown.
	Column int
}

// flagged is one diagnostic of a rule.
type flagged struct {
	// RuleID identifies the rule.
	RuleID string
	// Pos is where the diagnostic is.
	Pos location
}

// suppression is a suppression comment written for another linter, over
// the rules that mirror the checks it silences. It covers lines Pos.Line
// through EndLine.
type suppression struct {
	// Pos is where the comment is written.
	Pos location
	// Rules lists the suppressed rule IDs.
	Rules []string
	// EndLine is the last line the comment covers.
	EndLine int
}

// covers reports whether the comment suppresses the diagnostic.
func (s suppression) covers(diagnostic flagged) bool {
	return s.Pos.File == diagnostic.Pos.File && slices.Contains(s.Rules, diagnostic.RuleID) &&
		diagnostic.Pos.Line >= s.Pos.Line && diagnostic.Pos.Line <= s.EndLine
}

// suppressed reports whether any of the comments covers the diagnostic.
func suppressed(diagnostic flagged, suppressions []suppression) bool {
	return slices.ContainsFunc(suppressions, func(s suppression) bool { return s.covers(diagnostic) })
}
