package syntax_test

import (
	"go/ast"
	"go/parser"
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
