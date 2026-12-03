package ruletest

import (
	"go/parser"
	"go/token"
	"regexp"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// listedAnalyzer matches an analyzer's entry in a package comment: a list
// item of its name and its summary.
var listedAnalyzer = regexp.MustCompile(`(?m)^  - (\w+): (.+)$`)

// CheckPackageDoc checks that the package comment in the file doc.go of
// the test's package lists the analyzers, in order, each as a list item of
// its name and the summary its Doc starts with, so that go doc shows them.
func CheckPackageDoc(t Reporter, analyzers []*analysis.Analyzer) {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), "doc.go", nil, parser.ParseComments|parser.PackageClauseOnly)
	if err != nil {
		t.Fatalf("parsing doc.go: %v", err)
	}
	if file.Doc == nil {
		t.Fatalf("doc.go has no package comment")
	}
	var want []string
	for _, analyzer := range analyzers {
		summary, _, _ := strings.Cut(analyzer.Doc, docSeparator)
		want = append(want, analyzer.Name+": "+strings.Join(strings.Fields(summary), " "))
	}
	var got []string
	for _, match := range listedAnalyzer.FindAllStringSubmatch(file.Doc.Text(), -1) {
		got = append(got, match[1]+": "+match[2])
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("doc.go lists\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
