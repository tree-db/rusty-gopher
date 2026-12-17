package main

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

func (e Emitter) findClosures(f *ast.FuncDecl) map[*types.Var]*ast.FuncLit {
	info := e.p.Info
	found := map[*types.Var]*ast.FuncLit{}
	direct := map[*ast.Ident]bool{}
	var order []*ast.FuncLit
	ast.Inspect(f.Body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.CallExpr:
			if id, ok := ast.Unparen(x.Fun).(*ast.Ident); ok {
				direct[id] = true
			}
		case *ast.AssignStmt:
			if x.Tok == token.DEFINE && len(x.Lhs) == 1 && len(x.Rhs) == 1 {
				if id, ok := x.Lhs[0].(*ast.Ident); ok {
					if fn, ok := ast.Unparen(x.Rhs[0]).(*ast.FuncLit); ok {
						if v, ok := info.Defs[id].(*types.Var); ok {
							found[v] = fn
							order = append(order, fn)
						}
					}
				}
			}
		}
		return true
	})
	if len(found) == 0 {
		return found
	}
	ast.Inspect(f.Body, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			if v, ok := info.Uses[id].(*types.Var); ok && found[v] != nil && !direct[id] {
				e.reject(id, "local inline closure can only be called directly")
			}
		}
		return true
	})
	captured := map[*types.Var]bool{}
	for _, fn := range order {
		sig := info.TypeOf(fn).(*types.Signature)
		if sig.Variadic() || sig.Results().Len() != 0 {
			e.reject(fn, "local inline closure requires fixed parameters and no result")
		}
		for i := 0; i < sig.Params().Len(); i++ {
			p := sig.Params().At(i)
			if p.Name() == "" || p.Name() == "_" || e.slots[p] {
				e.reject(fn, "local inline closure requires named non-addressed parameters")
			}
		}
		e.checkSearchCaptures(fn)
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			if _, ok := n.(*ast.FuncLit); ok {
				e.reject(n, "nested local inline closures not lowered")
			}
			if id, ok := n.(*ast.Ident); ok {
				if v, ok := info.Uses[id].(*types.Var); ok && v.Parent() != e.p.Type.Scope() && (v.Pos() < fn.Pos() || v.Pos() >= fn.End()) {
					if found[v] != nil || e.slots[v] || e.arraySlots[v] {
						e.reject(id, "capture of an inline closure or address-taken binding is not lowered")
					}
					captured[v] = true
				}
			}
			return true
		})
	}
	var write func(ast.Expr)
	write = func(x ast.Expr) {
		if x == nil {
			return
		}
		switch a := ast.Unparen(x).(type) {
		case *ast.Ident:
			if v, ok := info.Uses[a].(*types.Var); ok && captured[v] {
				e.reject(x, "local inline closure captures a reassigned binding")
			}
		case *ast.SelectorExpr:
			write(a.X)
		case *ast.IndexExpr:
			write(a.X)
		}
	}
	ast.Inspect(f.Body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.AssignStmt:
			for _, l := range x.Lhs {
				write(l)
			}
		case *ast.IncDecStmt:
			write(x.X)
		case *ast.RangeStmt:
			if x.Tok == token.ASSIGN {
				write(x.Key)
				write(x.Value)
			}
		}
		return true
	})
	return found
}
func (e Emitter) closureDecl(v *types.Var, fn *ast.FuncLit) string {
	sig := e.p.Info.TypeOf(fn).(*types.Signature)
	var params []string
	for i := 0; i < sig.Params().Len(); i++ {
		p := sig.Params().At(i)
		params = append(params, "mut "+name(p.Name())+": "+e.valueType(p.Type(), fn))
	}
	child := e
	child.naked, child.loopExit, child.loopNext = "", "", ""
	return "let mut " + name(v.Name()) + " = |" + strings.Join(params, ", ") + "| {\n" + child.seq(fn.Body.List, nil) + "};\n"
}
func (e Emitter) markTestFailure() string {
	if len(e.closures) > 0 {
		return "_g_failed.set(true);"
	}
	return "_g_failed = true;"
}
