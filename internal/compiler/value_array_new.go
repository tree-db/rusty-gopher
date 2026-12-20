package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// valueArrayNew recognizes an exact builtin value constructor. Existing
// type-argument new and named/zero-size array paths stay outside this lane.
func valueArrayNew(info *types.Info, x ast.Expr) *types.Array {
	n, _ := ast.Unparen(x).(*ast.CallExpr)
	if n == nil || len(n.Args) != 1 || n.Ellipsis.IsValid() {
		return nil
	}
	id, _ := ast.Unparen(n.Fun).(*ast.Ident)
	if id == nil || info.Uses[id] != types.Universe.Lookup("new") {
		return nil
	}
	tv := info.Types[ast.Unparen(n.Args[0])]
	if !tv.IsValue() {
		return nil
	}
	a, ok := tv.Type.(*types.Array)
	p, pointer := info.TypeOf(n).(*types.Pointer)
	if !ok || !pointer || a.Len() < 1 || a.Len() > 8192 ||
		!types.Identical(a.Elem(), types.Typ[types.Int]) || !types.Identical(a, p.Elem()) {
		return nil
	}
	return a
}

// Only existing non-nil array handles proven to originate in a fresh
// constructor may be copied as whole array values. A copied handle shares
// storage; copying through it is a new Go array value. Refuse unknown,
// assigned, or address-exposed bindings, even when a read happens to precede
// a later rebind. The typed object's identity disambiguates shadowing.
func (e *Emitter) collectValueArrayNewHandles(body *ast.BlockStmt) {
	if body == nil || !e.production() || e.genericName != "" {
		return
	}
	info := e.p.Info
	type binding struct {
		v    *types.Var
		init ast.Expr
	}
	var candidates []binding
	bad := make(map[*types.Var]bool)
	varOf := func(x ast.Expr) *types.Var {
		id, _ := ast.Unparen(x).(*ast.Ident)
		if id == nil {
			return nil
		}
		v, _ := info.ObjectOf(id).(*types.Var)
		return v
	}
	markBad := func(x ast.Expr) {
		if v := varOf(x); v != nil {
			bad[v] = true
		}
	}
	ast.Inspect(body, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.AssignStmt:
			for _, x := range n.Lhs {
				id, _ := ast.Unparen(x).(*ast.Ident)
				if n.Tok == token.DEFINE && id != nil && info.Defs[id] != nil {
					if len(n.Lhs) == 1 && len(n.Rhs) == 1 {
						if v, ok := info.Defs[id].(*types.Var); ok && fixedArrayPointer(v.Type()) != nil {
							candidates = append(candidates, binding{v, n.Rhs[0]})
						}
					}
					continue
				}
				markBad(x)
			}
		case *ast.RangeStmt:
			if n.Tok == token.ASSIGN {
				markBad(n.Key)
				markBad(n.Value)
			}
		case *ast.UnaryExpr:
			if n.Op == token.AND {
				markBad(n.X)
			}
		}
		return true
	})
	if len(candidates) == 0 {
		return
	}
	proved := make(map[*types.Var]bool)
	for _, row := range candidates {
		if !bad[row.v] && (valueArrayNew(info, row.init) != nil || proved[varOf(row.init)]) {
			proved[row.v] = true
		}
	}
	e.valueArrayNewHandles = proved
}

func (e Emitter) snapshotValueArrayNew(x ast.Expr) string {
	star, _ := ast.Unparen(x).(*ast.StarExpr)
	if star == nil || fixedArrayPointer(e.p.Info.TypeOf(star.X)) == nil ||
		!e.production() || e.genericName != "" {
		return ""
	}
	id, _ := ast.Unparen(star.X).(*ast.Ident)
	var proved bool
	if id != nil {
		v, _ := e.p.Info.Uses[id].(*types.Var)
		proved = e.valueArrayNewHandles[v]
	}
	if !proved && valueArrayNew(e.p.Info, star.X) == nil {
		e.reject(star, "whole array value read requires a proved non-nil new(value) handle")
	}
	return "(" + e.eval(star.X, nil) + ").snapshot_value()"
}
