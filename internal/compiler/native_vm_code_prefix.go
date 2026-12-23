package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

type nativeVMCodePrefixMethods struct {
	cond, object, array, call *types.Func
}

type nativeVMCodePrefix struct {
	buffer *nativeVMCodeBuffer
	slices map[*ast.AssignStmt]*ast.FuncDecl
}

// Every physical header truncation in the original selected compiler
// keeps at least that invocation's entry prefix. The actual callers
// still have to own the same compiler instance (no reentrant external
// replacement) and any specific slot must be reserved after any truncation
// in its creation frame. This is not generic Go slice-bounds elision.
func prepareNativeVMCodePrefix(buf *nativeVMCodeBuffer, methods nativeVMCodePrefixMethods) *nativeVMCodePrefix {
	if buf == nil || buf.root == nil || buf.p == nil || buf.p.Info == nil {
		return nil
	}
	p := buf.p
	q := &nativeVMCodePrefix{buf, make(map[*ast.AssignStmt]*ast.FuncDecl)}
	owners := map[*ast.FuncDecl]int{}
	for k, f := range []*types.Func{methods.cond, methods.object, methods.array, methods.call} {
		if f == nil || f.Pkg() != p.Type {
			return nil
		}
		sig, _ := f.Type().(*types.Signature)
		d := logicalDecl(p, f)
		if sig == nil || sig.Recv() == nil || !types.Identical(sig.Recv().Type(), buf.root.owner.Type()) ||
			d == nil || d.Body == nil || !nativeCompilerHeaderStableReceiver(p, d.Body, sig.Recv()) || owners[d] != 0 {
			return nil
		}
		owners[d] = k + 1
	}
	count := [5]int{}
	for _, f := range p.Files {
		par := parentNodes(f)
		for n := range ast.Preorder(f) {
			a, _ := n.(*ast.AssignStmt)
			if a == nil || a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
				continue
			}
			field, _ := ast.Unparen(a.Lhs[0]).(*ast.SelectorExpr)
			r, _ := ast.Unparen(a.Rhs[0]).(*ast.SliceExpr)
			if field == nil || r == nil || p.Info.Uses[field.Sel] != buf.compilerVec {
				continue
			}
			d := ordinaryIteratorEnclosingDecl(par, a)
			which := owners[d]
			recv := ordinaryIteratorVariable(p.Info, field.X)
			if which == 0 || recv == nil || d == nil ||
				nativeVMEntryDirectField(p, r.X, recv) != buf.compilerVec || r.Low != nil ||
				r.High == nil || r.Max != nil || r.Slice3 {
				return nil
			}
			fn, _ := p.Info.Defs[d.Name].(*types.Func)
			if fn == nil {
				return nil
			}
			sig, _ := fn.Type().(*types.Signature)
			if sig == nil || sig.Recv() != recv {
				return nil
			}
			if which == 4 {
				if !q.callTrim(d, sig, par, a, r.High) {
					return nil
				}
			} else if !q.simpleTrim(d, recv, a, r.High, which == 2) {
				return nil
			}
			count[which]++
			q.slices[a] = d
		}
	}
	if count != ([5]int{0, 1, 1, 1, 4}) {
		return nil
	}
	return q
}

func (q *nativeVMCodePrefix) length(x ast.Expr, recv *types.Var) bool {
	l := nativeCLIArgBuiltin(q.buffer.p, x, "len", 1)
	return l != nil && nativeVMEntryDirectField(q.buffer.p, l.Args[0], recv) == q.buffer.compilerVec
}

func (q *nativeVMCodePrefix) one(x ast.Stmt, recv *types.Var) bool {
	stmt, _ := x.(*ast.ExprStmt)
	if stmt == nil {
		return false
	}
	p := q.buffer.p
	call, sel, fn := ordinaryNormalizeBoundCall(p, stmt.X)
	if call == nil || sel == nil || fn == nil {
		return false
	}
	d := logicalDecl(p, fn)
	return d != nil && d.Body != nil &&
		len(d.Body.List) == 1 && d.Body.List[0] == q.buffer.appendOne &&
		len(call.Args) == 1 && !call.Ellipsis.IsValid() && nativeVMWireStackRef(p, sel.X, recv)
}

