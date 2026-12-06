package codereview_test

import (
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
	"golang.org/x/tools/go/analysis/checker"
	"golang.org/x/tools/go/packages"

	"github.com/temporalio/lintx/codereview"
	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/ruletest"
)

// analyzerFor returns a new analyzer for a rule, with its flags set from
// settings, a JSON object, or "" for the defaults.
func analyzerFor(t *testing.T, settings, ruleID string) *analysis.Analyzer {
	t.Helper()
	return ruletest.Analyzer(t, codereview.NewAnalyzers, settings, ruleID)
}

// cases maps each rule to the testdata packages it is checked against.
func cases() map[string][]string {
	return map[string][]string{
		"doc-comment-sentence":   {"docsentence", "docsentencepkg", "docsentencemain", "pkggen"},
		"context-in-struct":      {"contextstruct", "contextstructnone"},
		"custom-context-type":    {"customcontext", "customcontextnone"},
		"context-key-type":       {"contextkey"},
		"copy-lock":              {"copylock"},
		"empty-slice-literal":    {"emptyslice"},
		"in-band-error":          {"inband"},
		"indent-error-flow":      {"indenterror"},
		"interface-in-consumer":  {"interfaceconsumer"},
		"return-concrete-type":   {"returnconcrete"},
		"unused-interface":       {"unusedinterface"},
		"interface-for-mock":     {"interfacemock"},
		"named-results":          {"namedresults"},
		"pointer-to-small-value": {"smallpointer"},
		"synchronous-functions":  {"synchronous"},
		"test-failure-message":   {"failuremessage"},
		"got-before-want":        {"gotbeforewant"},
	}
}

// expectation is one regular expression from a want comment.
type expectation struct {
	position string
	pattern  *regexp.Regexp
	matched  bool
}

// testdata is the testdata module, loaded once, with the expectations its
// want comments state.
type testdata struct {
	pkgs         []*packages.Package
	expectations map[string][]*expectation
}

func loadTestdata(t *testing.T) testdata {
	t.Helper()
	dir := filepath.Join(analysistest.TestData(), "src")
	config := &packages.Config{Mode: packages.LoadAllSyntax | packages.NeedModule, Dir: dir, Tests: true, Context: t.Context()}
	pkgs, err := packages.Load(config, "./...")
	if err != nil {
		t.Fatalf("packages.Load() error = %v", err)
	}
	packages.Visit(pkgs, nil, func(pkg *packages.Package) {
		for _, problem := range pkg.Errors {
			t.Errorf("loading %s: %v", pkg.ID, problem)
		}
	})
	loaded := testdata{pkgs: pkgs, expectations: map[string][]*expectation{}}
	seen := map[string]bool{}
	for _, pkg := range pkgs {
		for _, file := range pkg.Syntax {
			name := pkg.Fset.File(file.Pos()).Name()
			if seen[name] {
				continue
			}
			seen[name] = true
			for _, group := range file.Comments {
				for _, comment := range group.List {
					position := pkg.Fset.Position(comment.Slash)
					key := fmt.Sprintf("%s:%d", position.Filename, position.Line)
					loaded.expectations[filepath.Dir(name)] = append(loaded.expectations[filepath.Dir(name)], wants(t, key, comment.Text)...)
				}
			}
		}
	}
	return loaded
}

// wants parses a comment of the form // want "pattern" `pattern`.
func wants(t *testing.T, position, comment string) []*expectation {
	t.Helper()
	if rest, ok := strings.CutPrefix(comment, "// want "); ok {
		return parseWants(t, position, comment, rest)
	}
	return nil
}

// parseWants parses the quoted patterns of a want comment.
func parseWants(t *testing.T, position, comment, rest string) []*expectation {
	t.Helper()
	var found []*expectation
	for rest = strings.TrimSpace(rest); rest != ""; rest = strings.TrimSpace(rest) {
		literal, err := strconv.QuotedPrefix(rest)
		if err != nil {
			t.Fatalf("%s: malformed want comment %q: %v", position, comment, err)
		}
		pattern, err := strconv.Unquote(literal)
		if err != nil {
			t.Fatalf("%s: malformed want comment %q: %v", position, comment, err)
		}
		found = append(found, &expectation{position: position, pattern: regexp.MustCompile(pattern)})
		rest = rest[len(literal):]
	}
	return found
}

