package kennedy

import (
	"go/ast"
	"go/constant"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/runcache"
	"github.com/temporalio/lintx/internal/syntax"
)

// usedOutside reports whether a source file refers to obj anywhere outside
// its own declaration.
func usedOutside(pass *analysis.Pass, files []*ast.File, obj types.Object, declaration ast.Node) bool {
	inside := map[ast.Node]bool{}
	ast.Inspect(declaration, func(node ast.Node) bool {
		inside[node] = true
		return true
	})
	for _, file := range files {
		found := false
		ast.Inspect(file, func(node ast.Node) bool {
			ident, ok := node.(*ast.Ident)
			if ok && pass.TypesInfo.Uses[ident] == obj && !inside[ident] {
				found = true
			}
			return !found
		})
		if found {
			return true
		}
	}
	return false
}

// implementedGeneric reports whether a type declared in the package
// implements the interface where generics keep types.Implements from
// deciding: when the interface the spec declares is generic, or the type
// is. It judges by shape: the type declares every method of the interface
// with the same name, the same number of parameters and results, and the
// same variadic form. Promoted methods are not considered.
func implementedGeneric(pkg *types.Package, iface *types.Interface, spec *ast.TypeSpec) bool {
	scope := pkg.Scope()
	for _, name := range scope.Names() {
		typeName, ok := scope.Lookup(name).(*types.TypeName)
		if !ok || typeName.IsAlias() || types.IsInterface(typeName.Type()) {
			continue
		}
		named, ok := typeName.Type().(*types.Named)
		if ok && (spec.TypeParams != nil || named.TypeParams().Len() > 0) && declaresShape(named, iface) {
			return true
		}
	}
	return false
}

// designed reports whether the type spec declares an exported interface
// that no file uses outside its declaration, no type in the package
// implements, and no non-test file of another package of the module refers
// to.
func designed(pass *analysis.Pass, indexes *moduleIndexes, files []*ast.File, spec *ast.TypeSpec) bool {
	if !spec.Name.IsExported() {
		return false
	}
	iface, isInterface := pass.TypesInfo.TypeOf(spec.Type).(*types.Interface)
	return isInterface && !syntax.ImplementedIn(pass.Pkg, iface) &&
		!implementedGeneric(pass.Pkg, iface, spec) &&
		!usedOutside(pass, files, pass.TypesInfo.Defs[spec.Name], spec) &&
		!lookedUpByReflection(pass, files, iface) &&
		!indexes.usesOf(pass).selectedElsewhere(spec.Name.Name)
}

// lookedUpByReflection reports whether a file calls reflect's MethodByName,
// on a reflect.Type or reflect.Value, with a constant naming one of the
// interface's methods: the package consumes the interface's protocol
// through reflection, as it would through a type assertion were generics
// not in the way, and the interface documents what implementers provide.
func lookedUpByReflection(pass *analysis.Pass, files []*ast.File, iface *types.Interface) bool {
	found := false
	for _, file := range files {
		ast.Inspect(file, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok || len(call.Args) != 1 {
				return !found
			}
			fn := callee(pass, call)
			value := pass.TypesInfo.Types[call.Args[0]].Value
			if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != "reflect" || fn.Name() != "MethodByName" ||
				value == nil || value.Kind() != constant.String {
				return !found
			}
			name := constant.StringVal(value)
			for method := range iface.Methods() {
				found = found || method.Name() == name
			}
			return !found
		})
	}
	return found
}

// declaresShape reports whether named declares each of the interface's
// methods with the same name and the same signature shape.
func declaresShape(named *types.Named, iface *types.Interface) bool {
	for wanted := range iface.Methods() {
		found := false
		for method := range named.Methods() {
			found = found || method.Name() == wanted.Name() && sameShape(method.Signature(), wanted.Signature())
		}
		if !found {
			return false
		}
	}
	return true
}

// sameShape reports whether two signatures have the same number of
// parameters and results and the same variadic form.
func sameShape(a, b *types.Signature) bool {
	return a.Params().Len() == b.Params().Len() && a.Results().Len() == b.Results().Len() && a.Variadic() == b.Variadic()
}

func newDiscover(perRun *runcache.PerRun[moduleIndexes]) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: rule.AnalyzerName(discoverID),
		Doc: syntax.Cite("discover interfaces from concrete code instead of designing them first\n\n"+
			"Flags an exported interface type, declared in a non-test, non-generated file, that no "+
			"non-test file of its package refers to outside the interface's own declaration, that no "+
			"hand-written non-test file of another package of the module refers to (as pkg.Name): an "+
			"interface other packages consume, such as an extension point its users implement, was not "+
			"designed ahead of need; and that "+
			"no concrete type declared in the package implements, directly or through a pointer. When the "+
			"interface or the concrete type is generic, a concrete type implements the interface when it "+
			"declares each of the interface's methods with the same name, number of parameters and results, "+
			"and variadic form. Not flagged either: an interface one of whose methods a file of the package "+
			"looks up by a constant name through reflect's MethodByName, which consumes the interface's "+
			"protocol by reflection, as a hook implemented by setting types and found with "+
			"t.MethodByName(\"DynamicConfigParseHook\") is.", catalog(), discoverID),
		Run: func(pass *analysis.Pass) (any, error) {
			indexes := perRun.Get(pass.Fset)
			files := syntax.Production(pass.Fset, pass.Files)
			for _, file := range files {
				ast.Inspect(file, func(node ast.Node) bool {
					spec, ok := node.(*ast.TypeSpec)
					if !ok || !designed(pass, indexes, files, spec) {
						return true
					}
					pass.Reportf(spec.Pos(), "interface %s is neither used nor implemented in its own package; discover interfaces from concrete code instead of designing them first", spec.Name.Name)
					return true
				})
			}
			return nil, nil
		},
	}
}