func (q *nativeVMCodePrefix) simpleTrim(d *ast.FuncDecl, recv *types.Var, trim *ast.AssignStmt,
	high ast.Expr, fromLen bool) bool {
	p := q.buffer.p
	x := ast.Unparen(high)
	if !fromLen {
		e, _ := x.(*ast.BinaryExpr)
		if e == nil || e.Op != token.SUB || !nativeVMEntryInt(p, e.Y, 1) {
			return false
		}
		x = e.X
	}
	bound := ordinaryIteratorVariable(p.Info, x)
	if bound == nil || !types.Identical(bound.Type(), types.Typ[types.Int]) {
		return false
	}
	// Only the exact typed immediate append/len predecessor establishes
	// at least one Code slot above this method's entry floor.
	found := false
	for j, node := range d.Body.List {
		bind := nativeVMF64Assignment(node, token.DEFINE, 1, 1)
		if bind == nil || ordinaryKeysDefined(p.Info, bind.Lhs[0]) != bound {
			continue
		}
		if j == 0 || !q.one(d.Body.List[j-1], recv) || !q.length(bind.Rhs[0], recv) || bind.End() >= trim.Pos() {
			return false
		}
		found = true
	}
	if !found {
		return false
	}
	for n := range ast.Preorder(d.Body) {
		switch o := n.(type) {
		case *ast.AssignStmt:
			for _, lhs := range o.Lhs {
				if nativeVMWireStackRef(p, lhs, bound) {
					return false
				}
			}
		case *ast.IncDecStmt:
			if nativeVMWireStackRef(p, o.X, bound) {
				return false
			}
		case *ast.UnaryExpr:
			if o.Op == token.AND && nativeVMWireStackRef(p, o.X, bound) {
				return false
			}
		}
	}
	return true
}

func (q *nativeVMCodePrefix) callTrim(d *ast.FuncDecl, sig *types.Signature, par map[ast.Node]ast.Node,
	trim *ast.AssignStmt, high ast.Expr) bool {
	p := q.buffer.p
	if sig.Params().Len() != 4 || len(d.Body.List) < 5 || !q.one(d.Body.List[2], sig.Recv()) {
		return false
	}
	args, indexing := sig.Params().At(1), sig.Params().At(3)
	var loop *ast.ForStmt
	for n := par[trim]; n != nil; n = par[n] {
		if f, _ := n.(*ast.ForStmt); f != nil {
			if loop != nil {
				return false
			}
			loop = f
		}
	}
	if loop == nil || loop.Body == nil || len(loop.Body.List) != 5 {
		return false
	}
	i := nativeVMEntryDescendingIndex(p, loop, args)
	if i == nil || !types.Identical(indexing.Type(), types.Typ[types.Int]) {
		return false
	}
	for _, object := range []*types.Var{i, indexing} {
		if !q.stableLocal(loop.Body, object) {
			return false
		}
	}
	pcBind := nativeVMF64Assignment(loop.Body.List[0], token.DEFINE, 1, 1)
	if pcBind == nil {
		return false
	}
	pc := ordinaryKeysDefined(p.Info, pcBind.Lhs[0])
	up, _ := ast.Unparen(pcBind.Rhs[0]).(*ast.BinaryExpr)
	if pc == nil || up == nil || up.Op != token.ADD || !q.length(up.X, sig.Recv()) ||
		!nativeVMEntryInt(p, up.Y, 1) || !q.stableLocal(loop.Body, pc) {
		return false
	}

	r, _ := ast.Unparen(high).(*ast.BinaryExpr)
	if r == nil {
		return false
	}
	if r.Op == token.SUB {
		// Exactly once for the unchanged descending argument index. At
		// entry this function already appended the original opstore.
		g, _ := loop.Body.List[4].(*ast.IfStmt)
		if g == nil || g.Body == nil || len(g.Body.List) != 1 || !q.length(r.X, sig.Recv()) ||
			!nativeVMEntryInt(p, r.Y, 1) {
			return false
		}
		test, _ := ast.Unparen(g.Cond).(*ast.BinaryExpr)
		sub, _ := g.Body.List[0].(*ast.IfStmt)
		return test != nil && test.Op == token.EQL && nativeVMWireStackRef(p, test.X, i) &&
			nativeVMWireStackRef(p, test.Y, indexing) &&
			sub != nil && sub.Body != nil && len(sub.Body.List) == 2 && sub.Body.List[1] == trim
	}
	var arm *ast.CaseClause
	for n := par[trim]; n != nil && n != loop; n = par[n] {
		if a, _ := n.(*ast.CaseClause); a != nil {
			arm = a
			break
		}
	}
	if r.Op != token.ADD || arm == nil || len(arm.List) != 1 || len(arm.Body) < 2 {
		return false
	}
	block, _ := par[arm].(*ast.BlockStmt)
	if block == nil {
		return false
	}
	sw, _ := par[block].(*ast.SwitchStmt)
	if sw == nil || sw.Tag == nil || sw.Init != nil {
		return false
	}
	diff, _ := ast.Unparen(sw.Tag).(*ast.BinaryExpr)
	if diff == nil || diff.Op != token.SUB || !q.length(diff.X, sig.Recv()) || !nativeVMWireStackRef(p, diff.Y, pc) {
		return false
	}
	jBind := nativeVMF64Assignment(arm.Body[0], token.DEFINE, 1, 1)
	if jBind == nil {
		return false
	}
	j := ordinaryKeysDefined(p.Info, jBind.Lhs[0])
	offset, _ := ast.Unparen(jBind.Rhs[0]).(*ast.BinaryExpr)
	if j == nil || offset == nil || offset.Op != token.SUB || !q.length(offset.X, sig.Recv()) ||
		!nativeVMWireStackRef(p, r.X, j) || !q.stableLocal(arm, j) {
		return false
	}
	// In both arms j = length at the switch - (case + 1), i.e.
	// the original iteration floor. Before trim no header mutation
	// or source call may shift that equality. Word only stores are
	// permitted in these exact prefixes.
	switch {
	case nativeVMEntryInt(p, arm.List[0], 2):
		return nativeVMEntryInt(p, offset.Y, 3) && nativeVMEntryInt(p, r.Y, 1) &&
			len(arm.Body) >= 3 && arm.Body[2] == trim && q.directWordStore(arm.Body[1], sig.Recv())
	case nativeVMEntryInt(p, arm.List[0], 3):
		g, _ := arm.Body[1].(*ast.IfStmt)
		if g == nil || g.Init != nil || g.Body == nil {
			return false
		}
		tmpl, _ := g.Else.(*ast.BlockStmt)
		cond, _ := ast.Unparen(g.Cond).(*ast.BinaryExpr)
		if cond == nil || cond.Op != token.EQL || tmpl == nil || len(g.Body.List) != 2 ||
			len(tmpl.List) != 3 || !nativeVMEntryInt(p, offset.Y, 4) {
			return false
		}
		field, _ := ast.Unparen(cond.X).(*ast.SelectorExpr)
		if field == nil || p.Info.Uses[field.Sel] != q.buffer.root.words.discriminant {
			return false
		}
		at, _ := ast.Unparen(field.X).(*ast.IndexExpr)
		if at == nil || nativeVMEntryDirectField(p, at.X, sig.Recv()) != q.buffer.compilerVec {
			return false
		}
		return g.Body.List[1] == trim && nativeVMEntryInt(p, r.Y, 1) && q.directWordStore(g.Body.List[0], sig.Recv()) ||
			tmpl.List[2] == trim && nativeVMEntryInt(p, r.Y, 2) &&
				q.directWordStore(tmpl.List[0], sig.Recv()) && q.directWordStore(tmpl.List[1], sig.Recv())
	}
	return false
}

