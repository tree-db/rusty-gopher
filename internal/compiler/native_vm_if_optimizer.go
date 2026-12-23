package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

type nativeVMIfOptimizer struct {
	prefix  *nativeVMCodePrefix
	named   *nativeVMNamedCodePatches
	patches *nativeVMDeferredCodePatches
	method  *types.Func
	decl    *ast.FuncDecl
	owner   *types.Var
	pc      *types.Var
	pcc     *types.Var
	at      *ast.DeferStmt
	guard   *ast.IfStmt
	stores  [3]*ast.AssignStmt
}

// The real compileIf cleanup rewrites only three opcode fields after
// checking the two original branch constants. Payloads and pointers
// remain in their actual Code slots. No eager optimization at defer.
func prepareNativeVMIfOptimizer(prefix *nativeVMCodePrefix, named *nativeVMNamedCodePatches,
	patches *nativeVMDeferredCodePatches, conditional, call *types.Func,
	dup, exp, constant, noop, push *types.Const,
) *nativeVMIfOptimizer {
	if prefix == nil || prefix.buffer == nil || named == nil || patches == nil ||
		named.buffer != prefix.buffer || patches.prefix != prefix || patches.relay == nil ||
		conditional == nil || call == nil || conditional == call {
		return nil
	}
	p, root := prefix.buffer.p, prefix.buffer.root
	tags := map[*types.Const]bool{}
	for _, t := range []*types.Const{dup, exp, constant, noop, push} {
		if t == nil || tags[t] || t.Pkg() != p.Type || !types.Identical(t.Type(), root.words.discriminant.Type()) {
			return nil
		}
		tags[t] = true
	}
	d := logicalDecl(p, conditional)
	sig, _ := conditional.Type().(*types.Signature)
	if d == nil || d.Body == nil || sig == nil || sig.Recv() == nil ||
		!types.Identical(sig.Recv().Type(), root.owner.Type()) || len(d.Body.List) < 10 ||
		!nativeCompilerHeaderStableReceiver(p, d.Body, sig.Recv()) {
		return nil
	}
	q := &nativeVMIfOptimizer{prefix: prefix, named: named, patches: patches, method: conditional, decl: d, owner: sig.Recv()}
	if !q.matchOriginalLoop(dup, exp, constant, noop, push) || !q.allLazyFactories() || !q.protectEarlierNonNil(call) {
		return nil
	}
	return q
}

