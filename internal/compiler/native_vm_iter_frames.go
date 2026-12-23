package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

type nativeVMFrameSource struct {
	arm  *ast.CaseClause
	value *types.Var
	make *ast.CallExpr
	fill *ast.RangeStmt
}

type nativeVMIterFrames struct {
	tail  *nativeVMTailIter
	sort  *nativeVMSortProspect
	array nativeVMFrameSource
	object nativeVMFrameSource
}

// Check the original source of the private frames. The map comparator
// proof is the *existing* exact physical sort.Slice binding, not a
// new claim about arbitrary sorted callbacks.
func prepareNativeVMIterFrames(tail *nativeVMTailIter, sort *nativeVMSortProspect) *nativeVMIterFrames {
	if tail == nil || tail.live == nil || tail.live.dispatch == nil || tail.frames == nil ||
		tail.boundary == nil || tail.boundary.result == nil || sort == nil || sort.site == nil ||
		sort.pkg != tail.live.address.words.pkg || sort.arm == nil ||
		sort.site.data != tail.frames || sort.site.row != tail.boundary.result.frame {
		return nil
	}
	p := sort.pkg
	q := &nativeVMIterFrames{tail: tail, sort: sort}
	for _, raw := range tail.live.dispatch.Body.List {
		arm, _ := raw.(*ast.CaseClause)
		if arm == nil || len(arm.List) != 1 {
			continue
		}
		t := p.Info.TypeOf(arm.List[0])
		if t == nil {
			continue
		}
		switch ordinaryAnyCollectionTag(types.Unalias(t)) {
		case "Array":
			if q.array.arm != nil {
				return nil
			}
			pick := q.matchFrames(arm, false)
			if pick == nil || !q.matchArrayFill(pick) {
				return nil
			}
			q.array = *pick
		case "Object":
			if q.object.arm != nil || arm != sort.arm {
				return nil
			}
			pick := q.matchFrames(arm, true)
			if pick == nil || pick.value != sort.site.m || pick.make != sort.site.makeCall ||
				pick.fill != sort.site.fill {
				return nil
			}
			q.object = *pick
		}
	}
	if q.array.arm == nil || q.object.arm == nil {
		return nil
	}
	return q
}

// Do not rewrite the two guards. Path identity and the labeled Break
// on zero-length are evaluated on the original input before this fill.
func (q *nativeVMIterFrames) matchFrames(arm *ast.CaseClause, object bool) *nativeVMFrameSource {
	p, tail := q.sort.pkg, q.tail
	want, rangeAt := 4, 3
	if object {
		want, rangeAt = 6, 4
	}
	if len(arm.Body) != want {
		return nil
	}
	v, _ := p.Info.Implicits[arm].(*types.Var)
	guard, _ := arm.Body[0].(*ast.IfStmt)
	empty, _ := arm.Body[1].(*ast.IfStmt)
	a := nativeVMF64Assignment(arm.Body[2], token.ASSIGN, 1, 1)
	fill, _ := arm.Body[rangeAt].(*ast.RangeStmt)
	if v == nil || guard == nil || guard.Init != nil || guard.Else != nil || guard.Body == nil ||
		len(guard.Body.List) != 2 || tail.live.branch(guard.Body.List[1], token.BREAK) == nil ||
		empty == nil || empty.Init != nil || empty.Else != nil || empty.Body == nil ||
		len(empty.Body.List) != 1 || tail.live.branch(empty.Body.List[0], token.BREAK) == nil ||
		a == nil || ordinaryIteratorVariable(p.Info, a.Lhs[0]) != tail.frames ||
		fill == nil || fill.Tok != token.DEFINE || ordinaryIteratorVariable(p.Info, fill.X) != v {
		return nil
	}
	c, _ := ast.Unparen(empty.Cond).(*ast.BinaryExpr)
	if c == nil || c.Op != token.EQL || !tail.boundary.result.int(c.Y, 0) {
		return nil
	}
	l := q.tail.boundary.result.producer.values.builtin(c.X, "len", 1)
	m := q.tail.boundary.result.producer.values.builtin(a.Rhs[0], "make", 2)
	if l == nil || m == nil || ordinaryIteratorVariable(p.Info, l.Args[0]) != v ||
		!types.Identical(p.Info.TypeOf(m.Args[0]), tail.frames.Type()) {
		return nil
	}
	size := q.tail.boundary.result.producer.values.builtin(m.Args[1], "len", 1)
	if size == nil || ordinaryIteratorVariable(p.Info, size.Args[0]) != v {
		return nil
	}
	return &nativeVMFrameSource{arm, v, m, fill}
}

