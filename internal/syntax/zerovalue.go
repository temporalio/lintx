package syntax

import (
	"go/ast"
	"go/token"
	"go/types"
	"regexp"
	"slices"
)

// zeroValueReadyPattern matches a doc comment declaring that a type's zero
// value is ready to use, as sync.WaitGroup's and bytes.Buffer's do.
var zeroValueReadyPattern = regexp.MustCompile(`(?i)\bzero[- ]value\b[^.]*\b(is|are)\b[^.]*\b(valid|usable|ready|useful)\b`)

// atomicValue is sync/atomic.Value, whose zero value loads nil.
func atomicValue() Qualified {
	return Qualified{Package: "sync/atomic", Name: "Value"}
}

// commaOKResults is how many results a comma-ok type assertion assigns.
const commaOKResults = 2

// negationPattern matches a word that turns such a declaration around, as
// in "the zero value is not usable".
var negationPattern = regexp.MustCompile(`(?i)\b(not|never)\b|n't\b`)

// ZeroValueUseful reports whether the zero value of the struct type named,
// declared in the files, works without initialisation: its doc comment
// declares the zero value valid, usable, ready or useful, as
// sync.WaitGroup's does, or nothing in the files uses a field of it, or of a
// struct of the package it holds by value, in a way that fails while the
// field is nil. Such uses are writing to an element of a map, sending to,
// receiving from, ranging over or closing a channel, calling a function,
// reaching through a pointer (dereferencing it, or selecting a field or
// method of it, directly or as an embedded field), calling a method of an
// interface, and asserting the type of what an atomic.Value loads without
// the comma-ok form, which panics while it holds nothing. A field the files compare with nil is not counted: the code
// handles its nil value, as lazy initialisation does. The types of other
// packages, whose code the files do not show, are taken to have useful zero
// values.
func ZeroValueUseful(info *types.Info, files []*ast.File, named *types.Named) bool {
	if declaredUseful(info, files, named.Origin().Obj()) {
		return true
	}
	return !needsInit(named, failingFields(info, files), named.Obj().Pkg(), map[*types.Named]bool{})
}

// declaredUseful reports whether the doc comment of the declaration of
// typeName declares its zero value ready to use.
func declaredUseful(info *types.Info, files []*ast.File, typeName *types.TypeName) bool {
	for _, file := range files {
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.TYPE {
				continue
			}
			for _, spec := range gen.Specs {
				if spec, _ := spec.(*ast.TypeSpec); info.Defs[spec.Name] == typeName {
					return declaresReady(gen.Doc) || declaresReady(spec.Doc)
				}
			}
		}
	}
	return false
}

func declaresReady(doc *ast.CommentGroup) bool {
	if doc == nil {
		return false
	}
	return slices.ContainsFunc(zeroValueReadyPattern.FindAllString(doc.Text(), -1), func(declaration string) bool {
		return !negationPattern.MatchString(declaration)
	})
}

// needsInit reports whether t, a type of pkg, holds a field in failing,
// itself or in a struct of pkg it holds by value or in an array.
func needsInit(t types.Type, failing map[*types.Var]bool, pkg *types.Package, seen map[*types.Named]bool) bool {
	switch t := types.Unalias(t).(type) {
	case *types.Array:
		return needsInit(t.Elem(), failing, pkg, seen)
	case *types.Named:
		origin := t.Origin()
		if origin.Obj().Pkg() != pkg || seen[origin] {
			return false
		}
		seen[origin] = true
		return needsInit(origin.Underlying(), failing, pkg, seen)
	case *types.Struct:
		for field := range t.Fields() {
			if failing[field] || needsInit(field.Type(), failing, pkg, seen) {
				return true
			}
		}
	}
	return false
}

// fieldUses collects the struct fields the files use in a way that fails
// while they are nil, and those they compare with nil.
type fieldUses struct {
	info    *types.Info
	failing map[*types.Var]bool
	handled map[*types.Var]bool
	// commaOK holds the type assertions whose second result reports failure.
	commaOK map[*ast.TypeAssertExpr]bool
}

// failingFields returns the struct fields, as declared by their generic
// type rather than an instance of it, that the files use in a way that fails
// while they are nil and never compare with nil.
func failingFields(info *types.Info, files []*ast.File) map[*types.Var]bool {
	uses := fieldUses{
		info: info, failing: map[*types.Var]bool{}, handled: map[*types.Var]bool{},
		commaOK: map[*ast.TypeAssertExpr]bool{},
	}
	for _, file := range files {
		ast.Inspect(file, func(node ast.Node) bool {
			uses.visit(node)
			return true
		})
	}
	for field := range uses.handled {
		delete(uses.failing, field)
	}
	return uses.failing
}

