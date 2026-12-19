package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"math"
)

// A length relation exactly means n = len(header) + delta. Track only
// local Go values with no address/closure escape; backing bytes need not
// be immutable. The fact certifies bounds, never contents.
type endianLenRelation struct {
	header *types.Var
	delta  int64
}
type endianBlockQuotient struct {
	base endianLenRelation
	size int64
}
type endianBounds struct {
	min       map[*types.Var]int64
	ints      map[*types.Var]endianLenRelation
	quotients map[*types.Var]endianBlockQuotient
	ranges    map[*types.Var]endianIntRange
}

func newEndianBounds() endianBounds {
	return endianBounds{map[*types.Var]int64{}, map[*types.Var]endianLenRelation{}, map[*types.Var]endianBlockQuotient{}, map[*types.Var]endianIntRange{}}
}
func (x endianBounds) copy() endianBounds {
	var y = newEndianBounds()
	for k, v := range x.min {
		y.min[k] = v
	}
	for k, v := range x.ints {
		y.ints[k] = v
	}
	for k, v := range x.quotients {
		y.quotients[k] = v
	}
	for k, v := range x.ranges {
		y.ranges[k] = v
	}
	return y
}
func (x endianBounds) intersect(y endianBounds) endianBounds {
	out := newEndianBounds()
	for k, v := range x.min {
		if m := min(v, y.min[k]); m > 0 {
			out.min[k] = m
		}
	}
	for k, v := range x.ints {
		if y.ints[k] == v {
			out.ints[k] = v
		}
	}
	for k, v := range x.quotients {
		if y.quotients[k] == v {
			out.quotients[k] = v
		}
	}
	for k, v := range x.ranges {
		if n, ok := y.ranges[k]; ok {
			out.ranges[k] = endianIntRange{min(v.lo, n.lo), max(v.hi, n.hi)}
		}
	}
	return out
}
func (x endianBounds) entails(y endianBounds) bool {
	for k, v := range y.min {
		if x.min[k] < v {
			return false
		}
	}
	for k, v := range y.ints {
		if x.ints[k] != v {
			return false
		}
	}
	for k, v := range y.quotients {
		if x.quotients[k] != v {
			return false
		}
	}
	for k, v := range y.ranges {
		n, ok := x.ranges[k]
		if !ok || n.lo < v.lo || n.hi > v.hi {
			return false
		}
	}
	return true
}

type endianProof struct {
	e            Emitter
	root         ast.Node
	vars         map[*types.Var]bool
	slices       map[*ast.SliceExpr]bool
	indexes      map[*ast.IndexExpr]bool
	calls        map[*ast.CallExpr]bool
	witnessCalls map[*ast.Ident][]int64
}

func (p *endianProof) local(x ast.Expr) *types.Var {
	id, ok := ast.Unparen(x).(*ast.Ident)
	if !ok {
		return nil
	}
	v, ok := p.e.p.Info.ObjectOf(id).(*types.Var)
	if !ok || v.Pkg() != p.e.p.Type || v.Parent() == nil || v.Parent() == p.e.p.Type.Scope() {
		return nil
	}
	if _, checked := p.vars[v]; !checked {
		p.vars[v] = byteHeaderDoesNotEscape(p.e.p, p.root, v)
	}
	if !p.vars[v] {
		return nil
	}
	return v
}
func (p *endianProof) header(x ast.Expr) *types.Var {
	v := p.local(x)
	if v == nil || !goBytes(v.Type()) {
		return nil
	}
	return v
}
func (p *endianProof) literal(x ast.Expr) (int64, bool) {
	v := integerConstant(p.e.p, x)
	if v == nil {
		return 0, false
	}
	return constant.Int64Val(v)
}

