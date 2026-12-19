package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// Only helpers that actually receive a qualified literal need a generic
// Rust callable. All existing ordinary fn-pointer paths remain unchanged.
func (c *Compiler) collectInlineTestBoolCallbacks() {
	c.inlineTestBoolCalls = map[*ast.CallExpr]ast.Expr{}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		for _, f := range p.Files {
			if !strings.HasSuffix(c.fs.File(f.Pos()).Name(), "_test.go") {
				continue
			}
			for _, d := range f.Decls {
				u, ok := d.(*ast.FuncDecl)
				if !ok || u.Body == nil || !goTestSyntax(u, "T") || !testingParam(p, u, "T") {
					continue
				}
				fn, _ := p.Info.Defs[u.Name].(*types.Func)
				if !c.testRoots[fn] {
					continue
				}
				mutable := inlineTestBoolMutableBindings(p, u)
				ast.Inspect(u.Body, func(n ast.Node) bool {
					// A nested harness has a different live context.
					if _, nested := n.(*ast.FuncLit); nested {
						return false
					}
					call, ok := n.(*ast.CallExpr)
					if !ok {
						return true
					}
					id, ok := ast.Unparen(call.Fun).(*ast.Ident)
					if !ok {
						return true
					}
					target, _ := p.Info.Uses[id].(*types.Func)
					h := c.testHelpers[target]
					if h == nil || call.Ellipsis.IsValid() || len(call.Args) != 2 || len(h.callbacks) != 1 {
						return true
					}
					for param, at := range h.callbacks {
						if at >= len(call.Args) {
							return true
						}
						f, literal := ast.Unparen(call.Args[at]).(*ast.FuncLit)
						if !literal {
							continue
						}
						if !onceInlineTestBoolHelper(p, h, param) {
							c.bad(f.Pos(), "unsupported", "inline test callback requires one synchronous nonescaping func() bool use")
						}
						if len(f.Body.List) != 1 {
							c.bad(f.Pos(), "unsupported", "inline test callback must be a single bool return")
						}
						ret, ok := f.Body.List[0].(*ast.ReturnStmt)
						if !ok || len(ret.Results) != 1 ||
							!types.Identical(types.Default(p.Info.TypeOf(ret.Results[0])), types.Typ[types.Bool]) {
							c.bad(f.Pos(), "unsupported", "inline test callback must return builtin bool")
						}
						if !c.inlineTestBoolExpr(p, ret.Results[0], f, mutable) {
							c.bad(f.Pos(), "unsupported", "inline test callback needs scalar captures or direct compiled zero-argument pointer methods without rebound captures")
						}
						h.inlineBool = param
						c.inlineTestBoolCalls[call] = ret.Results[0]
					}
					return true
				})
			}
		}
	}
}

func onceInlineTestBoolHelper(p *Package, h *testHelper, v *types.Var) bool {
	s := h.fn.Type().(*types.Signature)
	cb, ok := v.Type().(*types.Signature)
	if !ok || s.Variadic() || s.TypeParams().Len() != 0 || s.Params().Len() != 2 ||
		s.Results().Len() != 0 || !standardTestT(h.handle.Type()) || cb.Variadic() ||
		cb.TypeParams().Len() != 0 || cb.Params().Len() != 0 || cb.Results().Len() != 1 ||
		cb.Results().At(0).Name() != "" || !types.Identical(cb.Results().At(0).Type(), types.Typ[types.Bool]) {
		return false
	}
	count := 0
	safe := true
	formal := v
	ast.Inspect(h.decl.Body, func(n ast.Node) bool {
		switch v := n.(type) {
		case *ast.ForStmt, *ast.RangeStmt, *ast.GoStmt, *ast.DeferStmt, *ast.FuncLit,
			*ast.BranchStmt, *ast.LabeledStmt:
			safe = false
		case *ast.Ident:
			if p.Info.Uses[v] == formal {
				count++
			}
		}
		return safe
	})
	// collectTestHelpers already requires every reference to be a direct call.
	return safe && count == 1
}

func inlineTestBoolMutableBindings(p *Package, u *ast.FuncDecl) map[*types.Var]bool {
	bad := map[*types.Var]bool{}
	mark := func(x ast.Expr) {
		if id, ok := ast.Unparen(x).(*ast.Ident); ok {
			if v, ok := p.Info.Uses[id].(*types.Var); ok {
				bad[v] = true
			}
		}
	}
	ast.Inspect(u.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			for _, x := range n.Lhs {
				mark(x)
			}
		case *ast.IncDecStmt:
			mark(n.X)
		case *ast.RangeStmt:
			if n.Tok == token.ASSIGN {
				mark(n.Key)
				mark(n.Value)
			}
		case *ast.UnaryExpr:
			if n.Op == token.AND {
				mark(n.X)
			}
		}
		return true
	})
	return bad
}

func (c *Compiler) inlineTestBoolExpr(p *Package, x ast.Expr, f *ast.FuncLit, mutable map[*types.Var]bool) bool {
	capture := func(x ast.Expr) *types.Var {
		id, ok := ast.Unparen(x).(*ast.Ident)
		if !ok {
			return nil
		}
		v, _ := p.Info.Uses[id].(*types.Var)
		if v == nil || v.Pkg() != p.Type || v.Parent() == p.Type.Scope() || v.Pos() >= f.Pos() || mutable[v] {
			return nil
		}
		return v
	}
	var allow func(ast.Expr) bool
	allow = func(x ast.Expr) bool {
		if tv := p.Info.Types[x]; tv.Value != nil {
			return genericScalar(types.Default(tv.Type))
		}
		switch x := ast.Unparen(x).(type) {
		case *ast.Ident:
			v := capture(x)
			return v != nil && genericScalar(types.Unalias(v.Type()))
		case *ast.UnaryExpr:
			return x.Op == token.NOT && allow(x.X)
		case *ast.BinaryExpr:
			switch x.Op {
			case token.LAND, token.LOR, token.EQL, token.NEQ, token.LEQ, token.GEQ, token.LSS, token.GTR:
				return allow(x.X) && allow(x.Y)
			}
		case *ast.CallExpr:
			sel, ok := ast.Unparen(x.Fun).(*ast.SelectorExpr)
			if !ok || x.Ellipsis.IsValid() || len(x.Args) != 0 || capture(sel.X) == nil {
				return false
			}
			m := p.Info.Selections[sel]
			if m == nil || m.Kind() != types.MethodVal || len(m.Index()) != 1 {
				return false
			}
			fn := m.Obj().(*types.Func)
			sig := fn.Type().(*types.Signature)
			em := Emitter{p: p, c: c}
			return sig.Params().Len() == 0 && sig.Results().Len() == 1 &&
				genericScalar(types.Unalias(sig.Results().At(0).Type())) &&
				em.ptrElem(sig.Recv().Type()) != nil &&
				types.Identical(m.Recv(), sig.Recv().Type())
		}
		return false
	}
	return allow(x)
}

func (e Emitter) emitInlineTestBool(x ast.Expr) string {
	e.checkSiblingTrapOrder([]ast.Expr{x}, "inline test callback mixes calls with potentially trapping operands")
	child := e
	child.naked, child.loopExit, child.loopNext = "", "", ""
	child.loopLabels = nil
	child.staticDefers = false
	child.typedRecover = nil
	return "|| -> bool { " + child.eval(x, types.Typ[types.Bool]) + " }"
}
