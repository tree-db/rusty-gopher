package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

type nativeVMNamedCodePatch struct {
	receiver *types.Var
	decl     *ast.AssignStmt
	apply    *ast.ExprStmt
	value    ast.Expr
}

// The original immediate-use named lazy patches reserve a typed nil
// before child compilation, and read the current Code length only when
// the original local is called. Deferred and variable-capturing patches
// still require their own independently checked live defer/capture role.
type nativeVMNamedCodePatches struct {
	buffer *nativeVMCodeBuffer
	begin  map[*ast.AssignStmt]nativeVMNamedCodePatch
	end    map[*ast.ExprStmt]nativeVMNamedCodePatch
}

func prepareNativeVMNamedCodePatches(buf *nativeVMCodeBuffer, tags ...*types.Const) *nativeVMNamedCodePatches {
	if buf == nil || buf.root == nil || buf.p == nil || buf.p.Info == nil || len(tags) == 0 {
		return nil
	}
	p, words := buf.p, buf.root.words
	ready := make(map[*types.Const]bool, len(tags))
	for _, t := range tags {
		if t == nil || t.Pkg() != p.Type || ready[t] || !types.Identical(t.Type(), words.discriminant.Type()) {
			return nil
		}
		ready[t] = true
	}
	q := &nativeVMNamedCodePatches{buf, map[*ast.AssignStmt]nativeVMNamedCodePatch{}, map[*ast.ExprStmt]nativeVMNamedCodePatch{}}
	for _, f := range p.Files {
		for _, decl := range f.Decls {
			d, _ := decl.(*ast.FuncDecl)
			if d == nil || d.Body == nil || d.Recv == nil {
				continue
			}
			fn, _ := p.Info.Defs[d.Name].(*types.Func)
			if fn == nil {
				continue
			}
			sig, _ := fn.Type().(*types.Signature)
			if sig == nil || sig.Recv() == nil || !types.Identical(sig.Recv().Type(), buf.root.owner.Type()) ||
				!nativeCompilerHeaderStableReceiver(p, d.Body, sig.Recv()) {
				continue
			}
			// Same lexical block means a syntactic once-use is also a
			// once-use per reservation, even in an ordinary Go loop. Do
			// not silently accept a GOTO that could cross that boundary.
			unsafe := false
			for n := range ast.Preorder(d.Body) {
				if b, ok := n.(*ast.BranchStmt); ok && b.Tok == token.GOTO {
					unsafe = true
					break
				}
			}
			if unsafe {
				continue
			}
			par := parentNodes(d.Body)
			for n := range ast.Preorder(d.Body) {
				assign, _ := n.(*ast.AssignStmt)
				if assign == nil {
					continue
				}
				bind := nativeVMF64Assignment(assign, token.DEFINE, 1, 1)
				if bind == nil || bind == buf.root.bind {
					continue
				}
				entry := q.prepareNamed(d.Body, par, bind, sig.Recv(), ready)
				if entry.apply == nil {
					continue
				}
				if _, repeated := q.end[entry.apply]; repeated {
					return nil
				}
				q.begin[bind], q.end[entry.apply] = entry, entry
			}
		}
	}
	if len(q.begin) == 0 || len(q.begin) != len(q.end) {
		return nil
	}
	return q
}

func (q *nativeVMNamedCodePatches) prepareNamed(body *ast.BlockStmt, par map[ast.Node]ast.Node,
	bind *ast.AssignStmt, recv *types.Var, tags map[*types.Const]bool) nativeVMNamedCodePatch {
	p, words := q.buffer.p, q.buffer.root.words
	call, s, selected := ordinaryNormalizeBoundCall(p, bind.Rhs[0])
	patch := ordinaryKeysDefined(p.Info, bind.Lhs[0])
	if call == nil || s == nil || selected != q.buffer.root.lazy || len(call.Args) != 1 || call.Ellipsis.IsValid() ||
		!nativeVMWireStackRef(p, s.X, recv) || patch == nil || !nativeVMRootScopeFnType(patch.Type(), nil) {
		return nativeVMNamedCodePatch{}
	}
	f, _ := ast.Unparen(call.Args[0]).(*ast.FuncLit)
	pointer := types.NewPointer(words.owner)
	if f == nil || f.Body == nil || len(f.Body.List) != 1 || !nativeVMRootScopeFnType(p.Info.TypeOf(f), pointer) {
		return nativeVMNamedCodePatch{}
	}
	v := nativeVMWireStackReturn(f.Body.List[0])
	var payload ast.Expr
	for t := range tags {
		lit, candidate := nativeVMRootScopeInstruction(p, v, words, t)
		if lit == nil {
			continue
		}
		if payload != nil {
			return nativeVMNamedCodePatch{}
		}
		payload = candidate
	}
	if payload == nil {
		return nativeVMNamedCodePatch{}
	}
	l := nativeCLIArgBuiltin(p, payload, "len", 1)
	if l == nil || nativeVMEntryDirectField(p, l.Args[0], recv) != q.buffer.compilerVec {
		return nativeVMNamedCodePatch{}
	}

	var apply *ast.ExprStmt
	for n := range ast.Preorder(body) {
		i, _ := n.(*ast.Ident)
		if i == nil || p.Info.Uses[i] != patch {
			continue
		}
		c, _ := closedCallableParent(par, i).(*ast.CallExpr)
		if apply != nil || c == nil || len(c.Args) != 0 || c.Ellipsis.IsValid() || ast.Unparen(c.Fun) != i {
			return nativeVMNamedCodePatch{}
		}
		stmt, _ := closedCallableParent(par, c).(*ast.ExprStmt)
		block, _ := closedCallableParent(par, bind).(*ast.BlockStmt)
		if stmt == nil || block == nil || closedCallableParent(par, stmt) != block || stmt.Pos() <= bind.End() {
			return nativeVMNamedCodePatch{}
		}
		apply = stmt
	}
	return nativeVMNamedCodePatch{recv, bind, apply, v}
}

func (q *nativeVMNamedCodePatches) stmt(e Emitter, node ast.Stmt) string {
	if q == nil || e.p != q.buffer.p || e.test || e.genericName != "" ||
		e.c.heapProfileName != heapMode || e.c.ordinaryWordRecords[e.p.Type] != q.buffer.root.words {
		return ""
	}
	var x nativeVMNamedCodePatch
	switch n := node.(type) {
	case *ast.AssignStmt:
		x = q.begin[n]
	case *ast.ExprStmt:
		x = q.end[n]
	}
	if x.receiver == nil || e.slots[x.receiver] || e.ptrElem(x.receiver.Type()) == nil {
		return ""
	}
	tmp := nativeVMCodeSlotTemp(x.decl)
	field := name(q.buffer.compilerVec.Name())
	e.c.usesSlice, e.c.usesPtr = true, true
	if node == x.decl {
		return nativeVMReserveCodeSlot(tmp, e.object(x.receiver, x.receiver.Name()), field)
	}
	return nativeVMFinishCodeSlot(tmp, e.eval(x.value, q.buffer.p.Info.TypeOf(x.value)), field)
}
