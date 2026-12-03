package syntax_test

import (
	"go/types"
	"testing"

	"github.com/temporalio/lintx/internal/syntax"
)

// declarations is a package with an interface satisfied by value, one
// satisfied only through a pointer, and one nothing satisfies.
const declarations = `package p

type ByValue interface{ V() }

type ByPointer interface{ P() }

type Unmet interface{ U() }

type Other interface{ V() }

type Value struct{}

func (Value) V() {}

type Pointer struct{}

func (*Pointer) P() {}

type Alias = Value

var instance Value

func F() {}

func (Value) F() {}
`

// lookup returns the type of the package-level type name.
func (c checked) lookup(name string) types.Type {
	return c.pkg.Scope().Lookup(name).Type()
}

// iface returns the interface the package-level type name declares.
func (c checked) iface(t *testing.T, name string) *types.Interface {
	t.Helper()
	iface, ok := c.lookup(name).Underlying().(*types.Interface)
	if !ok {
		t.Fatalf("%s is not an interface", name)
	}
	return iface
}

func TestImplementedIn(t *testing.T) {
	t.Parallel()
	pkg := check(t, declarations)
	for name, want := range map[string]bool{"ByValue": true, "ByPointer": true, "Unmet": false} {
		if got := syntax.ImplementedIn(pkg.pkg, pkg.iface(t, name)); got != want {
			t.Errorf("ImplementedIn(%s) = %v, want %v", name, got, want)
		}
	}
}

func TestNamedOf(t *testing.T) {
	t.Parallel()
	pkg := check(t, declarations)
	value := pkg.lookup("Value")
	tests := []struct {
		name string
		typ  types.Type
		want string
	}{
		{name: "named", typ: value, want: "Value"},
		{name: "pointer", typ: types.NewPointer(value), want: "Value"},
		{name: "alias", typ: pkg.lookup("Alias"), want: "Value"},
		{name: "pointer to alias", typ: types.NewPointer(pkg.lookup("Alias")), want: "Value"},
		{name: "basic", typ: types.Typ[types.Int], want: ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			got := ""
			if named := syntax.NamedOf(test.typ); named != nil {
				got = named.Obj().Name()
			}
			if got != test.want {
				t.Errorf("NamedOf(%s) = %q, want %q", test.typ, got, test.want)
			}
		})
	}
}

func TestImports(t *testing.T) {
	t.Parallel()
	pkg := types.NewPackage("example.com/p", "p")
	pkg.SetImports([]*types.Package{types.NewPackage("net/http", "http"), types.NewPackage("fmt", "fmt")})
	for path, want := range map[string]bool{"fmt": true, "net/http": true, "net": false} {
		if got := syntax.Imports(pkg, path); got != want {
			t.Errorf("Imports(%s) = %v, want %v", path, got, want)
		}
	}
}

// verdict is one question asked of a Qualified and its expected answer.
type verdict struct {
	name string
	got  bool
	want bool
}

// checkVerdicts runs each verdict in a parallel subtest.
func checkVerdicts(t *testing.T, verdicts []verdict) {
	t.Helper()
	for _, test := range verdicts {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			if test.got != test.want {
				t.Errorf("%s = %v, want %v", test.name, test.got, test.want)
			}
		})
	}
}

func TestQualifiedObjects(t *testing.T) {
	t.Parallel()
	pkg := check(t, declarations)
	scope := pkg.pkg.Scope()
	method, _, _ := types.LookupFieldOrMethod(pkg.lookup("Value"), true, pkg.pkg, "F")
	function := syntax.Qualified{Package: "example.com/p", Name: "F"}
	checkVerdicts(t, []verdict{
		{name: "Is the function", got: function.Is(scope.Lookup("F")), want: true},
		{name: "Is the method", got: function.Is(method), want: true},
		{name: "Is another name", got: function.Is(scope.Lookup("Value"))},
		{name: "Is in another package", got: (syntax.Qualified{Package: "other", Name: "F"}).Is(scope.Lookup("F"))},
		{name: "Is nil", got: function.Is(nil)},
		{name: "Is a universe object", got: (syntax.Qualified{Name: "error"}).Is(types.Universe.Lookup("error"))},
		{name: "PackageLevel function", got: function.PackageLevel(scope.Lookup("F")), want: true},
		{name: "PackageLevel method", got: function.PackageLevel(method)},
	})
}

func TestQualifiedTypes(t *testing.T) {
	t.Parallel()
	pkg := check(t, declarations)
	value := syntax.Qualified{Package: "example.com/p", Name: "Value"}
	pointer := types.NewPointer(pkg.lookup("Value"))
	checkVerdicts(t, []verdict{
		{name: "Named", got: value.Named(pkg.lookup("Value")), want: true},
		{name: "Named alias", got: value.Named(pkg.lookup("Alias")), want: true},
		{name: "Named pointer", got: value.Named(pointer)},
		{name: "Named basic", got: value.Named(types.Typ[types.Int])},
		{name: "Pointer", got: value.Pointer(pointer), want: true},
		{name: "Pointer to another type", got: value.Pointer(types.NewPointer(pkg.lookup("Pointer")))},
		{name: "Pointer of a named type", got: value.Pointer(pkg.lookup("Value"))},
	})
}
