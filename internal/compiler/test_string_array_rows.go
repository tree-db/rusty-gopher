package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

func constStringArrayRows(t types.Type) *types.Array {
	s, ok := t.(*types.Slice)
	if !ok {
		return nil
	}
	a, ok := s.Elem().(*types.Array)
	if !ok || a.Len() < 1 || a.Len() > 32 || !types.Identical(a.Elem(), types.Typ[types.String]) {
		return nil
	}
	return a
}

// Deny nested storage forms, not just aliases of the exact outer table.
func containsConstStringArrayRows(t types.Type) bool {
	seen := map[types.Type]bool{}
	var has func(types.Type) bool
	has = func(t types.Type) bool {
		t = types.Unalias(t)
		if t == nil || seen[t] {
			return false
		}
		seen[t] = true
		if constStringArrayRows(t) != nil {
			return true
		}
		switch x := t.Underlying().(type) {
		case *types.Slice:
			return constStringArrayRows(x) != nil || has(x.Elem())
		case *types.Array:
			return has(x.Elem())
		case *types.Pointer:
			return has(x.Elem())
		case *types.Map:
			return has(x.Key()) || has(x.Elem())
		case *types.Chan:
			return has(x.Elem())
		case *types.Struct:
			for i := 0; i < x.NumFields(); i++ {
				if has(x.Field(i).Type()) {
					return true
				}
			}
		}
		return false
	}
	return has(t)
}

// Discover emitted candidates before checking any body: a newly portable
// test can expose an unrelated helper's previously unobserved operand
// order. Root selection has already removed unselected declarations.
func (c *Compiler) collectConstStringArrayRowsOrder() {
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			if !strings.HasSuffix(c.fs.File(file.Pos()).Name(), "_test.go") {
				continue
			}
			for _, d := range file.Decls {
				f, ok := d.(*ast.FuncDecl)
				if ok && f.Recv == nil && f.Body != nil && looksLikeGoTest(f.Name.Name, "Test") &&
					testingParam(p, f, "T") && goTestSyntax(f, "T") && e.checkLocalConstStringRows(f.Body, false) {
					c.constStringArrayRowsOrder = true
					return
				}
			}
		}
	}
}

// These are ordinary Go value rows. Keep the first scope to private local
// constant tables used directly by range in a single unit body. Do not admit
// slice escapes or mutation through an indexed array temporary.
func (e Emitter) checkLocalConstStringRows(body *ast.BlockStmt, validate bool) bool {
	p := e.p.Info
	locals := map[*types.Var]bool{}
	allow := map[ast.Expr]bool{}
	ast.Inspect(body, func(n ast.Node) bool {
		if _, closure := n.(*ast.FuncLit); closure {
			return false
		}
		s, ok := n.(*ast.AssignStmt)
		if !ok || s.Tok != token.DEFINE || len(s.Lhs) != 1 || len(s.Rhs) != 1 {
			return true
		}
		id, ok := s.Lhs[0].(*ast.Ident)
		if !ok || id.Name == "_" {
			return true
		}
		v, ok := p.Defs[id].(*types.Var)
		if !ok {
			return true
		}
		shape := constStringArrayRows(v.Type())
		lit, ok := s.Rhs[0].(*ast.CompositeLit)
		if shape == nil || !ok || !types.Identical(v.Type(), p.TypeOf(lit)) {
			return true
		}
		for _, node := range lit.Elts {
			row, ok := node.(*ast.CompositeLit)
			if !ok || !types.Identical(p.TypeOf(row), shape) || int64(len(row.Elts)) != shape.Len() {
				return true
			}
			for _, el := range row.Elts {
				value := p.Types[el].Value
				if value == nil || value.Kind() != constant.String {
					return true
				}
			}
		}
		locals[v] = true
		allow[id], allow[lit] = true, true
		return true
	})
	if len(locals) == 0 || !validate {
		return len(locals) != 0
	}
	ast.Inspect(body, func(n ast.Node) bool {
		if _, closure := n.(*ast.FuncLit); closure {
			return false
		}
		if r, ok := n.(*ast.RangeStmt); ok {
			if id, ok := r.X.(*ast.Ident); ok {
				if v, ok := p.Uses[id].(*types.Var); ok && locals[v] {
					allow[id] = true
				}
			}
		}
		return true
	})
	ast.Inspect(body, func(n ast.Node) bool {
		x, ok := n.(ast.Expr)
		if !ok || allow[x] || p.Types[x].IsType() {
			return true
		}
		t := p.TypeOf(x)
		if id, ok := x.(*ast.Ident); ok && t == nil {
			if v, ok := p.ObjectOf(id).(*types.Var); ok {
				t = v.Type()
			}
		}
		if containsConstStringArrayRows(t) {
			e.reject(x, "string array rows require a private constant test table used directly by range")
		}
		return true
	})
	return true
}