func (q *nativeVMIfOptimizer) matchOriginalLoop(dup, exp, constant, noop, push *types.Const) bool {
	p, b := q.prefix.buffer.p, q.decl.Body.List
	if !q.appendTag(b[1], dup) || !q.appendTag(b[2], exp) {
		return false
	}
	save := nativeVMF64Assignment(b[3], token.DEFINE, 1, 1)
	if save == nil || !q.prefix.length(save.Rhs[0], q.owner) {
		return false
	}
	q.pc = ordinaryKeysDefined(p.Info, save.Lhs[0])
	if q.pc == nil || !q.prefix.stableLocal(q.decl.Body, q.pc) {
		return false
	}
	for n := range ast.Preorder(q.decl.Body) {
		d, _ := n.(*ast.DeferStmt)
		if d == nil || d.Call == nil || d.Call.Ellipsis.IsValid() || len(d.Call.Args) != 0 {
			continue
		}
		f, _ := ast.Unparen(d.Call.Fun).(*ast.FuncLit)
		if f == nil || f.Body == nil || len(f.Body.List) != 1 || !nativeVMRootScopeFnType(p.Info.TypeOf(f), nil) {
			continue
		}
		g, _ := f.Body.List[0].(*ast.IfStmt)
		if g == nil || g.Init != nil || g.Else != nil || g.Body == nil || len(g.Body.List) != 3 || q.at != nil {
			return false
		}
		q.at, q.guard = d, g
	}
	if q.at == nil || !q.prefix.noSubsequentTrim(p, q.method, q.at) {
		return false
	}
	var parts []ast.Expr
	var split func(ast.Expr)
	split = func(v ast.Expr) {
		if b, _ := ast.Unparen(v).(*ast.BinaryExpr); b != nil && b.Op == token.LAND {
			split(b.X)
			split(b.Y)
		} else {
			parts = append(parts, v)
		}
	}
	split(q.guard.Cond)
	if len(parts) != 5 {
		return false
	}
	bound, _ := ast.Unparen(parts[0]).(*ast.BinaryExpr)
	if bound == nil || bound.Op != token.EQL || !q.prefix.length(bound.Y, q.owner) {
		return false
	}
	lenExpr, _ := ast.Unparen(bound.X).(*ast.BinaryExpr)
	if lenExpr == nil || lenExpr.Op != token.ADD || !nativeVMEntryInt(p, lenExpr.Y, 4) {
		return false
	}
	q.pcc = ordinaryIteratorVariable(p.Info, lenExpr.X)
	if q.pcc == nil || q.pcc == q.pc || !q.prefix.stableLocal(q.decl.Body, q.pcc) {
		return false
	}
	found := false
	for _, n := range b {
		a := nativeVMF64Assignment(n, token.DEFINE, 1, 1)
		if a != nil && ordinaryKeysDefined(p.Info, a.Lhs[0]) == q.pcc {
			if found || !q.prefix.length(a.Rhs[0], q.owner) || a.Pos() <= save.Pos() || a.End() >= q.at.Pos() {
				return false
			}
			found = true
		}
	}
	if !found {
		return false
	}
	for i, offset := range []int64{1, 3} {
		n, _ := ast.Unparen(parts[1+i*2]).(*ast.BinaryExpr)
		s, _ := ast.Unparen(parts[2+i*2]).(*ast.BinaryExpr)
		if n == nil || s == nil || n.Op != token.NEQ || s.Op != token.EQL || !p.Info.Types[n.Y].IsNil() ||
			!q.index(n.X, q.pcc, token.ADD, offset) ||
			!q.op(s.X, q.pcc, token.ADD, offset) || !q.constUse(s.Y, constant) {
			return false
		}
	}
	for i, n := range q.guard.Body.List {
		a := nativeVMF64Assignment(n, token.ASSIGN, 1, 1)
		if a == nil {
			return false
		}
		if i == 0 {
			if !q.op(a.Lhs[0], q.pc, token.SUB, 2) || !q.constUse(a.Rhs[0], noop) {
				return false
			}
		} else if !q.op(a.Lhs[0], q.pcc, token.ADD, int64(i*2-1)) || !q.constUse(a.Rhs[0], push) {
			return false
		}
		q.stores[i] = a
	}
	return true
}

func (q *nativeVMIfOptimizer) appendTag(n ast.Stmt, want *types.Const) bool {
	p, buf := q.prefix.buffer.p, q.prefix.buffer
	stmt, _ := n.(*ast.ExprStmt)
	if stmt == nil {
		return false
	}
	c, sel, f := ordinaryNormalizeBoundCall(p, stmt.X)
	if c == nil || sel == nil || f == nil || c.Ellipsis.IsValid() || len(c.Args) != 1 ||
		!nativeVMWireStackRef(p, sel.X, q.owner) || !q.prefix.one(n, q.owner) {
		return false
	}
	addr, _ := ast.Unparen(c.Args[0]).(*ast.UnaryExpr)
	if addr == nil || addr.Op != token.AND {
		return false
	}
	lit, _ := ast.Unparen(addr.X).(*ast.CompositeLit)
	if lit == nil || len(lit.Elts) != 1 || !types.Identical(p.Info.TypeOf(lit), buf.root.words.owner) {
		return false
	}
	kv, _ := lit.Elts[0].(*ast.KeyValueExpr)
	if kv == nil {
		return false
	}
	k, _ := ast.Unparen(kv.Key).(*ast.Ident)
	return k != nil && p.Info.Uses[k] == buf.root.words.discriminant && q.constUse(kv.Value, want)
}

func (q *nativeVMIfOptimizer) constUse(x ast.Expr, t *types.Const) bool {
	n, _ := ast.Unparen(x).(*ast.Ident)
	return n != nil && q.prefix.buffer.p.Info.Uses[n] == t
}

func (q *nativeVMIfOptimizer) index(x ast.Expr, base *types.Var, sign token.Token, n int64) bool {
	p, buf := q.prefix.buffer.p, q.prefix.buffer
	i, _ := ast.Unparen(x).(*ast.IndexExpr)
	if i == nil || nativeVMEntryDirectField(p, i.X, q.owner) != buf.compilerVec {
		return false
	}
	diff, _ := ast.Unparen(i.Index).(*ast.BinaryExpr)
	return diff != nil && diff.Op == sign && nativeVMWireStackRef(p, diff.X, base) && nativeVMEntryInt(p, diff.Y, n)
}

