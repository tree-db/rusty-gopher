package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"math"
)

// The constant-step counter fact is only used for a plain local, so it
// cannot be changed through a pointer/captured binding. The iteration
// proof also scans the body for any other direct write of that object.
type endianIntRange struct{ lo, hi int64 }

func (p *endianProof) rangeOf(x ast.Expr, b endianBounds) (endianIntRange, bool) {
	if n, ok := p.literal(x); ok {
		return endianIntRange{n, n}, true
	}
	if id := p.local(x); id != nil {
		r, ok := b.ranges[id]
		if ok {
			return r, ok
		}
	}
	if a, ok := ast.Unparen(x).(*ast.BinaryExpr); ok && (a.Op == token.ADD || a.Op == token.SUB) {
		u, ok := p.rangeOf(a.X, b)
		v, ok2 := p.rangeOf(a.Y, b)
		if !ok || !ok2 {
			return endianIntRange{}, false
		}
		if a.Op == token.SUB {
			if v.lo == math.MinInt64 || v.hi == math.MinInt64 {
				return endianIntRange{}, false
			}
			v = endianIntRange{-v.hi, -v.lo}
		}
		if w, ok := rangeAdd(u.lo, v.lo); ok {
			if z, ok := rangeAdd(u.hi, v.hi); ok {
				return endianIntRange{w, z}, true
			}
		}
	}
	return endianIntRange{}, false
}
func rangeAdd(a, b int64) (int64, bool) {
	if b < 0 && a < math.MinInt64-b || b > 0 && a > math.MaxInt64-b {
		return 0, false
	}
	return a + b, true
}
func (p *endianProof) guardRange(x ast.Expr, yes bool, b endianBounds) {
	c, ok := ast.Unparen(x).(*ast.BinaryExpr)
	if !ok {
		return
	}
	v := p.local(c.X)
	if v == nil || !types.Identical(v.Type(), types.Typ[types.Int]) {
		return
	}
	r, known := p.rangeOf(c.Y, b)
	if !known {
		return
	}
	f, prior := b.ranges[v]
	if !prior {
		f = endianIntRange{math.MinInt64, math.MaxInt64}
	}
	switch {
	case c.Op == token.LSS && yes, c.Op == token.GEQ && !yes:
		if r.hi > math.MinInt64 {
			f.hi = min(f.hi, r.hi-1)
		}
	case c.Op == token.LEQ && yes, c.Op == token.GTR && !yes:
		f.hi = min(f.hi, r.hi)
	case c.Op == token.GEQ && yes, c.Op == token.LSS && !yes:
		f.lo = max(f.lo, r.lo)
	case c.Op == token.GTR && yes, c.Op == token.LEQ && !yes:
		if r.lo < math.MaxInt64 {
			f.lo = max(f.lo, r.lo+1)
		}
	case c.Op == token.EQL && yes:
		f.lo = max(f.lo, r.lo)
		f.hi = min(f.hi, r.hi)
	}
	if f.lo <= f.hi {
		b.ranges[v] = f
	}
}
func (p *endianProof) constantCounterBody(f *ast.ForStmt, b endianBounds, emit bool) bool {
	// This fact applies to the actual first statement after testing
	// the typed named length bound, never to a later speculative write.
	init, ok := f.Init.(*ast.AssignStmt)
	if !ok || init.Tok != token.DEFINE || len(init.Lhs) != 1 || len(init.Rhs) != 1 || f.Post != nil || len(f.Body.List) == 0 {
		return false
	}
	v := p.local(init.Lhs[0])
	start, k := p.literal(init.Rhs[0])
	if v == nil || !k || start < 0 || !types.Identical(v.Type(), types.Typ[types.Int]) {
		return false
	}
	if f.Cond == nil {
		return false
	}
	c, ok := ast.Unparen(f.Cond).(*ast.BinaryExpr)
	if !ok || c.Op != token.LSS || p.local(c.X) != v {
		return false
	}
	limit, ok := p.rangeOf(c.Y, b)
	// An upper bound that can change down the loop is still safe only
	// if the variable itself is unchanged in this body.
	bound := p.local(c.Y)
	if !ok || bound == nil {
		return false
	}
	update, ok := f.Body.List[0].(*ast.AssignStmt)
	if !ok || update.Tok != token.SUB_ASSIGN && update.Tok != token.ADD_ASSIGN || len(update.Lhs) != 1 || len(update.Rhs) != 1 ||
		p.local(update.Lhs[0]) != v {
		return false
	}
	d, k := p.literal(update.Rhs[0])
	if !k || update.Tok != token.ADD_ASSIGN || d <= 0 || limit.hi == math.MaxInt64 || limit.hi <= start || limit.hi-1 > math.MaxInt64-d {
		return false
	}
	check := true
	ast.Inspect(f.Body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.AssignStmt:
			if x == update {
				return true
			}
			for _, a := range x.Lhs {
				z := p.local(a)
				check = check && z != v && z != bound
			}
		case *ast.IncDecStmt:
			z := p.local(x.X)
			check = check && z != v && z != bound
		case *ast.RangeStmt:
			for _, a := range []ast.Expr{x.Key, x.Value} {
				z := p.local(a)
				check = check && z != v && z != bound
			}
		case *ast.BranchStmt:
			check = false
		}
		return check
	})
	if !check {
		return false
	}
	in := p.invalidateRebound(b.copy(), f.Body)
	hi := limit.hi - 1
	hi -= (hi - start) % d
	in.ranges[v] = endianIntRange{start, hi}
	p.stmt(f.Body, in, emit)
	return true
}
func (p *endianProof) finalBreakGuard(f *ast.ForStmt, out endianBounds) {
	if f.Cond != nil || len(f.Body.List) == 0 {
		return
	}
	last, ok := f.Body.List[len(f.Body.List)-1].(*ast.IfStmt)
	if !ok || last.Init != nil || last.Else != nil || len(last.Body.List) != 1 {
		return
	}
	br, ok := last.Body.List[0].(*ast.BranchStmt)
	if !ok || br.Tok != token.BREAK || br.Label != nil {
		return
	}
	other := false
	ast.Inspect(f.Body, func(n ast.Node) bool {
		if _, ok := n.(*ast.FuncLit); ok {
			return false
		}
		if a, ok := n.(*ast.BranchStmt); ok && a != br {
			other = true
		}
		return !other
	})
	if !other {
		p.guardRange(last.Cond, true, out)
	}
}
