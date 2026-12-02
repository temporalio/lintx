package syntax

import "go/types"

// NamedOf returns the named type t is, points to, or aliases, or nil.
func NamedOf(t types.Type) *types.Named {
	t = types.Unalias(t)
	if pointer, ok := t.(*types.Pointer); ok {
		t = types.Unalias(pointer.Elem())
	}
	named, _ := t.(*types.Named)
	return named
}

// ImplementedIn reports whether a concrete type the package declares, or a
// pointer to one, implements iface.
func ImplementedIn(pkg *types.Package, iface *types.Interface) bool {
	scope := pkg.Scope()
	for _, name := range scope.Names() {
		typeName, ok := scope.Lookup(name).(*types.TypeName)
		if !ok || types.IsInterface(typeName.Type()) {
			continue
		}
		if types.Implements(typeName.Type(), iface) || types.Implements(types.NewPointer(typeName.Type()), iface) {
			return true
		}
	}
	return false
}

// Imports reports whether the package imports the package with the given
// path.
func Imports(pkg *types.Package, path string) bool {
	for _, imported := range pkg.Imports() {
		if imported.Path() == path {
			return true
		}
	}
	return false
}

// Qualified names a package-level object or type by its package path and
// name.
type Qualified struct {
	// Package is the import path of the declaring package.
	Package string
	// Name is the object's name.
	Name string
}

// Is reports whether obj is the named object.
func (q Qualified) Is(obj types.Object) bool {
	return obj != nil && obj.Pkg() != nil && obj.Pkg().Path() == q.Package && obj.Name() == q.Name
}

// PackageLevel reports whether obj is the named object and is declared at
// package level, as opposed to being a method or field of the same name.
func (q Qualified) PackageLevel(obj types.Object) bool {
	return q.Is(obj) && obj.Parent() == obj.Pkg().Scope()
}

// Named reports whether t is the named type.
func (q Qualified) Named(t types.Type) bool {
	named, ok := types.Unalias(t).(*types.Named)
	return ok && q.Is(named.Obj())
}

// Pointer reports whether t is a pointer to the named type.
func (q Qualified) Pointer(t types.Type) bool {
	pointer, ok := types.Unalias(t).(*types.Pointer)
	return ok && q.Named(pointer.Elem())
}