func (q *nativeVMIfOptimizer) op(x ast.Expr, base *types.Var, sign token.Token, n int64) bool {
	p := q.prefix.buffer.p
	s, _ := ast.Unparen(x).(*ast.SelectorExpr)
	return s != nil && p.Info.Uses[s.Sel] == q.prefix.buffer.root.words.discriminant && q.index(s.X, base, sign, n)
}

// No untracked lazy value can write nil into a previously live slot.
// Every physical factory is the actual root/direct/deferred/relay
// constructor, with the original typed &code result.
func (q *nativeVMIfOptimizer) allLazyFactories() bool {
	buf, p := q.prefix.buffer, q.prefix.buffer.p
	roster := map[*ast.CallExpr]bool{}
	root, _ := ast.Unparen(buf.root.bind.Rhs[0]).(*ast.CallExpr)
	relay, _ := ast.Unparen(q.patches.relay.reserve.Rhs[0]).(*ast.CallExpr)
	if root == nil || relay == nil || root == relay {
		return false
	}
	roster[root], roster[relay] = true, true
	for site := range q.named.begin {
		use, _ := ast.Unparen(site.Rhs[0]).(*ast.CallExpr)
		if use == nil || roster[use] {
			return false
		}
		roster[use] = true
	}
	for site := range q.patches.patch {
		use, _ := ast.Unparen(site.Call.Fun).(*ast.CallExpr)
		if use == nil || roster[use] {
			return false
		}
		roster[use] = true
	}
	if len(roster) != 17 {
		return false
	}
	for _, f := range p.Files {
		par := parentNodes(f)
		for n := range ast.Preorder(f) {
			id, _ := n.(*ast.Ident)
			if id == nil || p.Info.Uses[id] != buf.root.lazy {
				continue
			}
			s, _ := closedCallableParent(par, id).(*ast.SelectorExpr)
			if s == nil || s.Sel != id {
				return false
			}
			c, _ := closedCallableParent(par, s).(*ast.CallExpr)
			if c == nil || !roster[c] || len(c.Args) != 1 || c.Ellipsis.IsValid() || ast.Unparen(c.Fun) != s {
				return false
			}
			delete(roster, c)
		}
	}
	return len(roster) == 0
}

// Fresh pointer writes preserve nonnil entries even if they alter the
// record. The only pointer copies that might carry a nil source are
// the actual call optimizer's two stores. Each is above that helper's
// entry prefix; no nested helper can replace the earlier If dup with
// such a copy. CodeBuffer has already sealed every vector field use.
func (q *nativeVMIfOptimizer) protectEarlierNonNil(call *types.Func) bool {
	buf, p := q.prefix.buffer, q.prefix.buffer.p
	d := logicalDecl(p, call)
	sig, _ := call.Type().(*types.Signature)
	if d == nil || d.Body == nil || len(d.Body.List) < 5 || sig == nil || sig.Recv() == nil || sig.Params().Len() != 4 {
		return false
	}
	before, _ := d.Body.List[3].(*ast.IfStmt)
	if before == nil || before.Init != nil || before.Else != nil || before.Body == nil || len(before.Body.List) != 1 ||
		!q.prefix.one(d.Body.List[2], sig.Recv()) || !q.prefix.one(before.Body.List[0], sig.Recv()) {
		return false
	}
	cmp, _ := ast.Unparen(before.Cond).(*ast.BinaryExpr)
	indexing := sig.Params().At(3)
	if cmp == nil || cmp.Op != token.GEQ || !nativeVMWireStackRef(p, cmp.X, indexing) ||
		!nativeVMEntryInt(p, cmp.Y, 0) || !q.prefix.stableLocal(d.Body, indexing) {
		return false
	}
	copies := 0
	for _, f := range p.Files {
		par := parentNodes(f)
		for n := range ast.Preorder(f) {
			a, _ := n.(*ast.AssignStmt)
			if a == nil || a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
				continue
			}
			idx, _ := ast.Unparen(a.Lhs[0]).(*ast.IndexExpr)
			if idx == nil {
				continue
			}
			s, _ := ast.Unparen(idx.X).(*ast.SelectorExpr)
			if s == nil || p.Info.Uses[s.Sel] != buf.compilerVec {
				continue
			}
			switch src := ast.Unparen(a.Rhs[0]).(type) {
			case *ast.UnaryExpr:
				lit, _ := ast.Unparen(src.X).(*ast.CompositeLit)
				if src.Op != token.AND || lit == nil || !types.Identical(p.Info.TypeOf(lit), buf.root.words.owner) {
					return false
				}
			case *ast.CallExpr:
				owner := ordinaryIteratorEnclosingDecl(par, a)
				if owner == nil || p.Info.Defs[owner.Name] != buf.root.lazy {
					return false
				}
				// The very same actual factory body was checked by root.
			case *ast.IndexExpr:
				if ordinaryIteratorEnclosingDecl(par, a) != d || nativeVMEntryDirectField(p, src.X, sig.Recv()) != buf.compilerVec {
					return false
				}
				b, _ := closedCallableParent(par, a).(*ast.BlockStmt)
				var next *ast.AssignStmt
				if b != nil {
					for i, n := range b.List {
						if n == a && i+1 < len(b.List) {
							next, _ = b.List[i+1].(*ast.AssignStmt)
							break
						}
					}
				}
				if next == nil || q.prefix.slices[next] != d ||
					!nativeVMIfCopyIndex(q.prefix, sig.Recv(), idx.Index, src.Index, next) {
					return false
				}
				copies++
			default:
				return false
			}
		}
	}
	return copies == 2
}

