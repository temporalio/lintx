package ryer

import (
	"go/ast"
	"go/types"
	"reflect"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

const (
	validName     = "Valid"
	requestSuffix = "Request"
)

func checkValidMethod(pass *analysis.Pass) {
	files := httpFiles(pass)
	decoded := decodeTargets(pass, files)
	encoded := encodeTargets(pass, files)
	for _, file := range files {
		ast.Inspect(file, func(n ast.Node) bool {
			if spec, ok := n.(*ast.TypeSpec); ok {
				checkValidType(pass, spec, decoded, encoded)
			}
			return true
		})
	}
}

// decodeTargets returns the named types the files decode JSON into: the
// target of json.Unmarshal or (*json.Decoder).Decode, or a type argument
// of a generic function that takes an *http.Request, such as decode[T].
func decodeTargets(pass *analysis.Pass, files []*ast.File) map[types.Object]bool {
	targets := map[types.Object]bool{}
	record := func(t types.Type) {
		walkJSONType(t, func(t types.Type) {
			if named, ok := t.(*types.Named); ok {
				targets[named.Obj()] = true
			}
		})
	}
	for _, file := range files {
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			callee := typeutil.Callee(pass.TypesInfo, call)
			switch {
			case (qualified{Package: jsonPath, Name: "Unmarshal"}).PackageLevel(callee):
				record(argType(pass, call, 1))
			case (qualified{Package: jsonPath, Name: "Decode"}).Is(callee):
				record(argType(pass, call, 0))
			case takesRequest(pass, call):
				instance := pass.TypesInfo.Instances[funcName(call.Fun)]
				for t := range instance.TypeArgs.Types() {
					record(t)
				}
			}
			return true
		})
	}
	return targets
}

// encodeTargets returns the named types the files encode as JSON: the
// first argument of json.Marshal, json.MarshalIndent or
// (*json.Encoder).Encode, including types passed through generic helpers.
// A request type the program encodes is one it sends, not one it receives.
func encodeTargets(pass *analysis.Pass, files []*ast.File) map[types.Object]bool {
	targets := map[types.Object]bool{}
	params := map[*types.TypeParam]bool{}
	record := func(t types.Type) {
		walkJSONType(t, func(t types.Type) {
			switch t := t.(type) {
			case *types.Named:
				targets[t.Obj()] = true
			case *types.TypeParam:
				params[t] = true
			}
		})
	}
	encoders := []qualified{{Package: jsonPath, Name: "Marshal"}, {Package: jsonPath, Name: "MarshalIndent"}, {Package: jsonPath, Name: "Encode"}}
	type genericCall struct {
		params *types.TypeParamList
		args   *types.TypeList
	}
	var genericCalls []genericCall
	for _, file := range files {
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			callee := typeutil.Callee(pass.TypesInfo, call)
			if slices.ContainsFunc(encoders, func(encoder qualified) bool { return encoder.Is(callee) }) {
				record(argType(pass, call, 0))
			}
			if fn, ok := callee.(*types.Func); ok && fn.Pkg() == pass.Pkg {
				instance := pass.TypesInfo.Instances[funcName(call.Fun)]
				if instance.TypeArgs.Len() > 0 {
					genericCalls = append(genericCalls, genericCall{fn.Origin().Signature().TypeParams(), instance.TypeArgs})
				}
			}
			return true
		})
	}
	for previous := -1; previous != len(params); {
		previous = len(params)
		for _, call := range genericCalls {
			for i := range min(call.args.Len(), call.params.Len()) {
				if params[call.params.At(i)] {
					record(call.args.At(i))
				}
			}
		}
	}
	return targets
}

func walkJSONType(t types.Type, visit func(types.Type)) {
	var seen typeutil.Map
	var walk func(types.Type)
	walk = func(t types.Type) {
		if t == nil {
			return
		}
		t = types.Unalias(t)
		if seen.At(t) != nil {
			return
		}
		seen.Set(t, true)
		visit(t)
		switch t := t.(type) {
		case *types.Named:
			walk(t.Underlying())
		case *types.Pointer:
			walk(t.Elem())
		case *types.Slice:
			walk(t.Elem())
		case *types.Array:
			walk(t.Elem())
		case *types.Map:
			walk(t.Elem())
		case *types.Struct:
			for i := range t.NumFields() {
				field := t.Field(i)
				tag := reflect.StructTag(t.Tag(i)).Get("json")
				if tag != "-" && (field.Exported() || field.Embedded()) {
					walk(field.Type())
				}
			}
		}
	}
	walk(t)
}

