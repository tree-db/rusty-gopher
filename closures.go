package main

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// A type-switch binding is implicit for each case, rather than a Defs
// entry on the switch identifier. A direct call moved into generated
// code must not resolve its captured storage by that new Rust spelling.
func (e Emitter) implicitCaptureShadow(c *ast.CaseClause, captured, callee *types.Var) *ast.CallExpr {
	v, _ := e.p.Info.Implicits[c].(*types.Var)
	if v == nil || captured == nil || v == captured || v.Name() != captured.Name() {
		return nil
	}
	var shadowed *ast.CallExpr
	for _, s := range c.Body {
		ast.Inspect(s, func(n ast.Node) bool {
			if shadowed != nil {
				return false
			}
			if call, ok := n.(*ast.CallExpr); ok {
				if id, ok := ast.Unparen(call.Fun).(*ast.Ident); ok && e.p.Info.ObjectOf(id) == callee {
					shadowed = call
					return false
				}
			}
			return true
		})
		if shadowed != nil {
			return shadowed
		}
	}
	return nil
}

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
							if _, reporter := e.formatReporters[v]; reporter {
								return false
							}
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
		if sig.Variadic() || sig.Results().Len() > 1 || (sig.Results().Len() == 1 && sig.Results().At(0).Name() != "") {
			e.reject(fn, "local inline closure requires fixed parameters and at most one unnamed result")
		}
		for i := 0; i < sig.Params().Len(); i++ {
			p := sig.Params().At(i)
			if standardTestT(p.Type()) && len(e.testHandles) == 0 {
				e.reject(fn, "local test helper requires a current testing.T handle")
			}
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
					if found[v] != nil {
						if !direct[id] || v.Pos() >= fn.Pos() {
							e.reject(id, "closure may call only earlier directly bound closures")
						}
						return true
					}
					if e.slots[v] || e.arraySlots[v] {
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
func standardTestT(t types.Type) bool {
	if t == nil {
		return false
	}
	p, ok := types.Unalias(t).(*types.Pointer)
	if !ok {
		return false
	}
	n, ok := types.Unalias(p.Elem()).(*types.Named)
	return ok && n.Obj().Pkg() != nil && n.Obj().Pkg().Path() == "testing" && n.Obj().Name() == "T"
}
func (e Emitter) testHandle(x ast.Expr) bool {
	if len(e.testHandles) == 0 {
		return false
	}
	id, ok := ast.Unparen(x).(*ast.Ident)
	if !ok {
		return false
	}
	v, _ := e.p.Info.ObjectOf(id).(*types.Var)
	return e.testHandles[v]
}
func (e Emitter) closureDecl(v *types.Var, fn *ast.FuncLit) string {
	sig := e.p.Info.TypeOf(fn).(*types.Signature)
	child := e
	child.naked, child.loopExit, child.loopNext = "", "", ""
	if len(e.testHandles) > 0 {
		child.testHandles = map[*types.Var]bool{}
		for t := range e.testHandles {
			child.testHandles[t] = true
		}
	}
	var params []string
	for i := 0; i < sig.Params().Len(); i++ {
		p := sig.Params().At(i)
		if standardTestT(p.Type()) {
			child.testHandles[p] = true
			continue
		}
		params = append(params, "mut "+name(p.Name())+": "+e.valueType(p.Type(), fn))
	}
	var rt types.Type
	out := ""
	if sig.Results().Len() == 1 {
		rt = sig.Results().At(0).Type()
		out = " -> " + e.valueType(rt, fn)
	}
	return "let mut " + name(v.Name()) + " = |" + strings.Join(params, ", ") + "|" + out + " {\n" + child.seq(fn.Body.List, rt) + terminalSwitchTail(fn.Body, rt != nil) + "};\n"
}
func (e Emitter) markTestFailure() string {
	if e.testContext != "" {
		return e.testContext + ".set(true);"
	}
	if e.useTestCell || len(e.closures) > 0 {
		return "_g_failed.set(true);"
	}
	return "_g_failed = true;"
}

// Go's type checker has already proved that a result-bearing body cannot
// fall out. Rust's synthetic switch breaks can nevertheless give its final
// labeled block unit type. Supply a diverging tail only in this proven case.
func terminalSwitchTail(body *ast.BlockStmt, hasResult bool) string {
	if hasResult && body != nil && finalContainsSwitch(body) {
		return "unreachable!(\"Go exhaustive result switch fell through\");\n"
	}
	return ""
}

func finalContainsSwitch(s ast.Stmt) bool {
	switch n := s.(type) {
	case *ast.SwitchStmt, *ast.TypeSwitchStmt:
		return true
	case *ast.BlockStmt:
		for i := len(n.List) - 1; i >= 0; i-- {
			if _, empty := n.List[i].(*ast.EmptyStmt); !empty {
				return finalContainsSwitch(n.List[i])
			}
		}
	case *ast.IfStmt:
		return finalContainsSwitch(n.Body) || finalContainsSwitch(n.Else)
	}
	return false
}
