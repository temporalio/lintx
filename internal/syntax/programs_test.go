package syntax_test

import (
	"go/ast"
	"go/importer"
	"go/token"
	"go/types"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/temporalio/lintx/internal/syntax"
)

// programLibrary is the package a main package may hand the program to.
const programLibrary = `package app

type App struct{}

var Args []string

func Run(args []string) int { return len(args) }

func New(args ...string) *App { return &App{} }

func (*App) Start(args []string) {}

func Generic[T any](args []string) {}

func Pair[A, B any](args []string) {}

type Runner interface{ Run(args []string) }
`

// programImports opens every file of the package under test: it imports
// the library twice over, the standard library, and a package that only
// its test file names.
const programImports = `import (
	"fmt"
	"os"

	"example.com/app"
	_ "example.com/other"
)

var (
	_ = fmt.Sprint
	_ = os.Args
	_ app.App
)
`

// checkProgram type-checks a package named name, at example.com/cmd, whose
// production file holds body after programImports and whose test file
// imports another package, against the library and the standard library.
func checkProgram(t *testing.T, name, body string) checked {
	t.Helper()
	fset := token.NewFileSet()
	library := parse(t, fset, "app.go", programLibrary)
	other := parse(t, fset, "other.go", "package other\n")
	libraries := map[string]*types.Package{}
	for path, file := range map[string]*ast.File{"example.com/app": library, "example.com/other": other} {
		pkg, err := (&types.Config{}).Check(path, fset, []*ast.File{file}, nil)
		if err != nil {
			t.Fatalf("type-checking %s: %v", path, err)
		}
		libraries[path] = pkg
	}
	files := []*ast.File{
		parse(t, fset, "main.go", "package "+name+"\n\n"+programImports+body),
		parse(t, fset, "main_test.go", "package "+name+"\n\nimport _ \"example.com/third\"\n"),
	}
	info := &types.Info{
		Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Implicits: map[ast.Node]types.Object{}, Types: map[ast.Expr]types.TypeAndValue{},
	}
	third, err := (&types.Config{}).Check("example.com/third", fset, []*ast.File{parse(t, fset, "third.go", "package third\n")}, nil)
	if err != nil {
		t.Fatalf("type-checking example.com/third: %v", err)
	}
	libraries[third.Path()] = third
	pkg, err := (&types.Config{Importer: withLibraries{libraries: libraries, Importer: importer.Default()}}).Check("example.com/cmd", fset, files, info)
	if err != nil {
		t.Fatalf("type-checking: %v", err)
	}
	return checked{fset: fset, files: files, info: info, pkg: pkg}
}

// withLibraries imports the libraries it holds, and everything else with
// the importer it wraps.
type withLibraries struct {
	types.Importer
	libraries map[string]*types.Package
}

// Import returns the package at path.
func (w withLibraries) Import(path string) (*types.Package, error) {
	if pkg, ok := w.libraries[path]; ok {
		return pkg, nil
	}
	return w.Importer.Import(path)
}

// programCase is a package and whether its func main hands the program to
// the library.
type programCase struct {
	name string
	pkg  string
	body string
	held bool
}

