package mirrors

import (
	"cmp"
	"go/ast"
	"go/token"
	"math"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/temporalio/lintx/internal/rule"
)

// The syntax of the borrowed directives.
var (
	// nolintPattern is golangci-lint's: the text after the comment marker and
	// any spaces starts with nolint followed by a space, a colon or nothing.
	nolintPattern = regexp.MustCompile(`^nolint( |:|$)`)
	// revivePattern is revive's own directive syntax.
	revivePattern = regexp.MustCompile(`^//[\s]*revive:(enable|disable)(?:-(line|next-line))?(?::([^\s]+))?[\s]*(?: (.+))?$`)
)

// The pieces of directive syntax.
const (
	// staticcheckPrefix starts every staticcheck directive.
	staticcheckPrefix = "//lint:"
	// commentMarker starts a line comment, and a second one ends a
	// golangci-lint directive.
	commentMarker = "//"
	// listSeparator separates the linters, checks or rules a directive names.
	listSeparator = ","
)

// BorrowedDirectives returns the suppression comments in a file that were
// written for golangci-lint, staticcheck or revive, as directives over the
// rules in the catalog that mirror the suppressed checks. Each keeps the
// semantics of the tool it was written for:
//
//   - //nolint, alone or naming linters, covers the lines of its comment
//     group and, when a node starts on the next line in the same column,
//     that whole node. Bare //nolint and //nolint:all cover every rule.
//   - //lint:ignore checks reason covers the first line of the node the
//     comment belongs to, and //lint:file-ignore checks reason covers the
//     file. Checks are case-insensitive globs, and a directive without a
//     reason is ignored, as staticcheck ignores it.
//   - //revive:disable, -line and -next-line, with //revive:enable, switch
//     revive's rules off and on by line. Naming no rule names every rule.
//
// Directives that cover no rule in the catalog are dropped, and the rest are
// sorted by position. Position converts a position in the file into a
// Position.
func BorrowedDirectives(fset *token.FileSet, file *ast.File, catalog []rule.Info, position func(token.Pos) Position) []Directive {
	directives := slices.Concat(
		nolintDirectives(fset, file, catalog, position),
		staticcheckDirectives(fset, file, catalog, position),
		reviveDirectives(fset, file, catalog, position),
	)
	directives = slices.DeleteFunc(directives, func(d Directive) bool { return len(d.Rules) == 0 })
	slices.SortStableFunc(directives, func(a, b Directive) int {
		return cmp.Or(cmp.Compare(a.Pos.Line, b.Pos.Line), cmp.Compare(a.Pos.Column, b.Pos.Column), cmp.Compare(a.EndLine, b.EndLine))
	})
	return directives
}

// silencing is what a directive written for another linter silences: the
// IDs of the rules that mirror a check it names, and the checks themselves,
// as the catalog's rules name them.
type silencing struct {
	rules  []string
	checks []rule.Mirror
}

// mirroring returns what silencing the checks for which match reports true
// silences in the catalog.
func mirroring(catalog []rule.Info, match func(rule.Mirror) bool) silencing {
	var silenced silencing
	for _, info := range catalog {
		matched := slices.DeleteFunc(slices.Clone(info.Mirrors), func(m rule.Mirror) bool { return !match(m) })
		if len(matched) > 0 {
			silenced.rules = append(silenced.rules, info.ID)
			silenced.checks = append(silenced.checks, matched...)
		}
	}
	return silenced
}

// everyRule returns what a directive that silences everything silences: every
// rule and every check the catalog mirrors.
func everyRule(catalog []rule.Info) silencing {
	silenced := mirroring(catalog, func(rule.Mirror) bool { return true })
	silenced.rules = make([]string, 0, len(catalog))
	for _, info := range catalog {
		silenced.rules = append(silenced.rules, info.ID)
	}
	return silenced
}

