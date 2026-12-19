package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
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
				if v, ok := info.ObjectOf(id).(*types.Var); ok && v.Pkg() == e.p.Type && v.Parent() != e.p.Type.Scope() {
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
	if e.endianTemps != nil && e.endianTemps.array[v] {
		return "std::cell::Cell::new(" + value + ")"
	}
	a := v.Type().(*types.Array)
	e.c.usesSlice = true
	return fmt.Sprintf("{ let _g_array_owned: %s = %s; crate::go_slice::Slice::<%s>::literal(_g_array_owned.to_vec()) }", e.valueType(a, n), value, e.basic(a.Elem(), n))
}
func (e Emitter) arrayView(base string, n *ast.SliceExpr) string {
	return e.viewWithBounds(base, n, false)
}
func (e Emitter) readOnlyStaticArrayView(x ast.Expr) (*ast.SliceExpr, *types.Var) {
	if n, ok := ast.Unparen(x).(*ast.SliceExpr); ok {
		if v := e.globalVar(n.X); v != nil && e.arrayType(v.Type(), n) != nil {
			return n, v
		}
	}
	return nil, nil
}
func (e Emitter) evalReadOnlySlice(x ast.Expr, want types.Type) string {
	if v := e.privateBytesRead(x); v != nil {
		return e.globalRead(v)
	}
	if n, v := e.readOnlyStaticArrayView(x); v != nil {
		e.c.usesSlice = true
		return e.arrayView("crate::go_slice::Slice::literal(("+e.globalRead(v)+").to_vec())", n)
	}
	return e.eval(x, want)
}

// Evaluate the host and all supplied bounds before any range conversion.
func (e Emitter) viewWithBounds(base string, n *ast.SliceExpr, isString bool) string {
	// Unlike an addressable array field, this path evaluates the full
	// host value before staging bounds. Refuse competing traps/calls in
	// those operands rather than choosing a different Go panic/side effect.
	e.checkSiblingTrapOrder([]ast.Expr{n.X, n.Low, n.High, n.Max},
		"slice view mixes calls with potentially trapping operands; evaluation order is not lowered")
	parts := []ast.Expr{n.Low, n.High, n.Max}
	if isString {
		parts = parts[:2]
	}
	var args []string
	body := "{let _g_view_host = &(" + base + "); "
	for i, x := range parts {
		if x == nil {
			args = append(args, "None")
			continue
		}
		binding := fmt.Sprintf("_g_view_bound%d", i)
		body += "let " + binding + " = " + e.eval(x, nil) + "; "
		args = append(args, "Some(usize::try_from("+binding+").expect(\"slice bound out of range\"))")
	}
	return body + "_g_view_host.view(" + strings.Join(args, ", ") + ")}"
}