func (q *nativeVMCodePrefix) directWordStore(x ast.Stmt, recv *types.Var) bool {
	p := q.buffer.p
	a := nativeVMF64Assignment(x, token.ASSIGN, 1, 1)
	if a == nil {
		return false
	}
	at, _ := ast.Unparen(a.Lhs[0]).(*ast.IndexExpr)
	if at == nil || nativeVMEntryDirectField(p, at.X, recv) != q.buffer.compilerVec {
		return false
	}
	for n := range ast.Preorder(a) {
		// The sole original word-constant constructors and copies have
		// no calls. Do not allow another c.compile or header replacement
		// under an expression just because its final store is a word.
		if _, call := n.(*ast.CallExpr); call {
			return false
		}
	}
	return true
}

func (q *nativeVMCodePrefix) stableLocal(body ast.Node, v *types.Var) bool {
	p := q.buffer.p
	for n := range ast.Preorder(body) {
		switch x := n.(type) {
		case *ast.AssignStmt:
			for _, dest := range x.Lhs {
				if nativeVMWireStackRef(p, dest, v) {
					return false
				}
			}
		case *ast.IncDecStmt:
			if nativeVMWireStackRef(p, x.X, v) {
				return false
			}
		case *ast.UnaryExpr:
			if x.Op == token.AND && nativeVMWireStackRef(p, x.X, v) {
				return false
			}
		case *ast.RangeStmt:
			if x.Tok == token.ASSIGN && (nativeVMWireStackRef(p, x.Key, v) || nativeVMWireStackRef(p, x.Value, v)) {
				return false
			}
		}
	}
	return true
}

// In addition to the common caller-prefix property, a deferred patch
// cannot survive an unproved trim in its own creation frame. A trim in
// an earlier top-level statement has no backward route to a newer slot.
func (q *nativeVMCodePrefix) noSubsequentTrim(p *Package, owner *types.Func, at *ast.DeferStmt) bool {
	if q == nil || q.buffer == nil || p != q.buffer.p || owner == nil || at == nil || len(q.slices) != 7 {
		return false
	}
	d := logicalDecl(p, owner)
	if d == nil || d.Body == nil {
		return false
	}
	par := parentNodes(d.Body)
	if par[at] == nil {
		return false
	}
	for n := range ast.Preorder(d.Body) {
		if b, ok := n.(*ast.BranchStmt); ok && b.Tok == token.GOTO {
			return false
		}
	}
	direct := func(n ast.Node) ast.Node {
		for par[n] != nil && par[n] != d.Body {
			n = par[n]
		}
		if par[n] == d.Body {
			return n
		}
		return nil
	}
	for trim, in := range q.slices {
		if in != d {
			continue
		}
		a, b := direct(trim), direct(at)
		if a == nil || b == nil || a == b || a.End() >= b.Pos() {
			return false
		}
	}
	return true
}
