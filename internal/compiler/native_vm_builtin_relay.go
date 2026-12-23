package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

type nativeVMBuiltinRelay struct {
	prefix  *nativeVMCodePrefix
	fn      *types.Func
	owner   *types.Var
	label   *types.Var
	arity   *types.Var
	reserve *ast.AssignStmt
	first   ast.Stmt
	builtin *types.Var
	funcs   *types.Var
	entry   ast.Expr
	value   ast.Expr
	tail    *ast.ExprStmt
	calls   map[*ast.DeferStmt]nativeVMBuiltinRelayUse
}

type nativeVMBuiltinRelayUse struct {
	decl  *ast.FuncDecl
	fn    *types.Func
	recv  *types.Var
	call  *ast.CallExpr
}

// The original appendBuiltin is different from a local named patch:
// it returns one closed relay which fills the same slot and then runs
// actual end-of-builtin code-info cleanup. All consumers immediately
// defer the returned callback. Never turn this into a direct fill.
func prepareNativeVMBuiltinRelay(prefix *nativeVMCodePrefix, makeBuiltin *types.Func,
	jump *types.Const) *nativeVMBuiltinRelay {
	if prefix == nil || prefix.buffer == nil || prefix.buffer.root == nil || makeBuiltin == nil || jump == nil {
		return nil
	}
	p, root := prefix.buffer.p, prefix.buffer.root
	if p == nil || p.Info == nil || makeBuiltin.Pkg() != p.Type || makeBuiltin.Exported() ||
		jump.Pkg() != p.Type || !types.Identical(jump.Type(), root.words.discriminant.Type()) {
		return nil
	}
	decl := logicalDecl(p, makeBuiltin)
	sig, _ := makeBuiltin.Type().(*types.Signature)
	if decl == nil || decl.Body == nil || len(decl.Body.List) != 4 ||
		sig == nil || sig.Recv() == nil || !types.Identical(sig.Recv().Type(), root.owner.Type()) ||
		sig.Variadic() || sig.Params().Len() != 2 || sig.Results().Len() != 1 ||
		!nativeVMRootScopeFnType(sig.Results().At(0).Type(), nil) {
		return nil
	}
	c, label, arity := sig.Recv(), sig.Params().At(0), sig.Params().At(1)
	if !types.Identical(label.Type(), types.Typ[types.String]) || !types.Identical(arity.Type(), types.Typ[types.Int]) ||
		!nativeCompilerHeaderStableReceiver(p, decl.Body, c) || !nativeCompilerHeaderStableReceiver(p, decl.Body, label) {
		return nil
	}
	b := decl.Body.List
	bind := nativeVMF64Assignment(b[0], token.DEFINE, 1, 1)
	first, _ := b[1].(*ast.ExprStmt)
	add := nativeVMF64Assignment(b[2], token.ASSIGN, 1, 1)
	late, _ := nativeVMWireStackReturn(b[3]).(*ast.FuncLit)
	if bind == nil || first == nil || add == nil || late == nil || late.Body == nil ||
		len(late.Body.List) != 2 || !nativeVMRootScopeFnType(p.Info.TypeOf(late), nil) {
		return nil
	}
	m, sel, lazy := ordinaryNormalizeBoundCall(p, bind.Rhs[0])
	patch := ordinaryKeysDefined(p.Info, bind.Lhs[0])
	if m == nil || sel == nil || lazy != root.lazy || len(m.Args) != 1 || m.Ellipsis.IsValid() ||
		!nativeVMWireStackRef(p, sel.X, c) || patch == nil || !nativeVMRootScopeFnType(patch.Type(), nil) {
		return nil
	}
	leaf, _ := ast.Unparen(m.Args[0]).(*ast.FuncLit)
	if leaf == nil || leaf.Body == nil || len(leaf.Body.List) != 1 ||
		!nativeVMRootScopeFnType(p.Info.TypeOf(leaf), types.NewPointer(root.words.owner)) {
		return nil
	}
	value := nativeVMWireStackReturn(leaf.Body.List[0])
	if _, n := nativeVMRootScopeInstruction(p, value, root.words, jump); n == nil || !prefix.length(n, c) {
		return nil
	}
	apply, _ := late.Body.List[0].(*ast.ExprStmt)
	info, _ := late.Body.List[1].(*ast.ExprStmt)
	if apply == nil || info == nil {
		return nil
	}
	call, _ := ast.Unparen(apply.X).(*ast.CallExpr)
	if call == nil || len(call.Args) != 0 || call.Ellipsis.IsValid() ||
		!nativeVMWireStackRef(p, call.Fun, patch) || !nativeCLIArgSingleUse(p, decl.Body, patch, call.Fun) {
		return nil
	}
	early, eSel, infoFn := ordinaryNormalizeBoundCall(p, first.X)
	end, lSel, endFn := ordinaryNormalizeBoundCall(p, info.X)
	if early == nil || eSel == nil || infoFn == nil || end == nil || lSel == nil || infoFn != endFn ||
		len(early.Args) != 1 || len(end.Args) != 1 || early.Ellipsis.IsValid() || end.Ellipsis.IsValid() ||
		!nativeVMWireStackRef(p, eSel.X, c) || !nativeVMWireStackRef(p, lSel.X, c) ||
		!nativeVMWireStackRef(p, early.Args[0], label) {
		return nil
	}
	text, _ := ast.Unparen(end.Args[0]).(*ast.BinaryExpr)
	if text == nil || text.Op != token.ADD || !nativeVMWireStackRef(p, text.Y, label) ||
		p.Info.Types[text.X].Value == nil {
		return nil
	}
	// The middle statement must be the real builtin-scope entry append:
	// the current pc is measured *after* the nil reservation.
	h, _ := ast.Unparen(add.Lhs[0]).(*ast.SelectorExpr)
	entry := nativeCLIArgBuiltin(p, add.Rhs[0], "append", 2)
	if h == nil || entry == nil || !nativeVMDepthSameField(p, h, entry.Args[0]) {
		return nil
	}
	builtin := nativeVMEntryDirectField(p, h.X, c)
	funcs, _ := p.Info.Uses[h.Sel].(*types.Var)
	if builtin == nil || funcs == nil || !types.Identical(builtin.Type(), root.scope.Type()) {
		return nil
	}
	newInfo, _ := ast.Unparen(entry.Args[1]).(*ast.UnaryExpr)
	if newInfo == nil || newInfo.Op != token.AND {
		return nil
	}
	slice, _ := types.Unalias(funcs.Type()).(*types.Slice)
	t := p.Info.TypeOf(newInfo)
	if t == nil {
		return nil
	}
	ptr, _ := types.Unalias(t).(*types.Pointer)
	if slice == nil || ptr == nil || !types.Identical(slice.Elem(), ptr) {
		return nil
	}
	record, _ := ast.Unparen(newInfo.X).(*ast.CompositeLit)
	if record == nil || len(record.Elts) != 3 || !nativeVMWireStackRef(p, record.Elts[0], label) ||
		!prefix.length(record.Elts[1], c) || !nativeVMWireStackRef(p, record.Elts[2], arity) {
		return nil
	}
	q := &nativeVMBuiltinRelay{prefix: prefix, fn: makeBuiltin, owner: c, label: label, arity: arity,
		reserve: bind, first: first, builtin: builtin, funcs: funcs, entry: newInfo, value: value, tail: info,
		calls: make(map[*ast.DeferStmt]nativeVMBuiltinRelayUse)}
	if !q.traceDeferred() {
		return nil
	}
	return q
}