func nativeVMIfCopyIndex(prefix *nativeVMCodePrefix, recv *types.Var,
	left, right ast.Expr, trim *ast.AssignStmt) bool {
	p := prefix.buffer.p
	if len(trim.Rhs) != 1 {
		return false
	}
	v, _ := ast.Unparen(trim.Rhs[0]).(*ast.SliceExpr)
	a, _ := ast.Unparen(left).(*ast.BinaryExpr)
	b, _ := ast.Unparen(right).(*ast.BinaryExpr)
	if v == nil || a == nil || b == nil || a.Op != b.Op {
		return false
	}
	h, _ := ast.Unparen(v.High).(*ast.BinaryExpr)
	if h == nil || h.Op != a.Op {
		return false
	}
	if a.Op == token.ADD {
		j := ordinaryIteratorVariable(p.Info, h.X)
		return j != nil && nativeVMWireStackRef(p, a.X, j) && nativeVMWireStackRef(p, b.X, j) &&
			nativeVMEntryInt(p, a.Y, 1) && nativeVMEntryInt(p, b.Y, 2) && nativeVMEntryInt(p, h.Y, 2)
	}
	return a.Op == token.SUB && prefix.length(a.X, recv) && prefix.length(b.X, recv) &&
		prefix.length(h.X, recv) && nativeVMEntryInt(p, a.Y, 2) && nativeVMEntryInt(p, b.Y, 1) &&
		nativeVMEntryInt(p, h.Y, 1)
}

func (q *nativeVMIfOptimizer) stmt(e Emitter, at *ast.DeferStmt) string {
	if q == nil || at != q.at || !e.staticDefers || e.p != q.prefix.buffer.p || e.test || e.genericName != "" ||
		!e.c.staticDeferFrames[q.decl].own[at] || e.slots[q.owner] || e.slots[q.pc] || e.slots[q.pcc] {
		return ""
	}
	c, pc, pcc := e.object(q.owner, q.owner.Name()), e.object(q.pc, q.pc.Name()), e.object(q.pcc, q.pcc.Name())
	out := "{ let " + c + " = " + c + ".clone(); let " + pc + " = " + pc + "; let " + pcc + " = " + pcc +
		"; _g_defers.push(move || { if " + e.eval(q.guard.Cond, types.Typ[types.Bool]) + " {\n"
	for _, a := range q.stores {
		s := ast.Unparen(a.Lhs[0]).(*ast.SelectorExpr)
		i := ast.Unparen(s.X).(*ast.IndexExpr)
		at := e.eval(i.Index, types.Typ[types.Int])
		tag := e.eval(a.Rhs[0], q.prefix.buffer.root.words.discriminant.Type())
		out += "{ let _g_at = usize::try_from(" + at + ").expect(\"slice index out of range\"); " +
			"let _g_code = " + c + ".with(|c| c." + name(q.prefix.buffer.compilerVec.Name()) + ".clone()).get(_g_at); " +
			"_g_code.with_mut(|code| code." + name(q.prefix.buffer.root.words.discriminant.Name()) +
			" = " + tag + "); }\n"
	}
	e.c.usesPtr, e.c.usesSlice = true, true
	return out + "} }); }\n"
}