// argType returns the type of the call's argument at index i, reading it
// from the tuple when a single multi-valued call supplies all the
// arguments, as in json.Unmarshal(pair()). It returns nil when there is no
// such argument.
func argType(pass *analysis.Pass, call *ast.CallExpr, i int) types.Type {
	if len(call.Args) == 1 {
		if tuple, ok := pass.TypesInfo.TypeOf(call.Args[0]).(*types.Tuple); ok {
			if i < tuple.Len() {
				return tuple.At(i).Type()
			}
			return nil
		}
	}
	if i < len(call.Args) {
		return pass.TypesInfo.TypeOf(call.Args[i])
	}
	return nil
}

// takesRequest reports whether an argument of the call is an *http.Request.
func takesRequest(pass *analysis.Pass, call *ast.CallExpr) bool {
	for _, arg := range call.Args {
		if requestType().Pointer(pass.TypesInfo.TypeOf(arg)) {
			return true
		}
	}
	return false
}

// funcName returns the identifier naming the called function, through
// explicit instantiation and package or receiver selection.
func funcName(fun ast.Expr) *ast.Ident {
	switch fun := ast.Unparen(fun).(type) {
	case *ast.IndexExpr:
		return funcName(fun.X)
	case *ast.IndexListExpr:
		return funcName(fun.X)
	case *ast.SelectorExpr:
		return fun.Sel
	case *ast.Ident:
		return fun
	}
	return nil
}

// hasJSONTag reports whether the struct has a field with a json tag.
func hasJSONTag(structType *types.Struct) bool {
	for i := range structType.NumFields() {
		if _, ok := reflect.StructTag(structType.Tag(i)).Lookup("json"); ok {
			return true
		}
	}
	return false
}

func checkValidType(pass *analysis.Pass, spec *ast.TypeSpec, decoded, encoded map[types.Object]bool) {
	typeName := pass.TypesInfo.Defs[spec.Name]
	obj, _, _ := types.LookupFieldOrMethod(types.NewPointer(typeName.Type()), true, pass.Pkg, validName)
	if method, ok := obj.(*types.Func); ok {
		if !isValidSignature(method.Signature()) && !requiredElsewhere(pass, typeName.Type()) {
			pass.Reportf(spec.Name.Pos(), "%s.Valid should be Valid(ctx context.Context) map[string]string", spec.Name.Name)
		}
		return
	}
	structType, isStruct := typeName.Type().Underlying().(*types.Struct)
	if isStruct && strings.HasSuffix(spec.Name.Name, requestSuffix) && (decoded[typeName] || hasJSONTag(structType) && !encoded[typeName]) {
		pass.Reportf(spec.Name.Pos(), "%s should validate itself with Valid(ctx context.Context) map[string]string",
			spec.Name.Name)
	}
}

// requiredElsewhere reports whether the type, or a pointer to it,
// implements an interface declared in another package that has a method
// named Valid, such as the Claims interface of a JWT library whose Valid
// returns an error. The type's Valid then keeps the signature that package
// requires, which its author cannot change. Generic types and interfaces
// are not compared: implementing needs an instantiation.
func requiredElsewhere(pass *analysis.Pass, t types.Type) bool {
	if generic(t) {
		return false
	}
	pointer := types.NewPointer(t)
	seen := map[*types.Package]bool{}
	var visit func(pkg *types.Package) bool
	visit = func(pkg *types.Package) bool {
		if seen[pkg] {
			return false
		}
		seen[pkg] = true
		scope := pkg.Scope()
		for _, name := range scope.Names() {
			obj, ok := scope.Lookup(name).(*types.TypeName)
			if !ok || obj.IsAlias() || !obj.Exported() || generic(obj.Type()) {
				continue
			}
			iface, ok := obj.Type().Underlying().(*types.Interface)
			if !ok || iface.Empty() || !hasMethod(iface, validName) {
				continue
			}
			if types.Implements(t, iface) || types.Implements(pointer, iface) {
				return true
			}
		}
		return slices.ContainsFunc(pkg.Imports(), visit)
	}
	return slices.ContainsFunc(pass.Pkg.Imports(), visit)
}

// generic reports whether t is a named type with type parameters.
func generic(t types.Type) bool {
	named, ok := t.(*types.Named)
	return ok && named.TypeParams().Len() > 0
}

// hasMethod reports whether the interface has a method with the name.
func hasMethod(iface *types.Interface, name string) bool {
	for method := range iface.Methods() {
		if method.Name() == name {
			return true
		}
	}
	return false
}

func isValidSignature(signature *types.Signature) bool {
	if signature.Params().Len() != 1 || signature.Results().Len() != 1 {
		return false
	}
	problems := types.NewMap(types.Typ[types.String], types.Typ[types.String])
	return contextType().Named(signature.Params().At(0).Type()) &&
		types.Identical(signature.Results().At(0).Type(), problems)
}