func (q *nativeVMIterFrames) matchArrayFill(a *nativeVMFrameSource) bool {
	p, tail := q.sort.pkg, q.tail
	b := a.fill.Body
	if b == nil || len(b.List) != 1 {
		return false
	}
	i := ordinaryKeysDefined(p.Info, a.fill.Key)
	v := ordinaryKeysDefined(p.Info, a.fill.Value)
	put := nativeVMF64Assignment(b.List[0], token.ASSIGN, 1, 1)
	if i == nil || v == nil || !types.Identical(i.Type(), types.Typ[types.Int]) || put == nil ||
		!exactRecursiveEmptyInterface(v.Type()) {
		return false
	}
	index, _ := ast.Unparen(put.Lhs[0]).(*ast.IndexExpr)
	lit, _ := ast.Unparen(put.Rhs[0]).(*ast.CompositeLit)
	if index == nil || lit == nil || len(lit.Elts) != 2 ||
		ordinaryIteratorVariable(p.Info, index.X) != tail.frames ||
		ordinaryIteratorVariable(p.Info, index.Index) != i ||
		!types.Identical(p.Info.TypeOf(lit), tail.boundary.result.frame) {
		return false
	}
	key, keyed := ordinaryVMCallLiteralField(p.Info, lit, tail.boundary.result.key)
	value, valued := ordinaryVMCallLiteralField(p.Info, lit, tail.value)
	return keyed && valued && ordinaryIteratorVariable(p.Info, key) == i &&
		ordinaryIteratorVariable(p.Info, value) == v
}

type nativeVMIterFramesReady struct {
	role *nativeVMIterFrames
	c *Compiler
	frame string
}

func (q *nativeVMIterFrames) finish(c *Compiler, frame string,
	ownsArray func(*Package, *ast.CaseClause, *ast.RangeStmt, *ast.CallExpr) bool,
	// In the original map window the comparator has no effects and
	// casts only its known string keys. Matching the actual result of
	// that sort by already ordered raw keys requires no mutation or
	// reentry until both header/value selections finish.
	ownsSortedMapWindow func(*Package, *nativeVMSortProspect, *ast.CaseClause, *ast.RangeStmt) bool,
) *nativeVMIterFramesReady {
	if q == nil || q.sort == nil || c == nil || frame == "" || ownsArray == nil || ownsSortedMapWindow == nil ||
		!q.sort.owns(c, q.sort.pkg, q.sort.file, q.sort.spec) ||
		!ownsArray(q.sort.pkg, q.array.arm, q.array.fill, q.array.make) ||
		!ownsSortedMapWindow(q.sort.pkg, q.sort, q.object.arm, q.object.fill) {
		return nil
	}
	return &nativeVMIterFramesReady{q, c, frame}
}

func (q *nativeVMIterFramesReady) ownsFrameSources(p *Package, dispatch *ast.TypeSwitchStmt,
	frames *types.Var, record *types.Named,
) bool {
	return q != nil && q.role != nil && q.role.sort != nil && p == q.role.sort.pkg &&
		dispatch == q.role.tail.live.dispatch && frames == q.role.tail.frames && record == q.role.tail.boundary.result.frame
}

// This expression replaces only the original fill after the existing
// nonempty/path checks. The borrowed source is sampled at the true range
// operation. Each frame receives the original shallow Go data value.
func (q *nativeVMIterFramesReady) arrayFrameFill(p *Package, arm *ast.CaseClause, value string) string {
	if q == nil || q.role == nil || p != q.role.sort.pkg || arm != q.role.array.arm ||
		value == "" || !q.c.hasOrdinaryAnyDataRole(p) {
		return ""
	}
	q.c.usesSlice = true
	tail := q.role.tail
	return fmt.Sprintf("{ let _g_src = %s; let _g_count = _g_src.len(); "+
		"let _g_rows = crate::go_slice::Slice::<%s>::make(usize::try_from(_g_count).expect(\"slice length out of range\"), None); "+
		"for _g_i in 0.._g_count { let _g_row = %s { %s: %s::Int(_g_i), %s: _g_src.get(_g_i as usize) }; "+
		"_g_rows.set(_g_i as usize, _g_row); } _g_rows }",
		value, q.frame, q.frame, name(tail.boundary.result.key.Name()), ordinaryAnyRustType, name(tail.value.Name()))
}

// Existing native map ordered initial keys compare raw Str bytes. If
// the exact sealed fill window is serial and unmodified, those unique
// keys have precisely the same order as the original stock lexical
// comparison; values are read once from the same shared handle.
func (q *nativeVMIterFramesReady) sortedMapFrameFill(p *Package, arm *ast.CaseClause, value string) string {
	if q == nil || q.role == nil || p != q.role.sort.pkg || arm != q.role.object.arm ||
		value == "" || !q.c.hasOrdinaryAnyDataRole(p) {
		return ""
	}
	q.c.usesSlice, q.c.usesMap, q.c.usesMapRange = true, true, true
	tail := q.role.tail
	return fmt.Sprintf("{ let _g_src = %s; let _g_count = _g_src.len(); "+
		"let _g_rows = crate::go_slice::Slice::<%s>::make(usize::try_from(_g_count).expect(\"slice length out of range\"), None); "+
		"for (_g_i, _g_k) in _g_src.keys_at_range_start().into_iter().enumerate() { "+
		"let (_g_value, _g_present) = _g_src.get_ok(&_g_k); "+
		"if !_g_present { unreachable!(\"checked map window cannot remove a source key\") }; "+
		"_g_rows.set(_g_i, %s { %s: %s::Str(_g_k), %s: _g_value }); } _g_rows }",
		value, q.frame, q.frame, name(tail.boundary.result.key.Name()), ordinaryAnyRustType, name(tail.value.Name()))
}