// borrowed builds a directive covering lines from through to.
func borrowed(pos Position, to int, silenced silencing, text string) Directive {
	return Directive{
		Pos: pos, EndLine: to, Rules: silenced.rules, Silences: silenced.checks,
		Reason: text, Scope: RangeScope, Borrowed: true,
	}
}

// nolintRange is a //nolint comment, with the column and last line of its
// comment group, which decide the node it extends to.
type nolintRange struct {
	directive Directive
	column    int
	line      int
}

func nolintDirectives(fset *token.FileSet, file *ast.File, catalog []rule.Info, position func(token.Pos) Position) []Directive {
	var ranges []nolintRange
	for _, group := range file.Comments {
		for _, comment := range group.List {
			rules, ok := nolintRules(comment.Text, catalog)
			if !ok {
				continue
			}
			line := fset.Position(group.End()).Line
			ranges = append(ranges, nolintRange{
				directive: borrowed(position(group.Pos()), line, rules, comment.Text),
				column:    fset.Position(group.Pos()).Column,
				line:      line,
			})
		}
	}
	if len(ranges) == 0 {
		return nil
	}
	ast.Inspect(file, func(node ast.Node) bool {
		if node == nil {
			return false
		}
		start := fset.Position(node.Pos())
		for i := range ranges {
			if ranges[i].line == start.Line-1 && ranges[i].column == start.Column {
				ranges[i].directive.EndLine = max(ranges[i].directive.EndLine, fset.Position(node.End()).Line)
			}
		}
		return true
	})
	directives := make([]Directive, 0, len(ranges))
	for _, r := range ranges {
		directives = append(directives, r.directive)
	}
	return directives
}

// nolintRules parses a comment the way golangci-lint does and returns what
// it silences.
func nolintRules(comment string, catalog []rule.Info) (silencing, bool) {
	text := strings.TrimLeft(comment, "/ ")
	if !nolintPattern.MatchString(text) {
		return silencing{}, false
	}
	if strings.HasPrefix(text, "nolint:all") || !strings.HasPrefix(text, "nolint:") {
		return everyRule(catalog), true
	}
	text, _, _ = strings.Cut(text, commentMarker)
	var linters []string
	for item := range strings.SplitSeq(strings.TrimPrefix(text, "nolint:"), listSeparator) {
		linter := strings.ToLower(strings.TrimSpace(item))
		if linter == "all" {
			return everyRule(catalog), true
		}
		linters = append(linters, linter)
	}
	return mirroring(catalog, func(m rule.Mirror) bool { return slices.Contains(linters, m.Linter) }), true
}

func staticcheckDirectives(fset *token.FileSet, file *ast.File, catalog []rule.Info, position func(token.Pos) Position) []Directive {
	if !slices.ContainsFunc(file.Comments, hasStaticcheckDirective) {
		return nil
	}
	var directives []Directive
	for node, groups := range ast.NewCommentMap(fset, file, file.Comments) {
		for _, group := range groups {
			for _, comment := range group.List {
				directive, ok := staticcheckDirective(comment.Text, catalog, position(node.Pos()))
				if ok {
					directives = append(directives, directive)
				}
			}
		}
	}
	return directives
}

func hasStaticcheckDirective(group *ast.CommentGroup) bool {
	return slices.ContainsFunc(group.List, func(comment *ast.Comment) bool {
		return strings.HasPrefix(comment.Text, staticcheckPrefix)
	})
}

// staticcheckArguments is how many arguments staticcheck requires of an
// ignore directive: the checks and at least one word of reason.
const staticcheckArguments = 2

