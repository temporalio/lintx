package syntax

import (
	"go/ast"
	"go/types"
	"slices"
	"strings"
)

// CalleeName returns the name a call is written with: the function's name or
// the selected method's name, or "" for any other expression.
func CalleeName(call *ast.CallExpr) string {
	switch fun := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		return fun.Name
	case *ast.SelectorExpr:
		return fun.Sel.Name
	}
	return ""
}

// loggerWord marks a type whose methods are log calls.
const loggerWord = "logger"

// logPackages are the import paths of the logging packages.
func logPackages() []string {
	return []string{"log", "log/slog", "go.uber.org/zap"}
}

// logVerbs are the logging method names, without suffixes, lower-cased.
func logVerbs() []string {
	return []string{"print", "debug", "info", "warn", "warning", "error", "fatal", "panic", "dpanic", "log", "logattrs"}
}

// LogLevel returns the lower-cased logging verb of a call to fn, such as
// "info" or "error", or "" when fn is not a log function. A log function
// belongs to a logging package (log, log/slog, go.uber.org/zap) or is a
// method of a type whose name contains "logger". Its name, without a Context
// suffix and then one of the suffixes ln, f or w, is a logging verb.
func LogLevel(fn *types.Func) string {
	if fn == nil || fn.Pkg() == nil || !isLoggerFunc(fn) {
		return ""
	}
	name := strings.TrimSuffix(fn.Name(), "Context")
	for _, suffix := range []string{"ln", "f", "w"} {
		if trimmed, ok := strings.CutSuffix(name, suffix); ok {
			name = trimmed
			break
		}
	}
	level := strings.ToLower(name)
	if slices.Contains(logVerbs(), level) {
		return level
	}
	return ""
}

// isLoggerFunc reports whether fn belongs to a logging package or to a type
// whose name contains "logger".
func isLoggerFunc(fn *types.Func) bool {
	if recv := fn.Signature().Recv(); recv != nil {
		if named := NamedOf(recv.Type()); named != nil {
			return strings.Contains(strings.ToLower(named.Obj().Name()), loggerWord)
		}
	}
	return slices.Contains(logPackages(), fn.Pkg().Path())
}
