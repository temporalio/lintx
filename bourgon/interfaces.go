package bourgon

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

// frameworkImports are the import path prefixes of testing frameworks and
// DSLs. testify/suite is not listed: the parallelsuite lint owns its use.
func frameworkImports() []string {
	return []string{
		"github.com/onsi/ginkgo",
		"github.com/onsi/gomega",
		"github.com/smartystreets/goconvey",
		"gopkg.in/check.v1",
		"github.com/franela/goblin",
	}
}

func checkTestFrameworks(pass *analysis.Pass) {
	for _, file := range syntax.Handwritten(pass.Files) {
		for _, spec := range file.Imports {
			importPath := strings.Trim(spec.Path.Value, "`\"")
			if hasPrefixAny(importPath, frameworkImports()...) {
				pass.Reportf(spec.Pos(), "testing framework %s; use the standard testing package", importPath)
			}
		}
	}
}

// usedTypes returns the types of the parameters and struct fields declared
// in the files.
func usedTypes(pass *analysis.Pass, files []*ast.File) []types.Type {
	var used []types.Type
	for _, file := range files {
		ast.Inspect(file, func(node ast.Node) bool {
			var lists []*ast.FieldList
			switch node := node.(type) {
			case *ast.FuncType:
				lists = append(lists, node.Params)
			case *ast.StructType:
				lists = append(lists, node.Fields)
			case *ast.InterfaceType:
				lists = append(lists, interfaceResults(node)...)
			}
			for _, fields := range lists {
				for _, field := range fields.List {
					typ := field.Type
					if variadic, ok := typ.(*ast.Ellipsis); ok {
						typ = variadic.Elt
					}
					used = append(used, pass.TypesInfo.TypeOf(typ))
				}
			}
			return true
		})
	}
	return used
}

// interfaceResults returns the result lists of an interface's methods. An
// interface that another interface's method returns is part of that
// interface's contract, consumed wherever the other one is.
func interfaceResults(iface *ast.InterfaceType) []*ast.FieldList {
	var lists []*ast.FieldList
	for _, method := range iface.Methods.List {
		if fn, ok := method.Type.(*ast.FuncType); ok && fn.Results != nil {
			lists = append(lists, fn.Results)
		}
	}
	return lists
}

func isUsed(typ types.Type, used []types.Type) bool {
	for _, candidate := range used {
		if types.Identical(candidate, typ) {
			return true
		}
	}
	return false
}

// concreteTypes returns the non-interface types the files declare at
// package level.
func concreteTypes(pass *analysis.Pass, files []*ast.File) []types.Type {
	var found []types.Type
	for _, file := range files {
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, spec := range gen.Specs {
				if spec, ok := spec.(*ast.TypeSpec); ok && !types.IsInterface(pass.TypesInfo.Defs[spec.Name].Type()) {
					found = append(found, pass.TypesInfo.Defs[spec.Name].Type())
				}
			}
		}
	}
	return found
}

// implementedBy reports whether one of the types, or a pointer to one,
// implements iface.
func implementedBy(candidates []types.Type, iface *types.Interface) bool {
	for _, candidate := range candidates {
		if types.Implements(candidate, iface) || types.Implements(types.NewPointer(candidate), iface) {
			return true
		}
	}
	return false
}

// checkInterfaces flags large interfaces, and exported interfaces declared
// next to an implementation that the package does not consume. Only
// hand-written production types count as implementations: a generated
// mock beside a contract is not the producer the rule is about.
func checkInterfaces(pass *analysis.Pass, maxMethods int) {
	files := syntax.Production(pass.Fset, pass.Files)
	used := usedTypes(pass, files)
	implementations := concreteTypes(pass, files)
	for _, file := range files {
		ast.Inspect(file, func(node ast.Node) bool {
			spec, ok := node.(*ast.TypeSpec)
			if !ok {
				return true
			}
			typeName := pass.TypesInfo.Defs[spec.Name]
			iface, ok := typeName.Type().Underlying().(*types.Interface)
			if !ok {
				return true
			}
			if size := iface.NumExplicitMethods() + iface.NumEmbeddeds(); size > maxMethods {
				pass.Reportf(spec.Pos(), "interface %s has %d members (methods and embedded interfaces); keep interfaces small", spec.Name.Name, size)
			}
			if typeName.Exported() && iface.NumMethods() > 0 && !isSealed(iface) && implementedBy(implementations, iface) && !isUsed(typeName.Type(), used) {
				pass.Reportf(spec.Pos(), "interface %s is declared next to its implementation; define it where it is used", spec.Name.Name)
			}
			return true
		})
	}
}

// isSealed reports whether an interface has an unexported method: only its
// own package can implement it, so no consumer could declare it. It is a
// closed set of the package's own types, such as the option type of the
// functional options pattern, not an abstraction of a dependency.
func isSealed(iface *types.Interface) bool {
	for method := range iface.Methods() {
		if !method.Exported() {
			return true
		}
	}
	return false
}