// staticcheckDirective parses a comment the way staticcheck does. The
// position is that of the node the comment belongs to.
func staticcheckDirective(comment string, catalog []rule.Info, pos Position) (Directive, bool) {
	rest, ok := strings.CutPrefix(comment, staticcheckPrefix)
	if !ok {
		return Directive{}, false
	}
	fields := strings.Split(rest, " ")
	command, arguments := fields[0], fields[1:]
	if (command != "ignore" && command != "file-ignore") || len(arguments) < staticcheckArguments {
		return Directive{}, false
	}
	checks := strings.Split(strings.ToLower(arguments[0]), listSeparator)
	rules := mirroring(catalog, func(m rule.Mirror) bool {
		return m.Linter == rule.Staticcheck && slices.ContainsFunc(checks, func(check string) bool {
			// A malformed pattern matches nothing, as in staticcheck.
			matched, _ := path.Match(check, strings.ToLower(m.Check))
			return matched
		})
	})
	directive := borrowed(pos, pos.Line, rules, comment)
	if command == "file-ignore" {
		directive.Scope = FileScope
	}
	return directive, true
}

// The submatches of revivePattern.
const (
	reviveAction   = 1
	reviveModifier = 2
	reviveRules    = 3
)

// reviveSwitch is one revive directive's effect on one rule.
type reviveSwitch struct {
	enable bool
	line   int
}

// reviveState records how revive's directives in a file switch each rule
// off and on, in the order the rules are first named.
type reviveState struct {
	names    []string
	switches map[string][]reviveSwitch
}

// toggle switches the rule on or off at the line and reports whether that
// changed anything. As in revive, switching a rule to the state it is
// already in does nothing.
func (s *reviveState) toggle(name string, change reviveSwitch) bool {
	history, known := s.switches[name]
	if !known {
		s.names = append(s.names, name)
	}
	if (len(history) == 0 || history[len(history)-1].enable) == change.enable {
		return false
	}
	s.switches[name] = append(history, change)
	return true
}

// apply records one directive's effect on one rule. A -line or -next-line
// directive switches the rule for that one line only.
func (s *reviveState) apply(name, modifier string, change reviveSwitch) {
	if modifier == "" {
		s.toggle(name, change)
		return
	}
	if modifier == "next-line" {
		change.line++
	}
	if s.toggle(name, change) {
		s.toggle(name, reviveSwitch{enable: !change.enable, line: change.line})
	}
}

// directives returns a directive for each stretch of lines in which a rule
// is switched off. A rule that is never switched back on stays off to the
// end of the file.
func (s *reviveState) directives(file string, catalog []rule.Info) []Directive {
	var directives []Directive
	for _, name := range s.names {
		rules := mirroring(catalog, func(m rule.Mirror) bool { return m.Linter == rule.Revive && m.Check == name })
		for _, change := range s.switches[name] {
			if change.enable {
				directives[len(directives)-1].EndLine = change.line
				continue
			}
			start := Position{File: file, Line: change.line}
			directives = append(directives, borrowed(start, math.MaxInt32, rules, "revive:disable:"+name))
		}
	}
	return directives
}

func reviveDirectives(fset *token.FileSet, file *ast.File, catalog []rule.Info, position func(token.Pos) Position) []Directive {
	state := reviveState{switches: map[string][]reviveSwitch{}}
	for _, group := range file.Comments {
		line := fset.Position(group.End()).Line
		for _, comment := range group.List {
			match := revivePattern.FindStringSubmatch(comment.Text)
			if match == nil {
				continue
			}
			change := reviveSwitch{enable: match[reviveAction] == "enable", line: line}
			for _, name := range reviveNames(match[reviveRules], catalog) {
				state.apply(name, match[reviveModifier], change)
			}
		}
	}
	return state.directives(position(file.Pos()).File, catalog)
}

// reviveNames returns the revive rules a directive names: the listed ones,
// or every revive rule the catalog mirrors when it lists none.
func reviveNames(list string, catalog []rule.Info) []string {
	var names []string
	for name := range strings.SplitSeq(list, listSeparator) {
		if name = strings.Trim(name, "\n"); name != "" {
			names = append(names, name)
		}
	}
	if len(names) > 0 {
		return names
	}
	for _, info := range catalog {
		for _, mirror := range info.Mirrors {
			if mirror.Linter == rule.Revive && !slices.Contains(names, mirror.Check) {
				names = append(names, mirror.Check)
			}
		}
	}
	return names
}
