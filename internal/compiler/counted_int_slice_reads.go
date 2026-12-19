package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// Only the exact same stable []int owner from a dominating fresh allocation:
//
//	x := make([]int, n+1)
//	for j := 1; j <= n; j++ { ... x[j] ... x[j-1] ... }
//
// If the allocation succeeds and the loop enters, 1 <= j <= n and
// n+1 fits a Go int. Thus neither certified index can trap, even after
// writes to the slice contents. Do not treat the backing as immutable.
func (c *Compiler) collectCountedIntSliceReads() {
	type candidateBody struct {
		e    Emitter
		body *ast.BlockStmt
	}
	var candidates []candidateBody
	for _, key := range c.keys() {
		p := c.pkgs[key]
		for _, f := range p.Files {
			for _, raw := range f.Decls {
				d, ok := raw.(*ast.FuncDecl)
				if !ok || d.Body == nil {
					continue
				}
				before := len(c.countedIntSliceReads)
				slots := c.collectCountedIntSliceBody(p, d.Body)
				if len(c.countedIntSliceReads) != before {
					candidates = append(candidates, candidateBody{Emitter{c: c, p: p, slots: slots}, d.Body})
				}
			}
		}
	}
	// A plain less(x[j], limit) is already legal: its own read is an
	// input, not a sibling of the invocation. Turn on the whole-graph
	// order guard only for a real sibling conflict removed by the proof.
	for _, candidate := range candidates {
		if candidate.e.countedIntProofNeeded(candidate.body) {
			return
		}
	}
	c.countedIntSliceReads = nil
}

// Both features of this admission are independently visible in checkMapOrder:
// a continued live slice lookup and a scalar invocation that used to be
// treated as effectful because of its indexed arguments. This preflight
// intentionally needs a certified counted lookup in the other operand, not
// an assumption about any unrelated receiver, alias, or test handle.
func (e Emitter) countedIntProofNeeded(root *ast.BlockStmt) bool {
	calls := e.planCountedIntScalarCalls(root)
	if len(calls) == 0 {
		return false
	}
	type facts struct{ read, call bool }
	memo := map[ast.Expr]facts{}
	get := func(root ast.Expr) facts {
		if f, ok := memo[root]; ok {
			return f
		}
		var f facts
		ast.Inspect(root, func(n ast.Node) bool {
			if x, ok := n.(ast.Expr); ok && e.unevaluatedOrderExpr(x) {
				return false
			}
			switch x := n.(type) {
			case *ast.FuncLit:
				return false
			case *ast.IndexExpr:
				f.read = f.read || e.c.countedIntSliceReads[x]
			case *ast.CallExpr:
				f.call = f.call || calls[x]
			}
			return true
		})
		memo[root] = f
		return f
	}
	needed := false
	// A certified counted lookup can never be a fixed record-array
	// field's plain owner; identity preserves these typed indexed uses.
	e.walkMapOrderGroups(root, func(x ast.Expr) ast.Expr { return x }, func(_ ast.Node, group []ast.Expr) {
		if needed || len(group) < 2 {
			return
		}
		var earlier facts
		for _, x := range group {
			if x == nil {
				continue
			}
			f := get(x)
			if earlier.read && f.call || earlier.call && f.read {
				needed = true
				return
			}
			earlier = facts{earlier.read || f.read, earlier.call || f.call}
		}
	})
	return needed
}