// check runs the analyzer over the given testdata packages and compares the
// union of its diagnostics across package variants with the expectations.
func (d testdata) check(t *testing.T, analyzer *analysis.Analyzer, names ...string) {
	t.Helper()
	dirs := testdataDirs(names...)
	graph, err := checker.Analyze([]*analysis.Analyzer{analyzer}, d.roots(dirs), &checker.Options{})
	if err != nil {
		t.Fatalf("checker.Analyze() error = %v", err)
	}
	expectations := d.expectationsIn(dirs)
	matchDiagnostics(t, graph, expectations)
	for _, want := range expectations {
		if !want.matched {
			t.Errorf("%s: no diagnostic matched %q", want.position, want.pattern)
		}
	}
}

// testdataDirs returns the directories of the named testdata packages.
func testdataDirs(names ...string) map[string]bool {
	dirs := map[string]bool{}
	for _, name := range names {
		dirs[filepath.Join(analysistest.TestData(), "src", name)] = true
	}
	return dirs
}

// roots returns the loaded package variants whose files are in dirs.
func (d testdata) roots(dirs map[string]bool) []*packages.Package {
	var roots []*packages.Package
	for _, pkg := range d.pkgs {
		if len(pkg.GoFiles) > 0 && dirs[filepath.Dir(pkg.GoFiles[0])] {
			roots = append(roots, pkg)
		}
	}
	return roots
}

// expectationsIn returns fresh copies of the expectations written in dirs, so
// each test can mark its own matches.
func (d testdata) expectationsIn(dirs map[string]bool) []*expectation {
	var expectations []*expectation
	for dir := range dirs {
		for _, want := range d.expectations[dir] {
			copied := *want
			expectations = append(expectations, &copied)
		}
	}
	return expectations
}

// matchDiagnostics marks the expectation each distinct diagnostic matches and
// reports diagnostics that match none.
func matchDiagnostics(t *testing.T, graph *checker.Graph, expectations []*expectation) {
	t.Helper()
	reported := map[string]bool{}
	for _, action := range graph.Roots {
		if action.Err != nil {
			t.Errorf("%s: %v", action, action.Err)
		}
		for _, diagnostic := range action.Diagnostics {
			position := action.Package.Fset.Position(diagnostic.Pos)
			line := fmt.Sprintf("%s:%d", position.Filename, position.Line)
			key := fmt.Sprintf("%s:%d: %s", line, position.Column, diagnostic.Message)
			if reported[key] {
				continue
			}
			reported[key] = true
			index := slices.IndexFunc(expectations, func(want *expectation) bool {
				return !want.matched && want.position == line && want.pattern.MatchString(diagnostic.Message)
			})
			if index < 0 {
				t.Errorf("%s: unexpected diagnostic %q", line, diagnostic.Message)
				continue
			}
			expectations[index].matched = true
		}
	}
}

type codereviewSuite struct {
	parallelsuite.Suite[*codereviewSuite]
}

func TestCodereview(t *testing.T) {
	parallelsuite.Run(t, &codereviewSuite{})
}

func (s *codereviewSuite) TestAnalyzers() {
	t := s.T()
	loaded := loadTestdata(t)
	for ruleID, names := range cases() {
		s.Run(ruleID, func(s *codereviewSuite) {
			t := s.T()
			loaded.check(t, analyzerFor(t, "", ruleID), names...)
		})
	}
	s.Run("settings", func(s *codereviewSuite) {
		t := s.T()
		loaded.check(t, analyzerFor(t, `{"exemptFields": ["custom"]}`, "context-in-struct"), "contextstructcustom")
	})
}

func (s *codereviewSuite) TestAnalyzersCovered() {
	t := s.T()
	names := make([]string, 0, len(codereview.Analyzers))
	rules := make([]rule.Info, 0, len(codereview.Analyzers))
	for _, analyzer := range codereview.Analyzers {
		names = append(names, analyzer.Name)
		summary, _, _ := strings.Cut(analyzer.Doc, "\n\n")
		rules = append(rules, rule.Info{ID: strings.ReplaceAll(analyzer.Name, "_", "-"), Source: "Go Code Review Comments", Summary: summary})
	}
	ruletest.CheckAnalyzers(t, rules, codereview.Analyzers, "Go Code Review Comments")
	tested := make([]string, 0, len(cases()))
	for ruleID := range cases() {
		tested = append(tested, rule.AnalyzerName(ruleID))
	}
	if diff := cmp.Diff(names, tested, cmpopts.SortSlices(func(a, b string) bool { return a < b })); diff != "" {
		t.Errorf("tested rules mismatch (-analyzers +tested):\n%s", diff)
	}
	if got, want := len(names), 17; got != want {
		t.Errorf("%d analyzers, want %d", got, want)
	}
}
