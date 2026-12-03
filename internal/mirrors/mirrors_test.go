package mirrors_test

import (
	"go/parser"
	"go/token"
	"math"
	"slices"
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
		if d.Pos.File != "f.go" {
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
			if len(d.Rules) == 0 {
				t.Errorf("BorrowedDirectives(%q) returned %+v", comment, d)
			}
		}
	})
}

func TestDirectiveCovers(t *testing.T) {
	t.Parallel()
	lines := mirrors.Directive{Pos: mirrors.Position{File: "a.go", Line: 10}, EndLine: 11, Rules: []string{"x", "y"}}
	file := lines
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
		{name: "first line", directive: lines, finding: finding("a.go", 10, "x"), want: true},
		{name: "last line", directive: lines, finding: finding("a.go", 11, "y"), want: true},
		{name: "after the range", directive: lines, finding: finding("a.go", 12, "x")},
		{name: "line above", directive: lines, finding: finding("a.go", 9, "x")},
		{name: "other rule", directive: lines, finding: finding("a.go", 10, "z")},
		{name: "other file", directive: lines, finding: finding("b.go", 10, "x")},
		{name: "file scope far away", directive: file, finding: finding("a.go", 500, "x"), want: true},
		{name: "file scope other rule", directive: file, finding: finding("a.go", 500, "z")},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			if got := test.directive.Covers(test.finding); got != test.want {
				t.Errorf("Covers(%v) = %v, want %v", test.finding, got, test.want)
			}
			if got := mirrors.Suppressed(test.finding, []mirrors.Directive{test.directive}); got != test.want {
				t.Errorf("Suppressed(%v) = %v, want %v", test.finding, got, test.want)
			}
		})
	}
	if mirrors.Suppressed(finding("a.go", 10, "x"), nil) {
		t.Errorf("Suppressed() with no directives = true")
	}
}

// TestBorrowedNolintProperties checks that a nolint comment naming any set of
// linters covers exactly the rules mirroring one of them. It tries every
// non-empty set of the linters the catalog mirrors and one it does not, in
// both orders.
func TestBorrowedNolintProperties(t *testing.T) {
	t.Parallel()
	catalog := borrowedCatalog()
	linters := []string{rule.Staticcheck, "stylecheck", rule.Revive, "protogetter", "gocritic"}
	for set := 1; set < 1<<len(linters); set++ {
		var named []string
		for index, linter := range linters {
			if set&(1<<index) != 0 {
				named = append(named, linter)
			}
		}
		var want []string
		for _, info := range catalog {
			if slices.ContainsFunc(info.Mirrors, func(m rule.Mirror) bool { return slices.Contains(named, m.Linter) }) {
				want = append(want, info.ID)
			}
		}
		reversed := slices.Clone(named)
		slices.Reverse(reversed)
		for _, order := range [][]string{named, reversed} {
			source := "package p\n\nvar a = 1 //nolint:" + strings.Join(order, ",") + "\n"
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, "f.go", source, parser.ParseComments)
			if err != nil {
				t.Fatalf("ParseFile() error = %v", err)
			}
			var got []string
			if directives := mirrors.BorrowedDirectives(fset, file, catalog, positionIn(fset)); len(directives) > 0 {
				got = directives[0].Rules
			}
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("rules for //nolint:%s mismatch (-want +got):\n%s", strings.Join(order, ","), diff)
			}
		}
	}
}
