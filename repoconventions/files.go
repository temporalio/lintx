package repoconventions

import (
	"go/ast"
	"go/build/constraint"
	"go/token"
	"slices"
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

// buildConstraint returns the constraint the go command applies to the
// file, or nil. As in go/build, a //go:build line among the comments before
// the package clause controls; without one, every // +build line in the
// leading run of // comments that a blank line separates from the rest of
// the file applies, and the lines are ANDed.
func (p parsed) buildConstraint() constraint.Expr {
	type plusLine struct {
		line int
		expr constraint.Expr
	}
	var plus []plusLine
	end := p.fset.Position(p.file.Package).Line
	commented := map[int]bool{}
	leading := true
	for _, group := range p.file.Comments {
		if group.Pos() > p.file.Package {
			break
		}
		for _, comment := range group.List {
			if constraint.IsGoBuild(comment.Text) {
				expr, err := constraint.Parse(comment.Text)
				if err != nil {
					return nil
				}
				return expr
			}
			if !leading {
				continue
			}
			line := p.fset.Position(comment.Slash).Line
			if strings.HasPrefix(comment.Text, "/*") {
				end, leading = line, false
				continue
			}
			commented[line] = true
			if constraint.IsPlusBuild(comment.Text) {
				if expr, err := constraint.Parse(comment.Text); err == nil {
					plus = append(plus, plusLine{line: line, expr: expr})
				}
			}
		}
	}
	blank := end - 1
	for blank > 0 && commented[blank] {
		blank--
	}
	var combined constraint.Expr
	for _, entry := range plus {
		switch {
		case entry.line > blank:
		case combined == nil:
			combined = entry.expr
		default:
			combined = &constraint.AndExpr{X: combined, Y: entry.expr}
		}
	}
	return combined
}

// importPaths returns the file's import paths.
func (p parsed) importPaths() []string {
	paths := make([]string, len(p.file.Imports))
	for index, spec := range p.file.Imports {
		paths[index] = unquote(spec.Path.Value)
	}
	return paths
}

// requiresTag reports whether expr can be satisfied only with tag set: no
// assignment of the other tags it names makes it true while tag is unset.
// A negated tag, as in !race, is satisfied by leaving that tag unset.
func requiresTag(expr constraint.Expr, tag string) bool {
	if expr == nil {
		return false
	}
	if !couldEvaluateTo(expr, tag, true) {
		return true
	}
	others := slices.DeleteFunc(tagsOf(expr), func(name string) bool { return name == tag })
	// Repeated tags can make the tree check inconclusive. Bound the exact
	// search and treat inconclusive larger expressions as optional.
	const maxOtherTags = 16
	if len(others) > maxOtherTags {
		return false
	}
	bits := make(map[string]uint, len(others))
	for index, name := range others {
		bits[name] = 1 << index
	}
	for assignment := range uint(1) << len(others) {
		if expr.Eval(func(name string) bool { return assignment&bits[name] != 0 }) {
			return false
		}
	}
	return true
}

// couldEvaluateTo holds tag false and lets each occurrence of another tag
// vary independently. This can prove impossibility despite correlations.
func couldEvaluateTo(expr constraint.Expr, tag string, want bool) bool {
	switch expr := expr.(type) {
	case *constraint.TagExpr:
		return expr.Tag != tag || !want
	case *constraint.NotExpr:
		return couldEvaluateTo(expr.X, tag, !want)
	case *constraint.AndExpr:
		if want {
			return couldEvaluateTo(expr.X, tag, true) && couldEvaluateTo(expr.Y, tag, true)
		}
		return couldEvaluateTo(expr.X, tag, false) || couldEvaluateTo(expr.Y, tag, false)
	case *constraint.OrExpr:
		if want {
			return couldEvaluateTo(expr.X, tag, true) || couldEvaluateTo(expr.Y, tag, true)
		}
		return couldEvaluateTo(expr.X, tag, false) && couldEvaluateTo(expr.Y, tag, false)
	default:
		return true
	}
}

// tagsOf returns the tags expr names, once each.
func tagsOf(expr constraint.Expr) []string {
	var tags []string
	var visit func(constraint.Expr)
	visit = func(expr constraint.Expr) {
		switch expr := expr.(type) {
		case *constraint.NotExpr:
			visit(expr.X)
		case *constraint.AndExpr:
			visit(expr.X)
			visit(expr.Y)
		case *constraint.OrExpr:
			visit(expr.X)
			visit(expr.Y)
		case *constraint.TagExpr:
			if !slices.Contains(tags, expr.Tag) {
				tags = append(tags, expr.Tag)
			}
		}
	}
	visit(expr)
	return tags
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