func (c *Compiler) collectCountedIntSliceBody(p *Package, body *ast.BlockStmt) map[*types.Var]bool {
	info := p.Info
	obj := func(x ast.Expr) *types.Var {
		id, _ := ast.Unparen(x).(*ast.Ident)
		v, _ := info.ObjectOf(id).(*types.Var)
		return v
	}
	isLocalInt := func(v *types.Var) bool {
		return v != nil && v.Pkg() == p.Type && v.Parent() != p.Type.Scope() && types.Identical(v.Type(), types.Typ[types.Int])
	}
	isOne := func(x ast.Expr) bool {
		v := info.Types[x].Value
		if v == nil || v.Kind() != constant.Int {
			return false
		}
		i, ok := constant.Int64Val(v)
		return ok && i == 1
	}
	writes := make(map[*types.Var][]ast.Node)
	addressed := make(map[*types.Var]bool)
	// Preflight only needs slots for direct address-taken int arguments;
	// builtin int has no implicit pointer-receiver methods. Emission
	// computes its own full checked slot map before using these facts.
	var slots map[*types.Var]bool
	unsupported := false
	write := func(x ast.Expr, at ast.Node) {
		if id, ok := ast.Unparen(x).(*ast.Ident); ok {
			if v, ok := info.Uses[id].(*types.Var); ok {
				writes[v] = append(writes[v], at)
			}
		}
	}
	ast.Inspect(body, func(n ast.Node) bool {
		if unsupported {
			return false
		}
		switch x := n.(type) {
		case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
			unsupported = true
			return false
		case *ast.BranchStmt:
			unsupported = x.Tok == token.GOTO
		case *ast.AssignStmt:
			for _, y := range x.Lhs {
				write(y, n)
			}
		case *ast.IncDecStmt:
			write(x.X, n)
		case *ast.RangeStmt:
			if x.Tok == token.ASSIGN {
				write(x.Key, n)
				write(x.Value, n)
			}
		case *ast.UnaryExpr:
			if x.Op == token.AND {
				if v := obj(x.X); isLocalInt(v) {
					if slots == nil {
						slots = map[*types.Var]bool{}
					}
					slots[v] = true
				}
				ast.Inspect(x.X, func(y ast.Node) bool {
					if id, ok := y.(*ast.Ident); ok {
						if v, ok := info.Uses[id].(*types.Var); ok {
							addressed[v] = true
						}
					}
					return true
				})
			}
		}
		return !unsupported
	})
	if unsupported {
		return nil
	}
	active := make(map[*types.Var]*types.Var) // local slice header -> unchanged bound
	for _, stmt := range body.List {
		if len(active) != 0 {
			ast.Inspect(stmt, func(n ast.Node) bool {
				loop, ok := n.(*ast.ForStmt)
				if !ok {
					return true
				}
				init, ok := loop.Init.(*ast.AssignStmt)
				if !ok || init.Tok != token.DEFINE || len(init.Lhs) != 1 || len(init.Rhs) != 1 || !isOne(init.Rhs[0]) {
					return true
				}
				id, _ := ast.Unparen(init.Lhs[0]).(*ast.Ident)
				j, _ := info.Defs[id].(*types.Var)
				post, postOK := loop.Post.(*ast.IncDecStmt)
				cond, condOK := ast.Unparen(loop.Cond).(*ast.BinaryExpr)
				if !isLocalInt(j) || addressed[j] || len(writes[j]) != 1 || !postOK ||
					post.Tok != token.INC || obj(post.X) != j || writes[j][0] != post ||
					!condOK || cond.Op != token.LEQ || obj(cond.X) != j {
					return true
				}
				bound := obj(cond.Y)
				if !isLocalInt(bound) {
					return true
				}
				ast.Inspect(loop.Body, func(n ast.Node) bool {
					x, ok := n.(*ast.IndexExpr)
					if !ok || active[obj(x.X)] != bound || !types.Identical(info.TypeOf(x.Index), types.Typ[types.Int]) {
						return true
					}
					idx := ast.Unparen(x.Index)
					at := obj(idx) == j
					if sub, ok := idx.(*ast.BinaryExpr); ok && sub.Op == token.SUB {
						at = obj(sub.X) == j && isOne(sub.Y)
					}
					if at {
						if c.countedIntSliceReads == nil {
							c.countedIntSliceReads = map[*ast.IndexExpr]bool{}
						}
						c.countedIntSliceReads[x] = true
					}
					return true
				})
				return true
			})
		}
		// The allocation must be an unconditional earlier top-level
		// statement in this body, not a declaration in a sibling branch.
		a, ok := stmt.(*ast.AssignStmt)
		if !ok || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
			continue
		}
		id, _ := ast.Unparen(a.Lhs[0]).(*ast.Ident)
		v, _ := info.Defs[id].(*types.Var)
		if v == nil || addressed[v] || len(writes[v]) != 0 {
			continue
		}
		t, ok := v.Type().(*types.Slice)
		if !ok || !types.Identical(t.Elem(), types.Typ[types.Int]) {
			continue
		}
		makeCall, ok := ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
		if !ok || len(makeCall.Args) != 2 || makeCall.Ellipsis.IsValid() {
			continue
		}
		fn, _ := ast.Unparen(makeCall.Fun).(*ast.Ident)
		if info.ObjectOf(fn) != types.Universe.Lookup("make") {
			continue
		}
		lenExpr, ok := ast.Unparen(makeCall.Args[1]).(*ast.BinaryExpr)
		if !ok || lenExpr.Op != token.ADD || !isOne(lenExpr.Y) {
			continue
		}
		bound := obj(lenExpr.X)
		if isLocalInt(bound) && !addressed[bound] && len(writes[bound]) == 0 {
			active[v] = bound
		}
	}
	return slots
}

