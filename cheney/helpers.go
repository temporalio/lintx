package cheney

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

const (
	testFileSuffix    = "_test.go"
	mainPackage       = "main"
	pathErrors        = "errors"
	constructorPrefix = "New"
	errorName         = "error"
	levelLog          = "log"
	pathSeparator     = "/"
	// panicName is the name of the builtin panic, and of the log level whose
	// calls panic.
	panicName = "panic"
	// none is the empty string, returned when there is no answer.
	none = ""
)

// inspect calls visit for every node in the files.
func inspect(files []*ast.File, visit func(node ast.Node)) {
	for _, file := range files {
		ast.Inspect(file, func(node ast.Node) bool {
			visit(node)
			return true
		})
	}
}

// callee returns the function or method a call invokes, if it is known
// statically or is an interface method.
func callee(pass *analysis.Pass, call *ast.CallExpr) *types.Func {
	fn, _ := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	return fn
}

// isFunction reports whether a call invokes the package-level function
// pkgPath.name.
func isFunction(pass *analysis.Pass, call *ast.CallExpr, pkgPath, name string) bool {
	fn := callee(pass, call)
	return fn != nil && fn.Pkg() != nil && fn.Signature().Recv() == nil && fn.Pkg().Path() == pkgPath && fn.Name() == name
}

// callsPanic reports whether a call is a call of the builtin panic.
func callsPanic(pass *analysis.Pass, call *ast.CallExpr) bool {
	ident, ok := ast.Unparen(call.Fun).(*ast.Ident)
	_, builtin := pass.TypesInfo.Uses[ident].(*types.Builtin)
	return ok && builtin && ident.Name == panicName
}

// deref removes one level of pointer.
func deref(typ types.Type) types.Type {
	if pointer, ok := typ.(*types.Pointer); ok {
		return pointer.Elem()
	}
	return typ
}

// errorType returns the predeclared error type.
func errorType() types.Type {
	return types.Universe.Lookup(errorName).Type()
}

// errorInterface returns the error interface.
func errorInterface() *types.Interface {
	var iface *types.Interface
	switch underlying := errorType().Underlying().(type) {
	case *types.Interface:
		iface = underlying
	}
	return iface
}

// signatureOf returns the signature of a function object.
func signatureOf(obj types.Object) *types.Signature {
	var signature *types.Signature
	switch typ := obj.Type().(type) {
	case *types.Signature:
		signature = typ
	}
	return signature
}

// isError reports whether typ implements error.
func isError(typ types.Type) bool {
	return typ != nil && types.Implements(typ, errorInterface())
}

// isAPI reports whether a declaration is an exported function, or an
// exported method of an exported type.
func isAPI(decl *ast.FuncDecl) bool {
	if !decl.Name.IsExported() {
		return false
	}
	if decl.Recv == nil {
		return true
	}
	receiver := decl.Recv.List[0].Type
	if star, ok := receiver.(*ast.StarExpr); ok {
		receiver = star.X
	}
	switch generic := receiver.(type) {
	case *ast.IndexExpr:
		receiver = generic.X
	case *ast.IndexListExpr:
		receiver = generic.X
	}
	ident, ok := receiver.(*ast.Ident)
	return ok && ident.IsExported()
}

// splitWords splits an identifier into lower-cased words at case changes,
// digits and underscores: "parseHTTPRequest2" gives parse, http, request.
func splitWords(name string) []string {
	var words []string
	runes := []rune(name)
	start := -1
	for index, char := range runes {
		if !unicode.IsLetter(char) {
			if start >= 0 {
				words = append(words, strings.ToLower(string(runes[start:index])))
			}
			start = -1
			continue
		}
		if start >= 0 && unicode.IsUpper(char) && wordBreak(runes, index) {
			words = append(words, strings.ToLower(string(runes[start:index])))
			start = index
		}
		if start < 0 {
			start = index
		}
	}
	if start >= 0 {
		words = append(words, strings.ToLower(string(runes[start:])))
	}
	return words
}

// wordBreak reports whether an upper-case letter at index starts a new word:
// it follows a lower-case letter, or it is followed by one and follows an
// upper-case letter.
func wordBreak(runes []rune, index int) bool {
	if unicode.IsLower(runes[index-1]) {
		return true
	}
	return index+1 < len(runes) && unicode.IsLower(runes[index+1])
}

// line returns the line of a position.
func line(pass *analysis.Pass, pos token.Pos) int {
	return pass.Fset.Position(pos).Line
}

// walk calls visit for every node under node, with the node's ancestors,
// nearest last.
func walk(node ast.Node, visit func(child ast.Node, parents []ast.Node)) {
	var stack []ast.Node
	ast.Inspect(node, func(child ast.Node) bool {
		if child == nil {
			stack = stack[:len(stack)-1]
			return false
		}
		visit(child, stack)
		stack = append(stack, child)
		return true
	})
}

// commentAbove returns the comment group that ends on the line above a node
// and starts in the same column, or nil.
func commentAbove(pass *analysis.Pass, file *ast.File, node ast.Node) *ast.CommentGroup {
	position := pass.Fset.Position(node.Pos())
	for _, group := range file.Comments {
		start := pass.Fset.Position(group.Pos())
		if line(pass, group.End()) == position.Line-1 && start.Column == position.Column {
			return group
		}
	}
	return nil
}
