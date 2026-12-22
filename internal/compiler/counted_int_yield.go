package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

type countedIntYieldPlan struct {
	decls   map[*ast.FuncDecl]bool
	ranges  map[*ast.RangeStmt]ast.Expr
	callees map[*types.Func]bool
}

// A returned counted iterator may capture only its own immutable int
// parameter, and must feed its canonical induction variable to yield.
// A direct range of the factory can snapshot the input and walk 0..bound
// without representing, escaping, or repeatedly evaluating the closure.
func matchCountedIntYield(p *Package, d *ast.FuncDecl, fn *types.Func) bool {
	if d.Recv != nil || d.Type.TypeParams != nil || d.Body == nil || len(d.Body.List) != 1 || fn == nil {
		return false
	}
	sig := fn.Type().(*types.Signature)
	if sig.Variadic() || sig.Params().Len() != 1 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Params().At(0).Type(), types.Typ[types.Int]) {
		return false
	}
	ret, ok := d.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return false
	}
	lit, ok := ast.Unparen(ret.Results[0]).(*ast.FuncLit)
	if !ok || len(lit.Body.List) != 1 || !types.Identical(p.Info.TypeOf(lit), sig.Results().At(0).Type()) {
		return false
	}
	seq, ok := p.Info.TypeOf(lit).(*types.Signature)
	if !ok || seq.Params().Len() != 1 || seq.Results().Len() != 0 || seq.Variadic() {
		return false
	}
	yield := seq.Params().At(0)
	cb, ok := types.Unalias(yield.Type()).(*types.Signature)
	if !ok || cb.Variadic() || cb.Params().Len() != 1 || cb.Results().Len() != 1 ||
		!types.Identical(cb.Params().At(0).Type(), types.Typ[types.Int]) ||
		!types.Identical(cb.Results().At(0).Type(), types.Typ[types.Bool]) {
		return false
	}
	loop, ok := lit.Body.List[0].(*ast.ForStmt)
	if !ok || len(loop.Body.List) != 1 {
		return false
	}
	init, ok := loop.Init.(*ast.AssignStmt)
	if !ok || init.Tok != token.DEFINE || len(init.Lhs) != 1 || len(init.Rhs) != 1 {
		return false
	}
	i, ok := listIdent(p.Info, init.Lhs[0]).(*types.Var)
	start, zero := intYieldConstant(p, init.Rhs[0])
	if !ok || !zero || start != 0 || !types.Identical(i.Type(), types.Typ[types.Int]) {
		return false
	}
	cond, ok := ast.Unparen(loop.Cond).(*ast.BinaryExpr)
	post, increments := loop.Post.(*ast.IncDecStmt)
	if !ok || cond.Op != token.LSS || listIdent(p.Info, cond.X) != i ||
		listIdent(p.Info, cond.Y) != sig.Params().At(0) ||
		!increments || post.Tok != token.INC || listIdent(p.Info, post.X) != i {
		return false
	}
	guard, ok := loop.Body.List[0].(*ast.IfStmt)
	if !ok || guard.Init != nil || guard.Else != nil || len(guard.Body.List) != 1 {
		return false
	}
	stop, ok := ast.Unparen(guard.Cond).(*ast.UnaryExpr)
	ret, returns := guard.Body.List[0].(*ast.ReturnStmt)
	if !ok || stop.Op != token.NOT || !returns || len(ret.Results) != 0 {
		return false
	}
	call, ok := ast.Unparen(stop.X).(*ast.CallExpr)
	if !ok || call.Ellipsis.IsValid() || len(call.Args) != 1 ||
		listIdent(p.Info, call.Fun) != yield || listIdent(p.Info, call.Args[0]) != i {
		return false
	}
	return true
}

func countedIntYieldBound(p *Package, x ast.Expr) bool {
	if _, ok := intYieldConstant(p, x); ok {
		return true
	}
	id, ok := ast.Unparen(x).(*ast.Ident)
	if !ok {
		return false
	}
	v, ok := p.Info.Uses[id].(*types.Var)
	return ok && !v.IsField() && v.Pkg() == p.Type && v.Parent() != p.Type.Scope() &&
		types.Identical(v.Type(), types.Typ[types.Int])
}

func checkedCountedIntYieldSite(p *Package, n *ast.RangeStmt, producers map[*types.Func]*ast.FuncDecl) (*ast.Ident, *ast.FuncDecl, ast.Expr) {
	call, ok := ast.Unparen(n.X).(*ast.CallExpr)
	if !ok || call.Ellipsis.IsValid() || len(call.Args) != 1 || !countedIntYieldBound(p, call.Args[0]) {
		return nil, nil, nil
	}
	id, ok := ast.Unparen(call.Fun).(*ast.Ident)
	if !ok {
		return nil, nil, nil
	}
	fn, _ := p.Info.Uses[id].(*types.Func)
	decl := producers[fn]
	if decl == nil || !countedIntYieldSite(p, n) {
		return nil, nil, nil
	}
	return id, decl, call.Args[0]
}