// A helper's own complete certified counted argument tree may also contain
// total scalar calls with no counted read of their own. Record only those
// exact descendants, not arbitrary scalar helpers elsewhere in the function.
func (e Emitter) planCountedIntScalarCalls(root *ast.BlockStmt) map[*ast.CallExpr]bool {
	if len(e.c.countedIntSliceReads) == 0 {
		return nil
	}
	var proved map[*ast.CallExpr]bool
	ast.Inspect(root, func(n ast.Node) bool {
		if x, ok := n.(ast.Expr); ok && e.unevaluatedOrderExpr(x) {
			return false
		}
		switch x := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.CallExpr:
			if proved[x] {
				return false
			}
			if e.readOnlyCallEffect(x) != provedTotalScalar {
				return true
			}
			nested, ok := e.countedIntScalarArguments(x)
			if !ok {
				return true
			}
			if proved == nil {
				proved = map[*ast.CallExpr]bool{}
			}
			proved[x] = true
			for _, child := range nested {
				proved[child] = true
			}
			return false
		}
		return true
	})
	return proved
}

// A proof of the exact read can pass through wrapping +1 and a direct
// already-certified scalar helper. Effectful calls, fields, addresses,
// shifts, division, and unrelated indexes do not inherit the proof.
func (e Emitter) countedIntScalarArguments(call *ast.CallExpr) ([]*ast.CallExpr, bool) {
	if call.Ellipsis.IsValid() {
		return nil, false
	}
	haveRead := false
	var nested []*ast.CallExpr
	info := e.p.Info
	var pure func(ast.Expr) bool
	pure = func(expr ast.Expr) bool {
		t, _ := types.Unalias(info.TypeOf(expr)).(*types.Basic)
		if t == nil || t.Kind() != types.Int && t.Kind() != types.UntypedInt {
			return false
		}
		if v := info.Types[expr].Value; v != nil && v.Kind() == constant.Int {
			return true
		}
		switch x := ast.Unparen(expr).(type) {
		case *ast.Ident:
			v, ok := info.ObjectOf(x).(*types.Var)
			return ok && v.Pkg() == e.p.Type && v.Parent() != e.p.Type.Scope() && e.slotVar(x) == nil
		case *ast.IndexExpr:
			if e.c.countedIntSliceReads[x] {
				haveRead = true
				return true
			}
		case *ast.BinaryExpr:
			if x.Op == token.ADD {
				v := info.Types[x.Y].Value
				if v != nil && v.Kind() == constant.Int && constant.Compare(v, token.EQL, constant.MakeInt64(1)) {
					return pure(x.X)
				}
			}
		case *ast.CallExpr:
			if x.Ellipsis.IsValid() || e.readOnlyCallEffect(x) != provedTotalScalar {
				return false
			}
			for _, arg := range x.Args {
				if !pure(arg) {
					return false
				}
			}
			nested = append(nested, x)
			return true
		}
		return false
	}
	for _, arg := range call.Args {
		if !pure(arg) {
			return nil, false
		}
	}
	return nested, haveRead
}
