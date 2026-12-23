package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

type nativeVMMutablePatchSlot struct {
	decl   *ast.DeclStmt
	object *types.Var
	set    *ast.AssignStmt
	value  ast.Expr
	word   *ast.Ident
	late   nativeVMDeferredCodePatch
}

// In the original pattern alternatives the outer pc belongs to the
// entire invocation but the inner pcc belongs to the individual
// iteration. Capturing their current i64 at registration would be wrong
// on both normal and early-error exits.
type nativeVMMutableCodePatches struct {
	prefix *nativeVMCodePrefix
	slots  [2]nativeVMMutablePatchSlot
}

func prepareNativeVMMutableCodePatches(prefix *nativeVMCodePrefix, bind *types.Func,
	fork, jump *types.Const) *nativeVMMutableCodePatches {
	if prefix == nil || prefix.buffer == nil || prefix.buffer.root == nil || bind == nil ||
		fork == nil || jump == nil || fork == jump {
		return nil
	}
	root, p := prefix.buffer.root, prefix.buffer.p
	if p == nil || p.Info == nil || bind.Pkg() != p.Type || fork.Pkg() != p.Type || jump.Pkg() != p.Type ||
		!types.Identical(fork.Type(), root.words.discriminant.Type()) || !types.Identical(jump.Type(), fork.Type()) {
		return nil
	}
	decl := logicalDecl(p, bind)
	sig, _ := bind.Type().(*types.Signature)
	if decl == nil || decl.Body == nil || sig == nil || sig.Recv() == nil ||
		!types.Identical(sig.Recv().Type(), root.owner.Type()) ||
		!nativeCompilerHeaderStableReceiver(p, decl.Body, sig.Recv()) {
		return nil
	}
	recv := sig.Recv()
	parents := parentNodes(decl.Body)
	out := &nativeVMMutableCodePatches{prefix: prefix}
	for node := range ast.Preorder(decl.Body) {
		d, _ := node.(*ast.DeferStmt)
		if d == nil || d.Call == nil || d.Call.Ellipsis.IsValid() || len(d.Call.Args) != 0 {
			continue
		}
		makeFn, sel, fn := ordinaryNormalizeBoundCall(p, d.Call.Fun)
		if fn != root.lazy {
			continue
		}
		if makeFn == nil || sel == nil || len(makeFn.Args) != 1 || makeFn.Ellipsis.IsValid() ||
			!nativeVMWireStackRef(p, sel.X, recv) || !prefix.noSubsequentTrim(p, bind, d) {
			return nil
		}
		f, _ := ast.Unparen(makeFn.Args[0]).(*ast.FuncLit)
		if f == nil || f.Body == nil || len(f.Body.List) != 1 ||
			!nativeVMRootScopeFnType(p.Info.TypeOf(f), types.NewPointer(root.words.owner)) {
			return nil
		}
		var hit bool
		value := nativeVMWireStackReturn(f.Body.List[0])
		for i, tag := range []*types.Const{jump, fork} {
			_, arg := nativeVMRootScopeInstruction(p, value, root.words, tag)
			if arg == nil {
				continue
			}
			word, _ := ast.Unparen(arg).(*ast.Ident)
			if word == nil {
				return nil
			}
			v := ordinaryIteratorVariable(p.Info, word)
			if v == nil || !types.Identical(v.Type(), types.Typ[types.Int]) || out.slots[i].word != nil {
				return nil
			}
			out.slots[i] = nativeVMMutablePatchSlot{object: v, word: word,
				late: nativeVMDeferredCodePatch{stmt: d, decl: decl, owner: bind, receiver: recv,
					value: value, captures: []*types.Var{recv, v}}}
			hit = true
		}
		if !hit {
			return nil
		}
	}
	for i := range out.slots {
		if out.slots[i].word == nil || !out.sealSlot(&out.slots[i], decl.Body, parents, recv) {
			return nil
		}
	}
	outer, inner := &out.slots[0], &out.slots[1]
	// Verify that the inner declaration is newly instantiated by each
	// iteration while the outer declaration is shared across iterations.
	// The only original reads stay in their two deferred word constructors.
	block, _ := closedCallableParent(parents, inner.decl).(*ast.BlockStmt)
	if block == nil {
		return nil
	}
	r, _ := closedCallableParent(parents, block).(*ast.RangeStmt)
	if r == nil || r.Body != block || closedCallableParent(parents, outer.decl) != decl.Body ||
		closedCallableParent(parents, r) != decl.Body ||
		outer.decl.End() >= r.Pos() || outer.set.Pos() <= r.End() ||
		inner.decl.Pos() >= inner.late.stmt.Pos() || inner.set.Pos() <= inner.late.stmt.End() ||
		inner.set.End() > r.End() ||
		outer.late.stmt.Pos() < r.Pos() || outer.late.stmt.End() > r.End() ||
		inner.late.stmt.Pos() < r.Pos() || inner.late.stmt.End() > r.End() {
		return nil
	}
	return out
}

