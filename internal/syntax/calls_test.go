package syntax_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"

	"github.com/temporalio/lintx/internal/syntax"
)

func TestCalleeName(t *testing.T) {
	t.Parallel()
	tests := map[string]string{
		"f()":           "f",
		"x.m()":         "m",
		"(f)()":         "f",
		"a.b.c()":       "c",
		"func() {}()":   "",
		"fs[0]()":       "",
		"(x.Method)(1)": "Method",
	}
	for source, want := range tests {
		t.Run(source, func(t *testing.T) {
			t.Parallel()
			expression, err := parser.ParseExpr(source)
			if err != nil {
				t.Fatalf("parsing %s: %v", source, err)
			}
			call, ok := expression.(*ast.CallExpr)
			if !ok {
				t.Fatalf("%s is not a call", source)
			}
			if got := syntax.CalleeName(call); got != want {
				t.Errorf("CalleeName(%s) = %q, want %q", source, got, want)
			}
		})
	}
}

// signature is the signature of a function with no parameters or results.
func signature() *types.Signature {
	return types.NewSignatureType(nil, nil, nil, nil, nil, false)
}

// function returns a package-level function in the package path.
func function(path, name string) *types.Func {
	var pkg *types.Package
	if path != "" {
		pkg = types.NewPackage(path, path[strings.LastIndex(path, "/")+1:])
	}
	return types.NewFunc(token.NoPos, pkg, name, signature())
}

// method returns a method of a named type declared in example.com/x.
func method(typeName, name string) *types.Func {
	pkg := types.NewPackage("example.com/x", "x")
	named := types.NewNamed(types.NewTypeName(token.NoPos, pkg, typeName, nil), types.NewStruct(nil, nil), nil)
	receiver := types.NewVar(token.NoPos, pkg, "r", types.NewPointer(named))
	return types.NewFunc(token.NoPos, pkg, name, types.NewSignatureType(receiver, nil, nil, nil, nil, false))
}

// interfaceMethod returns a method of an unnamed interface in package log.
func interfaceMethod(name string) *types.Func {
	pkg := types.NewPackage("log", "log")
	iface := types.NewInterfaceType(nil, nil)
	receiver := types.NewVar(token.NoPos, pkg, "r", iface)
	return types.NewFunc(token.NoPos, pkg, name, types.NewSignatureType(receiver, nil, nil, nil, nil, false))
}

func TestLogLevel(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		fn   *types.Func
		want string
	}{
		{name: "log.Printf", fn: function("log", "Printf"), want: "print"},
		{name: "log.Println", fn: function("log", "Println"), want: "print"},
		{name: "slog.InfoContext", fn: function("log/slog", "InfoContext"), want: "info"},
		{name: "slog.LogAttrs", fn: function("log/slog", "LogAttrs"), want: "logattrs"},
		{name: "zap.Errorw", fn: function("go.uber.org/zap", "Errorw"), want: "error"},
		{name: "log.Writer", fn: function("log", "Writer")},
		{name: "fmt.Printf", fn: function("fmt", "Printf")},
		{name: "no package", fn: function("", "Printf")},
		{name: "nil", fn: nil},
		{name: "logger method", fn: method("RequestLogger", "Warnf"), want: "warn"},
		{name: "other method", fn: method("Thing", "Info")},
		{name: "unnamed receiver in a log package", fn: interfaceMethod("Fatal"), want: "fatal"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			if got := syntax.LogLevel(test.fn); got != test.want {
				t.Errorf("LogLevel(%s) = %q, want %q", test.name, got, test.want)
			}
		})
	}
}
