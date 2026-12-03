package ryer

import (
	"go/ast"
	"go/types"
	"reflect"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/temporalio/lintx/internal/syntax"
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
		if named := syntax.NamedOf(t); named != nil {
			targets[named.Obj()] = true
		}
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
				record(pass.TypesInfo.TypeOf(call.Args[1]))
			case (qualified{Package: jsonPath, Name: "Decode"}).Is(callee):
				record(pass.TypesInfo.TypeOf(call.Args[0]))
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
// (*json.Encoder).Encode. A request type the program encodes is one it
// sends, not one it receives.
func encodeTargets(pass *analysis.Pass, files []*ast.File) map[types.Object]bool {
	targets := map[types.Object]bool{}
	encoders := []qualified{{Package: jsonPath, Name: "Marshal"}, {Package: jsonPath, Name: "MarshalIndent"}, {Package: jsonPath, Name: "Encode"}}
	for _, file := range files {
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			callee := typeutil.Callee(pass.TypesInfo, call)
			if !slices.ContainsFunc(encoders, func(encoder qualified) bool { return encoder.Is(callee) }) {
				return true
			}
			if named := syntax.NamedOf(pass.TypesInfo.TypeOf(call.Args[0])); named != nil {
				targets[named.Obj()] = true
			}
			return true
		})
	}
	return targets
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
		if !isValidSignature(method.Signature()) {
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

func isValidSignature(signature *types.Signature) bool {
	if signature.Params().Len() != 1 || signature.Results().Len() != 1 {
		return false
	}
	problems := types.NewMap(types.Typ[types.String], types.Typ[types.String])
	return contextType().Named(signature.Params().At(0).Type()) &&
		types.Identical(signature.Results().At(0).Type(), problems)
}