// Split a nonnegative pinned int and verify that a power-of-two
// quotient contribution is paired with the exact same low remainder.
// Both halves are no larger than x and their sum is exactly x, so no
// overflow or signed-remainder assumption is added to the Go program.
func (p *endianProof) blockQuotient(x ast.Expr, b endianBounds) (endianBlockQuotient, bool) {
	if v := p.local(x); v != nil {
		q, ok := b.quotients[v]
		return q, ok
	}
	mul, ok := ast.Unparen(x).(*ast.BinaryExpr)
	if !ok || mul.Op != token.MUL {
		return endianBlockQuotient{}, false
	}
	size, ok := p.literal(mul.Y)
	if !ok || size <= 1 || (size&(size-1)) != 0 {
		return endianBlockQuotient{}, false
	}
	q, ok := ast.Unparen(mul.X).(*ast.BinaryExpr)
	if !ok || q.Op != token.QUO {
		return endianBlockQuotient{}, false
	}
	d, ok := p.literal(q.Y)
	if !ok || d != size {
		return endianBlockQuotient{}, false
	}
	base, total := p.length(q.X, b)
	return endianBlockQuotient{base, size}, total && base.delta >= -b.min[base.header] && base.delta <= 0
}
func (p *endianProof) rejoinedLength(x, y ast.Expr, b endianBounds) (endianLenRelation, bool) {
	q, ok := p.blockQuotient(x, b)
	if !ok {
		return endianLenRelation{}, false
	}
	r, ok := ast.Unparen(y).(*ast.BinaryExpr)
	if !ok || r.Op != token.AND {
		return endianLenRelation{}, false
	}
	mask, ok := p.literal(r.Y)
	if !ok || mask != q.size-1 {
		return endianLenRelation{}, false
	}
	part, total := p.length(r.X, b)
	return q.base, total && part == q.base && part.delta >= -b.min[part.header] && part.delta <= 0
}

func (p *endianProof) length(x ast.Expr, b endianBounds) (endianLenRelation, bool) {
	if x == nil {
		return endianLenRelation{}, false
	}
	x = ast.Unparen(x)
	if n := p.local(x); n != nil {
		r, ok := b.ints[n]
		return r, ok
	}
	switch a := x.(type) {
	case *ast.CallExpr:
		if id, ok := ast.Unparen(a.Fun).(*ast.Ident); ok && !a.Ellipsis.IsValid() &&
			len(a.Args) == 1 && p.e.p.Info.Uses[id] == types.Universe.Lookup("len") {
			v := p.header(a.Args[0])
			return endianLenRelation{header: v}, v != nil
		}
	case *ast.BinaryExpr:
		if a.Op == token.ADD {
			if r, ok := p.rejoinedLength(a.X, a.Y, b); ok {
				return r, true
			}
		}
		// Every intermediate must be in [0,len]; this proves there
		// is no Go signed overflow when offset arithmetic is combined.
		if a.Op != token.ADD && a.Op != token.SUB {
			break
		}
		r, ok := p.length(a.X, b)
		k, c := p.literal(a.Y)
		if !ok || !c || k == math.MinInt64 {
			break
		}
		if a.Op == token.SUB {
			k = -k
		}
		if k < 0 && r.delta < math.MinInt64-k || k > 0 && r.delta > math.MaxInt64-k {
			break
		}
		r.delta += k
		if r.delta <= 0 && r.delta >= -b.min[r.header] {
			return r, true
		}
	}
	return endianLenRelation{}, false
}
func (p *endianProof) guard(x ast.Expr, yes bool, b endianBounds) {
	p.guardRange(x, yes, b)
	c, ok := ast.Unparen(x).(*ast.BinaryExpr)
	if !ok {
		return
	}
	if c.Op == token.LAND && yes || c.Op == token.LOR && !yes {
		p.guard(c.X, yes, b)
		p.guard(c.Y, yes, b)
		return
	}
	k, ok := p.literal(c.Y)
	r, known := p.length(c.X, b)
	if !ok || !known || k < 0 || k == math.MaxInt64 {
		return
	}
	switch {
	case c.Op == token.GEQ && yes, c.Op == token.LSS && !yes, c.Op == token.EQL && yes, c.Op == token.NEQ && !yes:
	case c.Op == token.GTR && yes, c.Op == token.LEQ && !yes:
		k++
	default:
		return
	}
	if r.delta < 0 && k > math.MaxInt64+r.delta {
		return
	}
	b.min[r.header] = max(b.min[r.header], k-r.delta)
}
func (p *endianProof) guaranteedLen(x ast.Expr, b endianBounds) int64 {
	if _, n, ok := p.slice(x, b); ok {
		return n
	}
	return b.min[p.header(x)]
}

