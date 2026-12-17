package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

func (e Emitter) arraySlotVar(x ast.Expr) *types.Var {
	id, ok := ast.Unparen(x).(*ast.Ident)
	if !ok {
		return nil
	}
	v, ok := e.p.Info.ObjectOf(id).(*types.Var)
	if !ok || !e.arraySlots[v] {
		return nil
	}
	return v
}
func (e Emitter) findArraySlots(f *ast.FuncDecl, sig *types.Signature) map[*types.Var]bool {
	info := e.p.Info
	out := map[*types.Var]bool{}
	deny := map[*types.Var]bool{}
	markSig := func(s *types.Signature) {
		if s.Recv() != nil {
			deny[s.Recv()] = true
		}
		for _, tu := range []*types.Tuple{s.Params(), s.Results()} {
			for i := 0; i < tu.Len(); i++ {
				deny[tu.At(i)] = true
			}
		}
	}
	markSig(sig)
	ban := func(x ast.Expr) {
		if id, ok := x.(*ast.Ident); ok {
			if v, ok := info.Defs[id].(*types.Var); ok {
				deny[v] = true
			}
		}
	}
	ast.Inspect(f.Body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.SliceExpr:
			if id, ok := ast.Unparen(x.X).(*ast.Ident); ok {
				if v, ok := info.ObjectOf(id).(*types.Var); ok && v.Parent() != e.p.Type.Scope() {
					if _, ok := v.Type().(*types.Array); ok {
						out[v] = true
					}
				}
			}
		case *ast.FuncLit:
			markSig(info.TypeOf(x).(*types.Signature))
		case *ast.ForStmt:
			if a, ok := x.Init.(*ast.AssignStmt); ok && a.Tok == token.DEFINE {
				for _, v := range a.Lhs {
					ban(v)
				}
			}
		case *ast.RangeStmt:
			if x.Tok == token.DEFINE {
				ban(x.Key)
				ban(x.Value)
			}
		}
		return true
	})
	for v := range out {
		if deny[v] {
			e.reject(f, "sliced array slot cannot be a parameter, receiver, named result or loop binding")
		}
	}
	return out
}
func (e Emitter) arraySlotInit(v *types.Var, n ast.Node, value string) string {
	a := v.Type().(*types.Array)
	e.c.usesSlice = true
	return fmt.Sprintf("{ let _g_array_owned: %s = %s; crate::go_slice::Slice::<%s>::literal(_g_array_owned.to_vec()) }", e.valueType(a, n), value, e.basic(a.Elem(), n))
}
func (e Emitter) arrayView(base string, n *ast.SliceExpr) string {
	return "(" + base + ").view(" + e.bound(n.Low) + ", " + e.bound(n.High) + ", " + e.bound(n.Max) + ")"
}
func (e Emitter) evalReadOnlySlice(x ast.Expr, want types.Type) string {
	if n, ok := ast.Unparen(x).(*ast.SliceExpr); ok {
		if v := e.globalVar(n.X); v != nil && e.arrayType(v.Type(), n) != nil {
			e.c.usesSlice = true
			return e.arrayView("crate::go_slice::Slice::literal(("+e.globalRead(v)+").to_vec())", n)
		}
	}
	return e.eval(x, want)
}
