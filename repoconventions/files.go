package repoconventions

import (
	"go/ast"
	"go/build/constraint"
	"go/parser"
	"go/token"
	"io/fs"
	"strconv"
	"strings"
)

// isGoFile reports whether the path is a Go source file.
func isGoFile(name string) bool {
	return strings.HasSuffix(name, goSuffix)
}

// isGoTest reports whether the path is a Go test file.
func isGoTest(name string) bool {
	return strings.HasSuffix(name, testSuffix)
}

// parsed is one parsed Go file.
type parsed struct {
	name string
	file *ast.File
	fset *token.FileSet
}

// parseFile parses a Go file of the repository with its comments. It
// reports false when the file cannot be read or parsed.
func parseFile(files fs.FS, name string, mode parser.Mode) (parsed, bool) {
	content, err := fs.ReadFile(files, name)
	if err != nil {
		return parsed{}, false
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, name, content, mode|parser.ParseComments)
	if err != nil {
		return parsed{}, false
	}
	return parsed{name: name, file: file, fset: fset}, true
}

// buildConstraint returns the file's //go:build expression, or nil.
func (p parsed) buildConstraint() constraint.Expr {
	for _, group := range p.file.Comments {
		if group.Pos() > p.file.Package {
			break
		}
		for _, comment := range group.List {
			if expr, err := constraint.Parse(comment.Text); err == nil {
				return expr
			}
		}
	}
	return nil
}

// importPaths returns the file's import paths.
func (p parsed) importPaths() []string {
	paths := make([]string, len(p.file.Imports))
	for index, spec := range p.file.Imports {
		paths[index] = unquote(spec.Path.Value)
	}
	return paths
}

// requiresTag reports whether expr can be satisfied only with tag set.
func requiresTag(expr constraint.Expr, tag string) bool {
	return expr != nil && !expr.Eval(func(name string) bool { return name != tag })
}

// mentionsTag reports whether expr mentions tag.
func mentionsTag(expr constraint.Expr, tag string) bool {
	switch expr := expr.(type) {
	case *constraint.NotExpr:
		return mentionsTag(expr.X, tag)
	case *constraint.AndExpr:
		return mentionsTag(expr.X, tag) || mentionsTag(expr.Y, tag)
	case *constraint.OrExpr:
		return mentionsTag(expr.X, tag) || mentionsTag(expr.Y, tag)
	}
	named, ok := expr.(*constraint.TagExpr)
	return ok && named.Tag == tag
}

// unquote returns a quoted import path without its quotes.
func unquote(field string) string {
	if unquoted, err := strconv.Unquote(field); err == nil {
		return unquoted
	}
	return field
}