func (q *nativeVMMutableCodePatches) sealSlot(slot *nativeVMMutablePatchSlot, body *ast.BlockStmt,
	par map[ast.Node]ast.Node, recv *types.Var) bool {
	p := q.prefix.buffer.p
	count := 0
	for n := range ast.Preorder(body) {
		id, _ := n.(*ast.Ident)
		if id == nil {
			continue
		}
		if p.Info.Defs[id] == slot.object {
			v, _ := closedCallableParent(par, id).(*ast.ValueSpec)
			if v == nil {
				return false
			}
			g, _ := closedCallableParent(par, v).(*ast.GenDecl)
			if g == nil {
				return false
			}
			d, _ := closedCallableParent(par, g).(*ast.DeclStmt)
			if d == nil || g.Tok != token.VAR || len(g.Specs) != 1 || len(v.Names) != 1 ||
				len(v.Values) != 0 || !types.Identical(p.Info.TypeOf(v.Type), types.Typ[types.Int]) {
				return false
			}
			slot.decl = d
		}
		if p.Info.Uses[id] != slot.object {
			continue
		}
		count++
		if id == slot.word {
			continue
		}
		a, _ := closedCallableParent(par, id).(*ast.AssignStmt)
		if slot.set != nil || a == nil || a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 ||
			ast.Unparen(a.Lhs[0]) != id || !q.prefix.length(a.Rhs[0], recv) {
			return false
		}
		slot.set, slot.value = a, a.Rhs[0]
	}
	return count == 2 && slot.decl != nil && slot.set != nil
}

func (q *nativeVMMutableCodePatches) ownsSlot(p *Package, expr ast.Expr) *nativeVMMutablePatchSlot {
	if q == nil || q.prefix == nil || q.prefix.buffer.p != p || expr == nil {
		return nil
	}
	for i := range q.slots {
		s := &q.slots[i]
		if ast.Unparen(expr) == s.word {
			return s
		}
	}
	return nil
}

func (q *nativeVMMutableCodePatches) forPatch(d *ast.DeferStmt) *nativeVMMutablePatchSlot {
	if q != nil {
		for i := range q.slots {
			if q.slots[i].late.stmt == d {
				return &q.slots[i]
			}
		}
	}
	return nil
}

func (q *nativeVMMutableCodePatches) emitSlot(e Emitter, node ast.Stmt) string {
	if q == nil || q.prefix.buffer.p != e.p || e.test || e.genericName != "" {
		return ""
	}
	for _, s := range q.slots {
		if e.slots[s.object] || !e.c.staticDeferFrames[s.late.decl].own[s.late.stmt] {
			continue
		}
		n := e.object(s.object, s.object.Name())
		switch node {
		case s.decl:
			return "let " + n + " = std::rc::Rc::new(std::cell::Cell::new(0_i64));\n"
		case s.set:
			return n + ".set(" + e.eval(s.value, types.Typ[types.Int]) + ");\n"
		}
	}
	return ""
}
