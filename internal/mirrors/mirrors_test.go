package mirrors_test

import (
	"go/parser"
	"go/token"
	"math"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/temporalio/lintx/internal/mirrors"
	"github.com/temporalio/lintx/internal/rule"
)

// borrowedCatalog has a rule for each kind of mirror, and one rule that
// mirrors nothing.
func borrowedCatalog() []rule.Info {
	return []rule.Info{
		rule.Info{ID: "deprecated"}.Mirroring(rule.Mirror{Linter: rule.Staticcheck, Check: "SA1019"}),
		rule.Info{ID: "naming"}.Mirroring(
			rule.Mirror{Linter: rule.Staticcheck, Check: "ST1003"},
			rule.Mirror{Linter: "stylecheck", Check: "ST1003"},
		),
		rule.Info{ID: "assertion"}.Mirroring(rule.Mirror{Linter: rule.Revive, Check: "unchecked-type-assertion"}),
		rule.Info{ID: "exported"}.Mirroring(rule.Mirror{Linter: rule.Revive, Check: "exported"}),
		rule.Info{ID: "getter"}.Mirroring(rule.Mirror{Linter: "protogetter"}),
		{ID: "own"},
	}
}

// borrowedIn parses the source and returns its borrowed directives.
func borrowedIn(t *testing.T, source string) []mirrors.Directive {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "f.go", source, parser.ParseComments)
	if err != nil {
		t.Fatalf("ParseFile() error = %v", err)
	}
	return mirrors.BorrowedDirectives(fset, file, borrowedCatalog(), positionIn(fset))
}

func positionIn(fset *token.FileSet) func(token.Pos) mirrors.Position {
	return func(pos token.Pos) mirrors.Position {
		position := fset.Position(pos)
		return mirrors.Position{File: position.Filename, Line: position.Line, Column: position.Column}
	}
}

// span describes a borrowed range directive by its lines and rules.
type span struct {
	From, To int
	Rules    string
	Scope    mirrors.DirectiveScope
}

func spans(directives []mirrors.Directive) []span {
	got := make([]span, 0, len(directives))
	for _, d := range directives {
		if !d.Borrowed || d.Pos.File != "f.go" {
			got = append(got, span{Rules: "not borrowed from f.go"})
			continue
		}
		got = append(got, span{From: d.Pos.Line, To: d.EndLine, Rules: strings.Join(d.Rules, ","), Scope: d.Scope})
	}
	return got
}

const everyRule = "deprecated,naming,assertion,exported,getter,own"

func TestBorrowedNolint(t *testing.T) {
	t.Parallel()
	got := borrowedIn(t, `package p

func f() {
	_ = 1 //nolint:protogetter // reason
	//nolint:staticcheck
	g(
		1,
	)
	_ = 2 // nolint
	_ = 3 //nolint:all
	_ = 4 //nolint:gocritic
	_ = 5 //nolint: Revive , protogetter // why
	_ = 6 // nolintx
	_ = 7 //nolint:gocritic,ALL
	_ = 8 /* nolint:stylecheck */
}

func g(int) {}
`)
	want := []span{
		{From: 4, To: 4, Rules: "getter", Scope: mirrors.RangeScope},
		{From: 5, To: 8, Rules: "deprecated,naming", Scope: mirrors.RangeScope},
		{From: 9, To: 9, Rules: everyRule, Scope: mirrors.RangeScope},
		{From: 10, To: 10, Rules: everyRule, Scope: mirrors.RangeScope},
		{From: 12, To: 12, Rules: "assertion,exported,getter", Scope: mirrors.RangeScope},
		{From: 14, To: 14, Rules: everyRule, Scope: mirrors.RangeScope},
	}
	if diff := cmp.Diff(want, spans(got)); diff != "" {
		t.Errorf("BorrowedDirectives() mismatch (-want +got):\n%s", diff)
	}
}