// Returns whether this exact two-index slice is known safe and a lower
// bound for the result length. Recognizes fixed windows and offsets
// relative to the current same header, never a foreign header's len.
func (p *endianProof) slice(x ast.Expr, b endianBounds) (*ast.SliceExpr, int64, bool) {
	q, ok := ast.Unparen(x).(*ast.SliceExpr)
	if !ok || q.Slice3 {
		return nil, 0, false
	}
	v := p.header(q.X)
	if v == nil || b.min[v] <= 0 {
		return nil, 0, false
	}
	lo, loKnown := int64(0), q.Low == nil
	if q.Low != nil {
		lo, loKnown = p.literal(q.Low)
	}
	if q.High == nil && loKnown && lo >= 0 && lo <= b.min[v] {
		return q, b.min[v] - lo, true
	}
	if q.High == nil && q.Low != nil {
		if r, ok := p.rangeOf(q.Low, b); ok && r.lo >= 0 && r.hi <= b.min[v] {
			return q, b.min[v] - r.hi, true
		}
	}
	if q.High != nil && loKnown {
		if hi, hiKnown := p.literal(q.High); hiKnown && lo >= 0 && lo <= hi && hi <= b.min[v] {
			return q, hi - lo, true
		}
	}
	if q.Low == nil {
		return nil, 0, false
	}
	left, valid := p.length(q.Low, b)
	if !valid || left.header != v || left.delta > 0 || left.delta < -b.min[v] {
		return nil, 0, false
	}
	if q.High == nil {
		return q, -left.delta, true
	}
	right, valid := p.length(q.High, b)
	if valid && right.header == v && left.delta <= right.delta && right.delta <= 0 {
		return q, right.delta - left.delta, true
	}
	return nil, 0, false
}
func (p *endianProof) inspect(root ast.Node, b endianBounds, emit bool) {
	if !emit || root == nil {
		return
	}
	ast.Inspect(root, func(n ast.Node) bool {
		if _, ok := n.(*ast.FuncLit); ok {
			return false
		}
		if x, ok := n.(ast.Expr); ok && p.e.unevaluatedOrderExpr(x) {
			return false
		}
		switch x := n.(type) {
		case *ast.SliceExpr:
			if _, _, ok := p.slice(x, b); ok {
				p.slices[x] = true
			}
		case *ast.IndexExpr:
			if v := p.header(x.X); v != nil {
				if k, ok := p.literal(x.Index); ok && k >= 0 && k < b.min[v] {
					p.indexes[x] = true
				}
			}
		case *ast.CallExpr:
			if p.witnessCalls != nil {
				if callee, ok := ast.Unparen(x.Fun).(*ast.Ident); ok && !x.Ellipsis.IsValid() {
					facts := make([]int64, len(x.Args))
					for i, arg := range x.Args {
						facts[i] = p.guaranteedLen(arg, b)
					}
					p.witnessCalls[callee] = facts
				}
			}
			if width := p.e.exactEndianReadWidth(x); width > 0 && p.guaranteedLen(x.Args[0], b) >= width {
				p.calls[x] = true
			}
		}
		return true
	})
}

