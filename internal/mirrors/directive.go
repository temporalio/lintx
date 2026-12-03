package mirrors

import (
	"slices"
	"strconv"
	"strings"

	"github.com/temporalio/lintx/internal/rule"
)

// colon separates the parts of a position.
const colon = ":"

// Position identifies a location in a file.
type Position struct {
	// File is the file's name.
	File string
	// Line is the 1-based line number, or 0 for the whole file.
	Line int
	// Column is the 1-based column number, or 0 when unknown.
	Column int
}

// String formats the position as file:line:column.
func (p Position) String() string {
	return p.File + colon + strconv.Itoa(p.Line) + colon + strconv.Itoa(p.Column)
}

// Finding is one diagnostic of a rule.
type Finding struct {
	// RuleID identifies the rule.
	RuleID string
	// Pos is where the finding is.
	Pos Position
	// Mirrors lists, when not empty, the checks of other linters that report
	// this very finding, a subset of the rule's mirrors. Suppression comments
	// written for other linters then suppress the finding only when, together,
	// they silence every one of these checks, as each of those linters would
	// still report it otherwise. When it is empty, a suppression comment for
	// any check the rule mirrors suppresses the finding.
	Mirrors []rule.Mirror
}

// DirectiveScope says which findings a suppression directive covers.
type DirectiveScope int

// The scopes a directive can have.
const (
	// LineScope covers findings on the directive's line and the next line.
	LineScope DirectiveScope = iota
	// FileScope covers every finding in the directive's file.
	FileScope
	// RangeScope covers findings from the directive's line through its
	// EndLine.
	RangeScope
)

// Directive is a suppression comment written for another linter, over the
// rules that mirror the checks it silences.
type Directive struct {
	// Pos is where the directive is written.
	Pos Position
	// Rules lists the suppressed rule IDs.
	Rules []string
	// Reason is the directive's text.
	Reason string
	// Scope says which findings the directive covers.
	Scope DirectiveScope
	// EndLine is the last line a RangeScope directive covers.
	EndLine int
	// Borrowed reports that the directive was written for another linter.
	// Every directive of this package is.
	Borrowed bool
	// Silences lists the checks of other linters the directive silences, as
	// the catalog's rules name them. A finding that names the checks that
	// report it is suppressed only when the directives covering it silence
	// every one of those checks; see [Finding.Mirrors].
	Silences []rule.Mirror
}

// Covers reports whether the directive suppresses the finding.
func (d Directive) Covers(finding Finding) bool {
	if d.Pos.File != finding.Pos.File || !slices.Contains(d.Rules, finding.RuleID) {
		return false
	}
	switch d.Scope {
	case FileScope:
		return true
	case RangeScope:
		return finding.Pos.Line >= d.Pos.Line && finding.Pos.Line <= d.EndLine
	default:
		return finding.Pos.Line == d.Pos.Line || finding.Pos.Line == d.Pos.Line+1
	}
}

// Suppressed reports whether directives suppress a finding. A finding that
// names the checks reporting it is suppressed by directives written for
// other linters only when they silence every one of those checks.
func Suppressed(finding Finding, directives []Directive) bool {
	covered := false
	var silenced []rule.Mirror
	for _, directive := range directives {
		if !directive.Covers(finding) {
			continue
		}
		if directive.Borrowed && len(finding.Mirrors) > 0 {
			silenced = append(silenced, directive.Silences...)
			continue
		}
		covered = true
	}
	return covered || len(finding.Mirrors) > 0 && !slices.ContainsFunc(finding.Mirrors, func(m rule.Mirror) bool {
		return !slices.Contains(silenced, m)
	})
}

// mirrorsCategory starts the category of a diagnostic that names the checks
// reporting it.
const mirrorsCategory = "mirrors="

// Category returns the category an analyzer gives a diagnostic to record
// the checks of other linters that report it; see [Finding.Mirrors].
func Category(mirrors ...rule.Mirror) string {
	names := make([]string, 0, len(mirrors))
	for _, mirror := range mirrors {
		names = append(names, mirror.Linter+colon+mirror.Check)
	}
	return mirrorsCategory + strings.Join(names, ",")
}

// ParseCategory returns the checks a diagnostic category made by [Category]
// names, and nil for any other category.
func ParseCategory(category string) []rule.Mirror {
	list, ok := strings.CutPrefix(category, mirrorsCategory)
	if !ok {
		return nil
	}
	var mirrors []rule.Mirror
	for name := range strings.SplitSeq(list, ",") {
		linter, check, _ := strings.Cut(name, colon)
		mirrors = append(mirrors, rule.Mirror{Linter: linter, Check: check})
	}
	return mirrors
}