func TestBorrowedNolintExtendsOnlyToANodeInTheSameColumn(t *testing.T) {
	t.Parallel()
	got := borrowedIn(t, `package p

func f() {
	//nolint:protogetter
		_ = g(
		1,
	)
	_ = g(
		1,
	) //nolint:protogetter
	_ = g(
		1,
	)
}

func g(int) int { return 0 }
`)
	want := []span{
		{From: 4, To: 4, Rules: "getter", Scope: mirrors.RangeScope},
		{From: 10, To: 10, Rules: "getter", Scope: mirrors.RangeScope},
	}
	if diff := cmp.Diff(want, spans(got)); diff != "" {
		t.Errorf("BorrowedDirectives() mismatch (-want +got):\n%s", diff)
	}
}

func TestBorrowedNolintDocCommentCoversTheDeclaration(t *testing.T) {
	t.Parallel()
	got := borrowedIn(t, `package p

// F does nothing.
//
//nolint:staticcheck // the reason
func F() {
	_ = 1
}
`)
	want := []span{{From: 3, To: 8, Rules: "deprecated,naming", Scope: mirrors.RangeScope}}
	if diff := cmp.Diff(want, spans(got)); diff != "" {
		t.Errorf("BorrowedDirectives() mismatch (-want +got):\n%s", diff)
	}
}

func TestBorrowedStaticcheck(t *testing.T) {
	t.Parallel()
	got := borrowedIn(t, `package p

//lint:file-ignore ST1003 reason

func f() {
	//lint:ignore SA1019 reason here
	_ = g(
		1,
	)
	//lint:ignore SA1019
	_ = 8
	//lint:ignore sa* two words
	_ = 9
	//lint:other SA1019 reason
	_ = 10
	// lint:ignore SA1019 reason
	_ = 11
	_ = 12 //lint:ignore SA1019,ST1003 trailing
`+"\t//lint:ignore SA1019 \n"+`	_ = 13
	//lint:ignore U1000 nothing mirrors this
	_ = 14
}

func g(int) int { return 0 }
`)
	want := []span{
		{From: 5, To: 5, Rules: "naming", Scope: mirrors.FileScope},
		{From: 7, To: 7, Rules: "deprecated", Scope: mirrors.RangeScope},
		{From: 13, To: 13, Rules: "deprecated", Scope: mirrors.RangeScope},
		{From: 18, To: 18, Rules: "deprecated,naming", Scope: mirrors.RangeScope},
		{From: 20, To: 20, Rules: "deprecated", Scope: mirrors.RangeScope},
	}
	if diff := cmp.Diff(want, spans(got)); diff != "" {
		t.Errorf("BorrowedDirectives() mismatch (-want +got):\n%s", diff)
	}
}

func TestBorrowedRevive(t *testing.T) {
	t.Parallel()
	got := borrowedIn(t, `package p

//revive:disable-next-line:unchecked-type-assertion
var a = 1
var b = 2 //revive:disable-line:exported
//revive:disable:unchecked-type-assertion,exported the reason
var c = 3
//revive:enable:exported
var d = 4
//revive:disable:unchecked-type-assertion
// revive:disable
var e = 5
//revive:enable

//revive:disable:exported
var f = 6
//revive:enable-line:exported
var g = 7
//revive:disable:cognitive-complexity
`)
	want := []span{
		{From: 4, To: 4, Rules: "assertion", Scope: mirrors.RangeScope},
		{From: 5, To: 5, Rules: "exported", Scope: mirrors.RangeScope},
		{From: 6, To: 8, Rules: "exported", Scope: mirrors.RangeScope},
		{From: 6, To: 13, Rules: "assertion", Scope: mirrors.RangeScope},
		{From: 11, To: 13, Rules: "exported", Scope: mirrors.RangeScope},
		{From: 15, To: 17, Rules: "exported", Scope: mirrors.RangeScope},
		{From: 17, To: math.MaxInt32, Rules: "exported", Scope: mirrors.RangeScope},
	}
	if diff := cmp.Diff(want, spans(got)); diff != "" {
		t.Errorf("BorrowedDirectives() mismatch (-want +got):\n%s", diff)
	}
}