// Rebinding a tracked header kills its facts unless it is exactly a
// checked constant suffix of itself; the local length alias then gets
// the exact compensating offset. Rebinding or changing the length
// scalar independently kills its relation except the explicit loop step.
func (p *endianProof) assign(s *ast.AssignStmt, b endianBounds) {
	old := b.copy()
	for i, x := range s.Lhs {
		if id, ok := ast.Unparen(x).(*ast.Ident); ok && id.Name == "_" && len(s.Rhs) == 1 && len(s.Lhs) == 1 && s.Tok == token.ASSIGN {
			// A successful direct bounds-probe establishes the prefix.
			// Never obtain this fact from a nested/conditional read.
			if ix, ok := ast.Unparen(s.Rhs[i]).(*ast.IndexExpr); ok {
				if v := p.header(ix.X); v != nil {
					if k, valid := p.literal(ix.Index); valid && k >= 0 && k < math.MaxInt64 {
						b.min[v] = max(b.min[v], k+1)
					}
				}
			}
		}
		v := p.local(x)
		if v == nil {
			continue
		}
		delete(b.ints, v)
		delete(b.quotients, v)
		delete(b.ranges, v)
		one := len(s.Lhs) == 1 && len(s.Rhs) == 1
		if one && types.Identical(v.Type(), types.Typ[types.Int]) {
			if s.Tok == token.ASSIGN || s.Tok == token.DEFINE {
				if r, ok := p.rangeOf(s.Rhs[0], old); ok {
					b.ranges[v] = r
				}
			} else if s.Tok == token.ADD_ASSIGN || s.Tok == token.SUB_ASSIGN {
				if r, ok := old.ranges[v]; ok {
					if k, c := p.literal(s.Rhs[0]); c && k != math.MinInt64 {
						if s.Tok == token.SUB_ASSIGN {
							k = -k
						}
						a, aok := rangeAdd(r.lo, k)
						z, zok := rangeAdd(r.hi, k)
						if aok && zok {
							b.ranges[v] = endianIntRange{a, z}
						}
					}
				}
			}
		}
		if !goBytes(v.Type()) {
			if one && (s.Tok == token.ASSIGN || s.Tok == token.DEFINE) && types.Identical(v.Type(), types.Typ[types.Int]) {
				if r, ok := p.length(s.Rhs[0], old); ok {
					b.ints[v] = r
				} else if q, ok := p.blockQuotient(s.Rhs[0], old); ok {
					b.quotients[v] = q
				}
			} else if one && s.Tok == token.SUB_ASSIGN {
				r, ok := old.ints[v]
				k, c := p.literal(s.Rhs[0])
				if ok && c && k >= 0 && r.delta >= k {
					r.delta -= k
					b.ints[v] = r
				}
			}
			continue
		}
		delete(b.min, v)
		var step int64 = -1
		if one && (s.Tok == token.ASSIGN || s.Tok == token.DEFINE) {
			q, n, ok := p.slice(s.Rhs[0], old)
			if ok {
				b.min[v] = n
				if q.High == nil && q.Low != nil && p.header(q.X) == v {
					if k, c := p.literal(q.Low); c && k >= 0 {
						step = k
					}
				}
			}
			if from := p.header(s.Rhs[0]); from != nil {
				b.min[v] = old.min[from]
			}
		}
		for key, r := range b.ints {
			if r.header != v {
				continue
			}
			if step < 0 || r.delta > math.MaxInt64-step {
				delete(b.ints, key)
				continue
			}
			r.delta += step
			b.ints[key] = r
		}
		for k, q := range b.quotients {
			if q.base.header != v {
				continue
			}
			if step < 0 || q.base.delta > math.MaxInt64-step {
				delete(b.quotients, k)
				continue
			}
			q.base.delta += step
			b.quotients[k] = q
		}
	}
}

