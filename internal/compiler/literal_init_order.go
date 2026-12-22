package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

// One selected source file per package, no globals, opaque imports or other
// functions: the sorted-ready package sequence is the whole initialization
// sequence. Do not implicitly choose an order for multiple files/init bodies.
func (c *Compiler) literalInitSequence(order []*Package, command *Package, tests string) *closedPackageInitPlan {
	if len(order) < 2 || tests != "omit" {
		return nil
	}
	p := &closedPackageInitPlan{literalInits: map[*Package]*ast.FuncDecl{}}
	for _, q := range order {
		if len(q.Files) != 1 || q.ForTest != "" || c.testOnly[q.ImportPath] {
			return nil
		}
		f := q.Files[0]
		if strings.HasSuffix(c.fs.Position(f.Pos()).Filename, "_test.go") {
			return nil
		}
		for _, g := range f.Comments {
			for _, comment := range g.List {
				if strings.HasPrefix(comment.Text, "//go:") || strings.HasPrefix(comment.Text, "//line ") || strings.HasPrefix(comment.Text, "/*line ") {
					return nil
				}
			}
		}
		for _, im := range f.Imports {
			if im.Name == nil || im.Name.Name != "_" || !c.closedInitLocalImport(q, im) {
				return nil
			}
		}
		for _, d := range f.Decls {
			if g, ok := d.(*ast.GenDecl); ok && g.Tok == token.IMPORT {
				continue
			}
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || fn.Body == nil {
				return nil
			}
			if q == command && fn.Name.Name == "main" && len(fn.Body.List) == 0 {
				continue
			}
			if fn.Name.Name != "init" || p.literalInits[q] != nil || len(fn.Body.List) == 0 {
				return nil
			}
			for _, s := range fn.Body.List {
				st, ok := s.(*ast.ExprStmt)
				if !ok {
					return nil
				}
				call, ok := ast.Unparen(st.X).(*ast.CallExpr)
				if !ok || len(call.Args) != 1 || call.Ellipsis.IsValid() {
					return nil
				}
				id, ok := ast.Unparen(call.Fun).(*ast.Ident)
				if !ok || q.Info.ObjectOf(id) != types.Universe.Lookup("println") {
					return nil
				}
				arg, ok := ast.Unparen(call.Args[0]).(*ast.BasicLit)
				if !ok || arg.Kind != token.STRING {
					return nil
				}
				tv := q.Info.Types[arg]
				if tv.Value == nil || tv.Value.Kind() != constant.String {
					return nil
				}
			}
			p.literalInits[q] = fn
		}
		p.units = append(p.units, closedPackageInitUnit{pkg: q})
	}
	if len(p.literalInits) == 0 {
		return nil
	}
	return p
}

func (e Emitter) literalInitBody(d *ast.FuncDecl) string {
	if p := e.c.closedPackageInit; p == nil || p.literalInits[e.p] != d {
		return ""
	}
	var out strings.Builder
	out.WriteString("pub(crate) fn __rg_literal_init() {\n")
	for _, s := range d.Body.List {
		// The plan checked the underlying builtin identifier. Emit that same
		// callee; general call emission distinguishes parenthesized syntax.
		// Keep all source AST nodes and typed arguments unchanged.
		st := *s.(*ast.ExprStmt)
		call := *ast.Unparen(st.X).(*ast.CallExpr)
		call.Fun = ast.Unparen(call.Fun)
		st.X = &call
		out.WriteString(e.stmt(&st, nil))
	}
	out.WriteString("}\n")
	return out.String()
}
