package googlestyle

import (
	"go/ast"
	"go/types"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

const (
	getPrefix = "Get"
	// protoReflect is the method every protocol buffer message has.
	protoReflect = "ProtoReflect"
)

// getterDoc explains what no-get-prefix flags.
const getterDoc = "Flags, in non-generated files, a method named Get followed by an upper-case letter that takes no " +
	"parameters and returns at least one result: a method declared in an interface type, where the name is chosen, " +
	"and a method declared on a concrete type. It skips a concrete method that implements a method of the same name " +
	"of an interface: a non-generic interface declared at package level in the package or in a package it imports " +
	"directly, implemented by the receiver type or a pointer to it. Such an interface is reported at its own " +
	"declaration when it is in the module, and is not the author's to rename when it is not. It skips an interface " +
	"method with the name and signature of a method of a protocol buffer message (a type with a ProtoReflect " +
	"method) declared in the package or a direct import, since the generated API fixes that name. It skips any " +
	"method whose suggested name already names a field or method of the type, promoted ones included, since the " +
	"rename is then impossible. Functions, and unexported names such as getX, are not checked."

// getterScope holds the declarations of the package and its direct imports
// that make a Get-prefixed name someone else's choice.
type getterScope struct {
	// interfaces maps a Get-prefixed method name to the non-generic
	// package-level interfaces that have a method of that name.
	interfaces map[string][]*types.Interface
	// protoMethods maps a Get-prefixed method name to the methods of that
	// name of protocol buffer message types.
	protoMethods map[string][]*types.Func
}

// newGetterScope collects the interfaces and protocol buffer getters
// declared in the package and its direct imports.
func newGetterScope(pkg *types.Package) getterScope {
	scope := getterScope{interfaces: map[string][]*types.Interface{}, protoMethods: map[string][]*types.Func{}}
	for _, declaring := range append([]*types.Package{pkg}, pkg.Imports()...) {
		for _, name := range declaring.Scope().Names() {
			if named := declaredNamed(declaring.Scope().Lookup(name)); named != nil {
				scope.add(named)
			}
		}
	}
	return scope
}

// declaredNamed returns the defined, non-generic type the object declares,
// or nil.
func declaredNamed(obj types.Object) *types.Named {
	typeName, _ := obj.(*types.TypeName)
	if typeName == nil {
		return nil
	}
	named, _ := typeName.Type().(*types.Named)
	if named == nil || named.TypeParams().Len() > 0 {
		return nil
	}
	return named
}

func (s getterScope) add(named *types.Named) {
	if iface, ok := named.Underlying().(*types.Interface); ok {
		for method := range iface.Methods() {
			if hasGetPrefix(method.Name()) {
				s.interfaces[method.Name()] = append(s.interfaces[method.Name()], iface)
			}
		}
		return
	}
	methods := slices.Collect(named.Methods())
	if !slices.ContainsFunc(methods, func(m *types.Func) bool { return m.Name() == protoReflect }) {
		return
	}
	for _, method := range methods {
		if hasGetPrefix(method.Name()) {
			s.protoMethods[method.Name()] = append(s.protoMethods[method.Name()], method)
		}
	}
}

// implements reports whether the concrete method implements a method of an
// interface in scope.
func (s getterScope) implements(method *types.Func) bool {
	receiver := types.NewPointer(syntax.NamedOf(method.Signature().Recv().Type()))
	return slices.ContainsFunc(s.interfaces[method.Name()], func(iface *types.Interface) bool {
		return types.Implements(receiver, iface)
	})
}

// isProtoGetter reports whether the interface method has the name and
// signature of a protocol buffer message's method.
func (s getterScope) isProtoGetter(method *types.Func) bool {
	return slices.ContainsFunc(s.protoMethods[method.Name()], func(proto *types.Func) bool {
		return types.Identical(proto.Type(), method.Type())
	})
}

func checkGetPrefix(pass *analysis.Pass) {
	scope := newGetterScope(pass.Pkg)
	report := func(name *ast.Ident) {
		pass.Reportf(name.Pos(), "name the getter %s, not %s", suggestedName(name.Name), name.Name)
	}
	for _, file := range syntax.Handwritten(pass.Files) {
		ast.Inspect(file, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.FuncDecl:
				method, _ := pass.TypesInfo.Defs[node.Name].(*types.Func)
				if node.Recv != nil && isGetter(node.Name.Name, node.Type) && !collides(pass, method) &&
					!scope.implements(method) {
					report(node.Name)
				}
			case *ast.InterfaceType:
				for _, name := range interfaceGetters(node) {
					method, _ := pass.TypesInfo.Defs[name].(*types.Func)
					if !collides(pass, method) && !scope.isProtoGetter(method) {
						report(name)
					}
				}
			}
			return true
		})
	}
}

// interfaceGetters returns the names of the getters the interface type
// declares itself.
func interfaceGetters(iface *ast.InterfaceType) []*ast.Ident {
	var names []*ast.Ident
	for _, field := range iface.Methods.List {
		fn, _ := field.Type.(*ast.FuncType)
		if fn == nil {
			continue
		}
		for _, name := range field.Names {
			if isGetter(name.Name, fn) {
				names = append(names, name)
			}
		}
	}
	return names
}

// collides reports whether the name the rule suggests for the method is
// already a field or method of the receiver's type, so the method cannot be
// renamed to it.
func collides(pass *analysis.Pass, method *types.Func) bool {
	obj, _, _ := types.LookupFieldOrMethod(method.Signature().Recv().Type(), true, pass.Pkg, suggestedName(method.Name()))
	return obj != nil
}

func suggestedName(name string) string {
	return strings.TrimPrefix(name, getPrefix)
}

// hasGetPrefix reports whether the name is Get followed by an upper-case
// letter.
func hasGetPrefix(name string) bool {
	rest, ok := strings.CutPrefix(name, getPrefix)
	first, _ := utf8.DecodeRuneInString(rest)
	return ok && unicode.IsUpper(first)
}

// isGetter reports whether a function with the name and type is shaped like
// a getter: a Get-prefixed name, no parameters and at least one result.
func isGetter(name string, fn *ast.FuncType) bool {
	return hasGetPrefix(name) && fn.Params.NumFields() == 0 && fn.Results.NumFields() > 0
}