// programCases are the ways a func main may or may not hand the program to
// the library.
func programCases() []programCase {
	return []programCase{
		{name: "os.Args", pkg: "main", body: "func main() { app.Run(os.Args) }", held: true},
		{name: "slice of os.Args", pkg: "main", body: "func main() { app.Run(os.Args[1:]) }", held: true},
		{name: "index of os.Args", pkg: "main", body: "func main() { app.New((os.Args)[1]) }", held: true},
		{name: "no arguments", pkg: "main", body: "func main() { app.New() }", held: true},
		{name: "standard library calls aside", pkg: "main", body: "func main() { fmt.Println(); app.Run(os.Args); os.Exit(0) }", held: true},
		{name: "universe method aside", pkg: "main", body: "func main() { var err error; _ = err.Error(); app.Run(os.Args) }", held: true},
		{name: "inside a function literal", pkg: "main", body: "func main() { func() { app.Run(os.Args) }() }", held: true},
		{name: "one type argument", pkg: "main", body: "func main() { app.Generic[int](os.Args) }", held: true},
		{name: "parenthesized function", pkg: "main", body: "func main() { (app.Run)(os.Args) }", held: true},
		{name: "two type arguments", pkg: "main", body: "func main() { app.Pair[int, string](os.Args) }", held: true},
		{name: "other functions", pkg: "main", body: "func other() { app.New() }\n\nfunc main() { app.Run(os.Args) }", held: true},
		{name: "not the command line", pkg: "main", body: "func main() { app.Run(nil) }"},
		{name: "a variable of the library", pkg: "main", body: "func main() { app.Run(app.Args) }"},
		{name: "a local variable", pkg: "main", body: "func main() { args := os.Args; app.Run(args) }"},
		{name: "two calls", pkg: "main", body: "func main() { app.Run(os.Args); app.Run(os.Args) }"},
		{name: "a method on the result", pkg: "main", body: "func main() { app.New().Start(os.Args) }"},
		{name: "only a method", pkg: "main", body: "func main() { var runner app.Runner; runner.Run(os.Args) }"},
		{name: "only a function value", pkg: "main", body: "func main() { run := app.Run; run(os.Args) }"},
		{name: "a function of package main", pkg: "main", body: "func run(args []string) { app.New() }\n\nfunc main() { run(os.Args) }"},
		{name: "a method named main", pkg: "main", body: "type T struct{}\n\nfunc (T) main() { app.Run(os.Args) }"},
		{name: "no func main", pkg: "main", body: "func start() { app.Run(os.Args) }"},
		{name: "not package main", pkg: "cmd", body: "func main() { app.Run(os.Args) }"},
	}
}

// fakeOS stands in for package os, with a field named Args beside the
// variable.
const fakeOS = `package os

type Process struct{ Args []string }

var Args []string
`

func TestCommandLine(t *testing.T) {
	t.Parallel()
	fset := token.NewFileSet()
	osPackage, err := (&types.Config{}).Check("os", fset, []*ast.File{parse(t, fset, "os.go", fakeOS)}, nil)
	if err != nil {
		t.Fatalf("type-checking os: %v", err)
	}
	file := parse(t, fset, "p.go", `package p

import "os"

var Args []string

func uses(process os.Process, local []string) {
	_ = os.Args
	_ = (os.Args)
	_ = os.Args[0]
	_ = (os.Args)[1:]
	_ = os.Args[:]
	_ = Args
	_ = Args[0]
	_ = Args[1:]
	_ = local
	_ = process.Args
	_ = process.Args[0]
	_ = process.Args[1:]
}
`)
	info := &types.Info{Uses: map[*ast.Ident]types.Object{}}
	imports := withLibraries{libraries: map[string]*types.Package{"os": osPackage}}
	if _, err := (&types.Config{Importer: imports}).Check("example.com/p", fset, []*ast.File{file}, info); err != nil {
		t.Fatalf("type-checking: %v", err)
	}
	want := []bool{true, true, true, true, true, false, false, false, false, false, false, false}
	var got []bool
	ast.Inspect(file, func(node ast.Node) bool {
		if assign, ok := node.(*ast.AssignStmt); ok {
			got = append(got, syntax.CommandLine(info, assign.Rhs[0]))
		}
		return true
	})
	if diff := cmp.Diff(got, want); diff != "" {
		t.Errorf("CommandLine() (-got +want):\n%s", diff)
	}
}

func TestStandardLibrary(t *testing.T) {
	t.Parallel()
	tests := []struct {
		path string
		want bool
	}{
		{path: "fmt", want: true},
		{path: "net/http", want: true},
		{path: "a/b.c/d", want: true},
		{path: "example.com", want: false},
		{path: "example.com/app", want: false},
		{path: "go.temporal.io/server/cmd", want: false},
	}
	for _, test := range tests {
		if got := syntax.StandardLibrary(test.path); got != test.want {
			t.Errorf("StandardLibrary(%q) = %v, want %v", test.path, got, test.want)
		}
	}
}