func TestBorrowedNone(t *testing.T) {
	t.Parallel()
	got := borrowedIn(t, "package p\n\n// An ordinary comment.\nvar a = 1\n")
	if len(got) != 0 {
		t.Errorf("BorrowedDirectives() = %+v, want none", got)
	}
}

func TestBorrowedDirectivesCover(t *testing.T) {
	t.Parallel()
	directive := borrowedIn(t, "package p\n\n//nolint:protogetter\nvar a = 1\n")[0]
	finding := func(line int, entry string) mirrors.Finding {
		return mirrors.Finding{RuleID: entry, Pos: mirrors.Position{File: "f.go", Line: line}}
	}
	tests := []struct {
		name    string
		finding mirrors.Finding
		want    bool
	}{
		{name: "first line", finding: finding(3, "getter"), want: true},
		{name: "last line", finding: finding(4, "getter"), want: true},
		{name: "before", finding: finding(2, "getter")},
		{name: "after", finding: finding(5, "getter")},
		{name: "other rule", finding: finding(4, "own")},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			if got := directive.Covers(test.finding); got != test.want {
				t.Errorf("Covers(%v) = %v, want %v", test.finding, got, test.want)
			}
		})
	}
}

// FuzzBorrowedDirectives checks that no comment makes BorrowedDirectives
// fail, and that every directive it returns covers a rule.
func FuzzBorrowedDirectives(f *testing.F) {
	f.Add("//nolint:staticcheck // why")
	f.Add("//lint:ignore SA1019 why")
	f.Add("//revive:disable:exported")
	f.Fuzz(func(t *testing.T, comment string) {
		if strings.ContainsAny(comment, "\n\r") || !strings.HasPrefix(comment, "//") {
			t.Skip()
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, "f.go", "package p\n\n"+comment+"\nvar a = 1\n", parser.ParseComments)
		if err != nil {
			t.Skip()
		}
		for _, d := range mirrors.BorrowedDirectives(fset, file, borrowedCatalog(), positionIn(fset)) {
			if len(d.Rules) == 0 || !d.Borrowed {
				t.Errorf("BorrowedDirectives(%q) returned %+v", comment, d)
			}
		}
	})
}