func countedIntYieldSite(p *Package, n *ast.RangeStmt) bool {
	if n.Value != nil {
		return false
	}
	if n.Key != nil {
		key, ok := n.Key.(*ast.Ident)
		if !ok || (n.Tok != token.DEFINE && n.Tok != token.ASSIGN) {
			return false
		}
		if key.Name != "_" {
			v, ok := p.Info.ObjectOf(key).(*types.Var)
			if !ok || v.Pkg() != p.Type || v.Parent() == p.Type.Scope() ||
				!types.Identical(v.Type(), types.Typ[types.Int]) {
				return false
			}
		}
	}
	// This path uses only existing direct loop control. Do not use
	// it to cross a nested closure, register a defer, or add a goroutine.
	safe := true
	ast.Inspect(n.Body, func(x ast.Node) bool {
		switch x := x.(type) {
		case *ast.FuncLit, *ast.DeferStmt, *ast.GoStmt:
			safe = false
		case *ast.BranchStmt:
			if x.Label != nil || x.Tok != token.BREAK && x.Tok != token.CONTINUE {
				safe = false
			}
		}
		return safe
	})
	return safe
}

func (c *Compiler) collectCountedIntYields() {
	seeds := map[*types.Func]bool{}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		if p.Name != "main" || p.ForTest != "" || c.testOnly[k] {
			continue
		}
		producers := map[*types.Func]*ast.FuncDecl{}
		var consumers []*ast.FuncDecl
		for _, file := range p.Files {
			physical := c.fs.File(file.Pos())
			if physical == nil || strings.HasSuffix(physical.Name(), "_test.go") {
				continue
			}
			for _, raw := range file.Decls {
				d, ok := raw.(*ast.FuncDecl)
				if !ok || d.Recv != nil || d.Type.TypeParams != nil || d.Body == nil || d.Name.Name == "init" {
					continue
				}
				fn, _ := p.Info.Defs[d.Name].(*types.Func)
				if matchCountedIntYield(p, d, fn) {
					producers[fn] = d
				}
				consumers = append(consumers, d)
			}
		}
		if len(producers) == 0 {
			continue
		}

		type use struct {
			stmt  *ast.RangeStmt
			owner *types.Func
			decl  *ast.FuncDecl
			bound ast.Expr
		}
		allowed := map[*ast.Ident]bool{}
		var sites []use
		for _, d := range consumers {
			owner, _ := p.Info.Defs[d.Name].(*types.Func)
			ast.Inspect(d.Body, func(x ast.Node) bool {
				if _, nested := x.(*ast.FuncLit); nested {
					return false
				}
				n, ok := x.(*ast.RangeStmt)
				if !ok {
					return true
				}
				if id, decl, bound := checkedCountedIntYieldSite(p, n, producers); id != nil {
					allowed[id] = true
					sites = append(sites, use{stmt: n, owner: owner, decl: decl, bound: bound})
				}
				return true
			})
		}

		// A producer's declaration can be skipped only if every reference,
		// including those in unplanned contexts, is a covered range site.
		ineligible := map[*ast.FuncDecl]bool{}
		for _, file := range p.Files {
			ast.Inspect(file, func(x ast.Node) bool {
				if id, ok := x.(*ast.Ident); ok {
					fn, _ := p.Info.Uses[id].(*types.Func)
					if decl := producers[fn]; decl != nil && !allowed[id] {
						ineligible[decl] = true
					}
				}
				return true
			})
		}
		for _, use := range sites {
			if ineligible[use.decl] {
				continue
			}
			if c.countedIntYields == nil {
				c.countedIntYields = &countedIntYieldPlan{
					decls:  map[*ast.FuncDecl]bool{},
					ranges: map[*ast.RangeStmt]ast.Expr{},
				}
			}
			c.countedIntYields.decls[use.decl] = true
			c.countedIntYields.ranges[use.stmt] = use.bound
			seeds[use.owner] = true
		}
	}
	if c.countedIntYields != nil {
		c.countedIntYields.callees = c.checkedOrderCalleesWithSeeds(seeds, unknownMayReachCountedIntYield)
	}
}

func unknownMayReachCountedIntYield(e Emitter, call *ast.CallExpr, f *types.Func) bool {
	return !e.stockCallCannotReenterGo(call, f)
}

func (e Emitter) countedIntYieldRange(n *ast.RangeStmt) string {
	if e.c.countedIntYields == nil {
		return ""
	}
	bound := e.c.countedIntYields.ranges[n]
	if bound == nil {
		return ""
	}
	return "0i64..(" + e.eval(bound, types.Typ[types.Int]) + ")"
}