func (u fieldUses) visit(node ast.Node) {
	switch node := node.(type) {
	case *ast.AssignStmt:
		for _, target := range node.Lhs {
			u.indexed(target)
		}
		u.checked(len(node.Lhs), node.Rhs)
	case *ast.ValueSpec:
		u.checked(len(node.Names), node.Values)
	case *ast.TypeAssertExpr:
		if node.Type != nil && !u.commaOK[node] {
			u.loaded(node.X)
		}
	case *ast.IncDecStmt:
		u.indexed(node.X)
	case *ast.SendStmt:
		u.mark(node.Chan, isChan)
	case *ast.UnaryExpr:
		if node.Op == token.ARROW {
			u.mark(node.X, isChan)
		}
	case *ast.RangeStmt:
		u.mark(node.X, isChan)
	case *ast.CallExpr:
		u.mark(node.Fun, isFunc)
		if builtin, ok := u.info.Uses[calledIdent(node)].(*types.Builtin); ok && builtin.Name() == "close" {
			u.mark(node.Args[0], isChan)
		}
	case *ast.StarExpr:
		u.mark(node.X, isPointer)
	case *ast.SelectorExpr:
		u.mark(node.X, isReference)
		u.embedded(u.info.Selections[node])
	case *ast.BinaryExpr:
		if node.Op == token.EQL || node.Op == token.NEQ {
			u.compared(node.X, node.Y)
			u.compared(node.Y, node.X)
		}
	}
}

// checked records the type assertion of a comma-ok assignment of values to
// count targets.
func (u fieldUses) checked(count int, values []ast.Expr) {
	if count != commaOKResults || len(values) != 1 {
		return
	}
	if assertion, ok := ast.Unparen(values[0]).(*ast.TypeAssertExpr); ok {
		u.commaOK[assertion] = true
	}
}

// loaded records the atomic.Value field whose Load method expr calls.
func (u fieldUses) loaded(expr ast.Expr) {
	call, ok := ast.Unparen(expr).(*ast.CallExpr)
	if !ok {
		return
	}
	selector, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || selector.Sel.Name != "Load" {
		return
	}
	if field, ok := u.field(selector.X); ok && atomicValue().Named(field.Type()) {
		u.failing[field] = true
	}
}

// field returns the struct field expr selects, and whether it selects one.
func (u fieldUses) field(expr ast.Expr) (*types.Var, bool) {
	selector, ok := ast.Unparen(expr).(*ast.SelectorExpr)
	if !ok {
		return nil, false
	}
	selection := u.info.Selections[selector]
	if selection == nil || selection.Kind() != types.FieldVal {
		return nil, false
	}
	field, _ := selection.Obj().(*types.Var)
	return field.Origin(), true
}

// mark records that expr, when it selects a field whose type is of the kind,
// is used in a way that fails while the field is nil.
func (u fieldUses) mark(expr ast.Expr, kind func(types.Type) bool) {
	field, ok := u.field(expr)
	if !ok {
		return
	}
	// A field of a type parameter's type may hold a value type.
	if _, generic := field.Type().(*types.TypeParam); !generic && kind(field.Type().Underlying()) {
		u.failing[field] = true
	}
}

// indexed records an assignment to an element of a map field.
func (u fieldUses) indexed(target ast.Expr) {
	if index, ok := ast.Unparen(target).(*ast.IndexExpr); ok {
		u.mark(index.X, isMap)
	}
}

// embedded records the embedded pointer and interface fields a selection
// reaches through to a promoted field or method.
func (u fieldUses) embedded(selection *types.Selection) {
	if selection == nil {
		return
	}
	path := selection.Index()
	typ := selection.Recv()
	for _, index := range path[:len(path)-1] {
		// Only embedded structs, or pointers to them, lie on the way.
		structure, _ := deref(typ).Underlying().(*types.Struct)
		field := structure.Field(index)
		if isReference(field.Type().Underlying()) {
			u.failing[field.Origin()] = true
		}
		typ = field.Type()
	}
}

// compared records that operand, when it selects a field, is compared with
// other when other is nil.
func (u fieldUses) compared(operand, other ast.Expr) {
	ident, ok := ast.Unparen(other).(*ast.Ident)
	if !ok {
		return
	}
	if _, isNil := u.info.Uses[ident].(*types.Nil); !isNil {
		return
	}
	if field, ok := u.field(operand); ok {
		u.handled[field] = true
	}
}

// calledIdent returns the identifier a call names, or nil.
func calledIdent(call *ast.CallExpr) *ast.Ident {
	ident, _ := ast.Unparen(call.Fun).(*ast.Ident)
	return ident
}

func deref(t types.Type) types.Type {
	if pointer, ok := t.Underlying().(*types.Pointer); ok {
		return pointer.Elem()
	}
	return t
}

func isMap(t types.Type) bool {
	_, ok := t.(*types.Map)
	return ok
}

func isChan(t types.Type) bool {
	_, ok := t.(*types.Chan)
	return ok
}

func isFunc(t types.Type) bool {
	_, ok := t.(*types.Signature)
	return ok
}

func isPointer(t types.Type) bool {
	_, ok := t.(*types.Pointer)
	return ok
}

// isReference reports whether reaching through a value of type t fails
// while it is nil: a pointer or an interface.
func isReference(t types.Type) bool {
	_, ok := t.(*types.Interface)
	return ok || isPointer(t)
}