func (q *nativeVMBuiltinRelay) traceDeferred() bool {
	p := q.prefix.buffer.p
	for _, f := range p.Files {
		par := parentNodes(f)
		for n := range ast.Preorder(f) {
			id, _ := n.(*ast.Ident)
			if id == nil || p.Info.Uses[id] != q.fn {
				continue
			}
			s, _ := closedCallableParent(par, id).(*ast.SelectorExpr)
			if s == nil || s.Sel != id {
				return false
			}
			c, _ := closedCallableParent(par, s).(*ast.CallExpr)
			d := ordinaryIteratorEnclosingDecl(par, s)
			if c == nil || d == nil || d.Body == nil {
				return false
			}
			u, sel, fn := ordinaryNormalizeBoundCall(p, c)
			owner, _ := p.Info.Defs[d.Name].(*types.Func)
			if u != c || sel != s || fn != q.fn || owner == nil || len(c.Args) != 2 || c.Ellipsis.IsValid() {
				return false
			}
			sig, _ := owner.Type().(*types.Signature)
			cleanup, _ := closedCallableParent(par, c).(*ast.CallExpr)
			if sig == nil || sig.Recv() == nil || cleanup == nil || len(cleanup.Args) != 0 ||
				cleanup.Ellipsis.IsValid() || ast.Unparen(cleanup.Fun) != c || !nativeVMWireStackRef(p, sel.X, sig.Recv()) {
				return false
			}
			st, _ := closedCallableParent(par, cleanup).(*ast.DeferStmt)
			if st == nil || st.Call != cleanup || !q.prefix.noSubsequentTrim(p, owner, st) {
				return false
			}
			q.calls[st] = nativeVMBuiltinRelayUse{d, owner, sig.Recv(), c}
		}
	}
	return len(q.calls) != 0
}