func (p *endianProof) block(list []ast.Stmt, b endianBounds, emit bool) (endianBounds, bool) {
	for _, raw := range list {
		s, normal := p.stmt(raw, b, emit)
		b = s
		if !normal {
			return b, false
		}
	}
	return b, true
}
func (p *endianProof) stmt(raw ast.Stmt, b endianBounds, emit bool) (endianBounds, bool) {
	switch s := raw.(type) {
	case *ast.BlockStmt:
		return p.block(s.List, b, emit)
	case *ast.AssignStmt:
		p.inspect(s, b, emit)
		p.assign(s, b)
	case *ast.DeclStmt:
		p.inspect(s, b, emit)
		if d, ok := s.Decl.(*ast.GenDecl); ok && d.Tok == token.VAR {
			for _, raw := range d.Specs {
				v := raw.(*ast.ValueSpec)
				if len(v.Names) == 1 && len(v.Values) == 1 {
					p.assign(&ast.AssignStmt{Lhs: []ast.Expr{v.Names[0]}, Tok: token.DEFINE, Rhs: v.Values}, b)
				}
			}
		}
	case *ast.IncDecStmt:
		p.inspect(s, b, emit)
		delete(b.ints, p.local(s.X))
		delete(b.quotients, p.local(s.X))
		delete(b.ranges, p.local(s.X))
	case *ast.IfStmt:
		if s.Init != nil {
			b, _ = p.stmt(s.Init, b, emit)
		}
		p.inspect(s.Cond, b, emit)
		l, r := b.copy(), b.copy()
		p.guard(s.Cond, true, l)
		p.guard(s.Cond, false, r)
		l, a := p.stmt(s.Body, l, emit)
		other := true
		if s.Else != nil {
			r, other = p.stmt(s.Else, r, emit)
		}
		if !a {
			return r, other
		}
		if !other {
			return l, true
		}
		return l.intersect(r), true
	case *ast.ForStmt:
		if p.constantCounterBody(s, b, emit) {
			return p.invalidateRebound(b, s), true
		}
		if s.Init != nil {
			b, _ = p.stmt(s.Init, b, emit)
		}
		// Verify an inductive loop-head invariant on path fallthrough.
		// Unknown backedges kill facts instead of guessing bounds.
		head := b.copy()
		valid := true
		ast.Inspect(s.Body, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.FuncLit:
				return false
			case *ast.BranchStmt:
				if x.Label != nil || x.Tok == token.CONTINUE || x.Tok == token.GOTO {
					valid = false
					return false
				}
			case *ast.LabeledStmt:
				valid = false
				return false
			}
			return valid
		})
		if valid {
			for i := 0; i < 3; i++ {
				inner := head.copy()
				if s.Cond != nil {
					p.guard(s.Cond, true, inner)
				}
				next, back := p.stmt(s.Body, inner, false)
				if back && s.Post != nil {
					next, _ = p.stmt(s.Post, next, false)
				}
				if !back || next.entails(head) {
					// The second walk records certificates; its facts are discarded.
					if emit {
						p.inspect(s.Cond, head, true)
						in := head.copy()
						if s.Cond != nil {
							p.guard(s.Cond, true, in)
						}
						out, cont := p.stmt(s.Body, in, true)
						if cont && s.Post != nil {
							p.stmt(s.Post, out, true)
						}
					}
					// An arbitrary break may leave the loop with any
					// bounds. Keep only facts for unchanged locals.
					exit := p.invalidateRebound(b, s)
					p.finalBreakGuard(s, exit)
					return exit, true
				}
				head = head.intersect(next)
			}
		}
		exit := p.invalidateRebound(b, s)
		p.finalBreakGuard(s, exit)
		return exit, true
	case *ast.BranchStmt:
		if s.Tok == token.BREAK && s.Label == nil {
			return b, false
		}
		return newEndianBounds(), false
	case *ast.ReturnStmt:
		p.inspect(s, b, emit)
		return b, false
	case *ast.RangeStmt, *ast.SwitchStmt, *ast.TypeSwitchStmt, *ast.SelectStmt, *ast.LabeledStmt:
		// Do not certify inside unmodeled control flow.
		return p.invalidateRebound(b, s), true
	default:
		p.inspect(raw, b, emit)
	}
	return b, true
}
func (p *endianProof) invalidateRebound(b endianBounds, root ast.Node) endianBounds {
	ast.Inspect(root, func(n ast.Node) bool {
		kill := func(x ast.Expr) {
			v := p.local(x)
			if v == nil {
				return
			}
			delete(b.ints, v)
			delete(b.min, v)
			for key, r := range b.ints {
				if r.header == v {
					delete(b.ints, key)
				}
			}
			delete(b.quotients, v)
			delete(b.ranges, v)
			for k, q := range b.quotients {
				if q.base.header == v {
					delete(b.quotients, k)
				}
			}
		}
		switch s := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.AssignStmt:
			for _, x := range s.Lhs {
				kill(x)
			}
		case *ast.IncDecStmt:
			kill(s.X)
		case *ast.RangeStmt:
			if s.Key != nil {
				kill(s.Key)
			}
			if s.Value != nil {
				kill(s.Value)
			}
		}
		return true
	})
	return b
}
func (e *Emitter) planEndianProof(root *ast.BlockStmt) {
	if root == nil || !e.c.hasStandardAuditBinary || e.c.pkgs["encoding/binary"] != nil ||
		!e.c.proveClosedByteWindows {
		return
	}
	needed, jump := false, false
	ast.Inspect(root, func(n ast.Node) bool {
		switch q := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.CallExpr:
			needed = needed || e.exactEndianReadWidth(q) > 0
		case *ast.BranchStmt:
			jump = jump || q.Tok == token.GOTO || q.Label != nil
		}
		return !jump
	})
	if !needed || jump {
		return
	}
	p := freshEndianProof(*e, root)
	ingress := newEndianBounds()
	for v, n := range e.c.closedEndianEntryBounds[root] {
		ingress.min[v] = n
	}
	p.block(root.List, ingress, true)
	if len(p.calls) == 0 {
		return
	}
	e.c.usesGuardedEndianOrder = true
	if e.guardedEndianSlices == nil {
		e.guardedEndianSlices = map[*ast.SliceExpr]bool{}
	}
	if e.guardedEndianCalls == nil {
		e.guardedEndianCalls = map[*ast.CallExpr]bool{}
	}
	for node := range p.slices {
		e.guardedEndianSlices[node] = true
	}
	for node := range p.calls {
		e.guardedEndianCalls[node] = true
	}
	e.guardedEndianIndexes = p.indexes
}

func freshEndianProof(e Emitter, root ast.Node) endianProof {
	return endianProof{e: e, root: root, vars: map[*types.Var]bool{}, slices: map[*ast.SliceExpr]bool{}, indexes: map[*ast.IndexExpr]bool{}, calls: map[*ast.CallExpr]bool{}}
}