// TestBorrowedSilences checks which checks each kind of directive written
// for another linter silences.
func TestBorrowedSilences(t *testing.T) {
	t.Parallel()
	assertion := rule.Mirror{Linter: rule.Revive, Check: "unchecked-type-assertion"}
	exported := rule.Mirror{Linter: rule.Revive, Check: "exported"}
	deprecated := rule.Mirror{Linter: rule.Staticcheck, Check: "SA1019"}
	getter := rule.Mirror{Linter: "protogetter"}
	every := []rule.Mirror{
		deprecated,
		{Linter: rule.Staticcheck, Check: "ST1003"},
		{Linter: "stylecheck", Check: "ST1003"},
		assertion,
		exported,
		getter,
	}
	tests := []struct {
		comment string
		want    []rule.Mirror
	}{
		{"//nolint:protogetter", []rule.Mirror{getter}},
		{"//nolint:revive,protogetter", []rule.Mirror{assertion, exported, getter}},
		{"//nolint", every},
		{"//nolint:all", every},
		{"//lint:ignore SA1019 reason", []rule.Mirror{deprecated}},
		{"//revive:disable-line:exported", []rule.Mirror{exported}},
	}
	for _, test := range tests {
		t.Run(test.comment, func(t *testing.T) {
			t.Parallel()
			got := borrowedIn(t, "package p\n\nvar a = 1 "+test.comment+"\n")
			if len(got) != 1 {
				t.Fatalf("BorrowedDirectives() = %+v, want one directive", got)
			}
			if diff := cmp.Diff(test.want, got[0].Silences); diff != "" {
				t.Errorf("Silences mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestDirectiveCovers(t *testing.T) {
	t.Parallel()
	line := mirrors.Directive{Pos: mirrors.Position{File: "a.go", Line: 10}, Rules: []string{"x", "y"}, Reason: "r"}
	file := line
	file.Scope = mirrors.FileScope
	finding := func(path string, lineNumber int, entry string) mirrors.Finding {
		return mirrors.Finding{RuleID: entry, Pos: mirrors.Position{File: path, Line: lineNumber}}
	}
	tests := []struct {
		name      string
		directive mirrors.Directive
		finding   mirrors.Finding
		want      bool
	}{
		{name: "same line", directive: line, finding: finding("a.go", 10, "x"), want: true},
		{name: "next line", directive: line, finding: finding("a.go", 11, "y"), want: true},
		{name: "two lines below", directive: line, finding: finding("a.go", 12, "x")},
		{name: "line above", directive: line, finding: finding("a.go", 9, "x")},
		{name: "other rule", directive: line, finding: finding("a.go", 10, "z")},
		{name: "other file", directive: line, finding: finding("b.go", 10, "x")},
		{name: "file scope far away", directive: file, finding: finding("a.go", 500, "x"), want: true},
		{name: "file scope other rule", directive: file, finding: finding("a.go", 500, "z")},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			if got := test.directive.Covers(test.finding); got != test.want {
				t.Errorf("Covers(%v) = %v, want %v", test.finding, got, test.want)
			}
		})
	}
}

func TestSuppressedMirroredFinding(t *testing.T) {
	t.Parallel()
	errcheck := rule.Mirror{Linter: "errcheck"}
	revive := rule.Mirror{Linter: rule.Revive, Check: "unhandled-error"}
	finding := mirrors.Finding{RuleID: "rule", Pos: at("a.go", 3), Mirrors: []rule.Mirror{errcheck, revive}}
	borrowed := func(line int, silences ...rule.Mirror) mirrors.Directive {
		return mirrors.Directive{
			Pos: at("a.go", line), EndLine: line, Rules: []string{"rule"}, Scope: mirrors.RangeScope,
			Borrowed: true, Silences: silences,
		}
	}
	tests := []struct {
		name       string
		directives []mirrors.Directive
		kept       bool
	}{
		{name: "nothing", kept: true},
		{name: "one of the checks", directives: []mirrors.Directive{borrowed(3, errcheck)}, kept: true},
		{name: "both checks at once", directives: []mirrors.Directive{borrowed(3, errcheck, revive)}},
		{name: "both checks by two directives", directives: []mirrors.Directive{borrowed(3, errcheck), borrowed(3, revive)}},
		{name: "a directive elsewhere", directives: []mirrors.Directive{borrowed(3, errcheck), borrowed(4, revive)}, kept: true},
		{name: "a directive not borrowed", directives: []mirrors.Directive{{Pos: at("a.go", 3), Rules: []string{"rule"}, Reason: "r"}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			if kept := !mirrors.Suppressed(finding, test.directives); kept != test.kept {
				t.Errorf("Suppressed() = %v, want the finding kept: %v", !kept, test.kept)
			}
		})
	}
	unmirrored := finding
	unmirrored.Mirrors = nil
	if !mirrors.Suppressed(unmirrored, []mirrors.Directive{borrowed(3, errcheck)}) {
		t.Errorf("Suppressed() = false, want a finding naming no checks suppressed by any borrowed directive")
	}
}

// at is a position on a line of a file.
func at(file string, line int) mirrors.Position {
	return mirrors.Position{File: file, Line: line}
}

func TestCategory(t *testing.T) {
	t.Parallel()
	checks := []rule.Mirror{{Linter: "errcheck"}, {Linter: rule.Revive, Check: "unhandled-error"}}
	if diff := cmp.Diff(checks, mirrors.ParseCategory(mirrors.Category(checks...))); diff != "" {
		t.Errorf("ParseCategory(Category()) mismatch (-want +got):\n%s", diff)
	}
	if got := mirrors.ParseCategory("other"); got != nil {
		t.Errorf("ParseCategory(other) = %v, want nil", got)
	}
	if got := (mirrors.Position{File: "a.go", Line: 3, Column: 4}).String(); got != "a.go:3:4" {
		t.Errorf("Position.String() = %q", got)
	}
}