func (q *nativeVMBuiltinRelay) factory(e Emitter, f *types.Func) (string, string) {
	if q == nil || f == nil || f != q.fn || e.p != q.prefix.buffer.p || e.test || e.genericName != "" ||
		e.slots[q.owner] || e.slots[q.label] || e.ptrElem(q.owner.Type()) == nil {
		return "", ""
	}
	field := name(q.prefix.buffer.compilerVec.Name())
	temp := nativeVMCodeSlotTemp(q.reserve)
	recv, text := e.object(q.owner, q.owner.Name()), e.object(q.label, q.label.Name())
	e.c.usesPtr, e.c.usesSlice = true, true
	entry := e.eval(q.entry, e.p.Info.TypeOf(q.entry))
	builtin, funcs := name(q.builtin.Name()), name(q.funcs.Name())
	add := "{ let _g_scope = " + recv + ".with(|c| c." + builtin + ".clone()); " +
		"let _g_hdr = _g_scope.with(|s| s." + funcs + ".clone()); let _g_entry = " + entry +
		"; let _g_new = _g_hdr.append_values(vec![_g_entry], 8, true); " +
		"_g_scope.with_mut(|s| s." + funcs + " = _g_new); }\n"
	body := nativeVMReserveCodeSlot(temp, recv, field) + e.stmt(q.first, nil) + add +
		"let " + recv + " = " + recv + ".clone();\nlet " + text + " = " + text + ".clone();\n"
	instr := e.eval(q.value, e.p.Info.TypeOf(q.value))
	body += "Box::new(move || {\n" + nativeVMFinishCodeSlot(temp, instr, field) + e.stmt(q.tail, nil) + "})\n"
	return "Box<dyn FnOnce()>", body
}

func (q *nativeVMBuiltinRelay) stmt(e Emitter, d *ast.DeferStmt) string {
	if q == nil || e.p != q.prefix.buffer.p || e.test || e.genericName != "" || !e.staticDefers {
		return ""
	}
	use, ok := q.calls[d]
	if !ok || !e.c.staticDeferFrames[use.decl].own[d] || e.slots[use.recv] {
		return ""
	}
	elem := e.ptrElem(use.recv.Type())
	if elem == nil {
		return ""
	}
	fn := e.receiverType(elem, use.call.Fun) + "::" + e.c.readableName(q.fn, q.fn.Name())
	recv := e.object(use.recv, use.recv.Name()) + ".clone()"
	label := e.eval(use.call.Args[0], types.Typ[types.String])
	arity := e.eval(use.call.Args[1], types.Typ[types.Int])
	return "{ let _g_apply = " + fn + "(" + recv + ", " + label + ", " + arity + "); _g_defers.push(_g_apply); }\n"
}
