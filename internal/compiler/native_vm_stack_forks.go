package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// Pair the original two fork helpers with the stack that also receives
// the normalized entry values. Paths and scopes have separate stacks;
// this does not replace either of them or readonly diagnostic calls.
type nativeVMStackForks struct {
	values  *nativeVMValueRender
	save    *ast.CallExpr
	restore *ast.CallExpr
	saveEnv *types.Var
	takeEnv *types.Var
}

func prepareNativeVMStackForks(values *nativeVMValueRender, save, restore *types.Func) *nativeVMStackForks {
	if values == nil || values.family == nil || values.storage == nil || values.storage.stack == nil ||
		values.storage.wire == nil || values.family.wire != values.storage.wire || save == nil || restore == nil || save == restore {
		return nil
	}
	q := values.storage
	p := q.wire.pkg
	if p == nil || p.Info == nil || p.Type == nil || save.Pkg() != p.Type || restore.Pkg() != p.Type ||
		save.Exported() || restore.Exported() {
		return nil
	}
	a, b := logicalDecl(p, save), logicalDecl(p, restore)
	sig := save.Type().(*types.Signature)
	back := restore.Type().(*types.Signature)
	if a == nil || a.Body == nil || len(a.Body.List) != 6 ||
		b == nil || b.Body == nil || len(b.Body.List) != 7 ||
		sig.Recv() == nil || back.Recv() == nil || q.wire.env == nil ||
		!types.Identical(sig.Recv().Type(), q.wire.env.Type()) ||
		!types.Identical(back.Recv().Type(), sig.Recv().Type()) ||
		sig.Variadic() || back.Variadic() || sig.Params().Len() != 1 ||
		!types.Identical(sig.Params().At(0).Type(), types.Typ[types.Int]) || sig.Results().Len() != 0 ||
		back.Params().Len() != 0 || back.Results().Len() != 1 ||
		!types.Identical(back.Results().At(0).Type(), types.Typ[types.Int]) {
		return nil
	}
	out, outLocal := nativeVMStackForkLocal(p, a.Body.List[0])
	in, inLocal := nativeVMStackForkLocal(p, b.Body.List[0])
	if out == nil || in == nil || !types.Identical(outLocal.Type(), inLocal.Type()) {
		return nil
	}
	rec, _ := ast.Unparen(out.Rhs[0]).(*ast.CompositeLit)
	slot, _ := ast.Unparen(in.Rhs[0]).(*ast.IndexExpr)
	if rec == nil || slot == nil || !types.Identical(p.Info.TypeOf(rec), outLocal.Type()) {
		return nil
	}
	forks := nativeVMEntryDirectField(p, slot.X, back.Recv())
	if forks == nil {
		return nil
	}
	seq, _ := types.Unalias(forks.Type()).(*types.Slice)
	publish := nativeVMF64Assignment(a.Body.List[4], token.ASSIGN, 1, 1)
	if seq == nil || !types.Identical(seq.Elem(), outLocal.Type()) || publish == nil ||
		nativeVMEntryDirectField(p, publish.Lhs[0], sig.Recv()) != forks {
		return nil
	}
	add := values.family.builtin(publish.Rhs[0], "append", 2)
	if add == nil || nativeVMEntryDirectField(p, add.Args[0], sig.Recv()) != forks ||
		!nativeVMWireStackRef(p, add.Args[1], outLocal) {
		return nil
	}
	minus, _ := ast.Unparen(slot.Index).(*ast.BinaryExpr)
	if minus == nil || minus.Op != token.SUB || !nativeVMEntryInt(p, minus.Y, 1) {
		return nil
	}
	size := values.family.builtin(minus.X, "len", 1)
	if size == nil || nativeVMEntryDirectField(p, size.Args[0], back.Recv()) != forks {
		return nil
	}

	put := nativeVMF64Assignment(a.Body.List[1], token.ASSIGN, 2, 1)
	get, _ := b.Body.List[3].(*ast.ExprStmt)
	if put == nil || get == nil {
		return nil
	}
	saved, _ := ast.Unparen(put.Rhs[0]).(*ast.CallExpr)
	taken, _ := ast.Unparen(get.X).(*ast.CallExpr)
	if !nativeVMStackForkReceiver(q, saved, sig.Recv(), "save", 0) ||
		!nativeVMStackForkReceiver(q, taken, back.Recv(), "restore", 2) {
		return nil
	}
	idx := nativeVMEntryDirectField(p, put.Lhs[0], outLocal)
	limit := nativeVMEntryDirectField(p, put.Lhs[1], outLocal)
	if idx == nil || limit == nil || idx == limit ||
		!types.Identical(idx.Type(), types.Typ[types.Int]) || !types.Identical(limit.Type(), types.Typ[types.Int]) ||
		idx != nativeVMEntryDirectField(p, taken.Args[0], inLocal) ||
		limit != nativeVMEntryDirectField(p, taken.Args[1], inLocal) {
		return nil
	}
	if !nativeVMStackForkRefs(p, a.Body, outLocal, add.Args[1], idx, limit, put.Lhs) ||
		!nativeVMStackForkRefs(p, b.Body, inLocal, nil, idx, limit, taken.Args) {
		return nil
	}
	return &nativeVMStackForks{values, saved, taken, sig.Recv(), back.Recv()}
}

// Reject copies/rebinding of the fork record, an address of a field, or
// another read/write of the actual stack pair. Other signed fork fields
// still use the original Go direct assignment/read.
func nativeVMStackForkRefs(p *Package, body *ast.BlockStmt, local *types.Var, escape ast.Expr,
	index, limit *types.Var, pair []ast.Expr) bool {
	parents := parentNodes(body)
	for node := range ast.Preorder(body) {
		id, _ := node.(*ast.Ident)
		if id == nil || p.Info.Uses[id] != local || escape != nil && ast.Unparen(escape) == id {
			continue
		}
		sel, _ := closedCallableParent(parents, id).(*ast.SelectorExpr)
		if sel == nil {
			return false
		}
		field := nativeVMEntryDirectField(p, sel, local)
		if field == nil || !types.Identical(field.Type(), types.Typ[types.Int]) {
			return false
		}
		if _, un := closedCallableParent(parents, sel).(*ast.UnaryExpr); un {
			return false
		}
		if (field == index || field == limit) &&
			sel != ast.Unparen(pair[0]) && sel != ast.Unparen(pair[1]) {
			return false
		}
	}
	return true
}

func nativeVMStackForkLocal(p *Package, stmt ast.Stmt) (*ast.AssignStmt, *types.Var) {
	a := nativeVMF64Assignment(stmt, token.DEFINE, 1, 1)
	if a == nil {
		return nil, nil
	}
	v := ordinaryKeysDefined(p.Info, a.Lhs[0])
	if v == nil {
		return nil, nil
	}
	return a, v
}

func nativeVMStackForkReceiver(q *nativeVMWireStorage, call *ast.CallExpr, env *types.Var, method string, arity int) bool {
	if call == nil || len(call.Args) != arity || call.Ellipsis.IsValid() ||
		q.stack.methods[q.stackCalls[call]] != method {
		return false
	}
	sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	return sel != nil && nativeVMEntryDirectField(q.wire.pkg, sel.X, env) == q.stackField
}

// Shared actual emitter. File mapping is unchanged: the Go struct,
// constructor and fork bodies are emitted in place, with only these exact
// typed expression/field substitutions. Original Path and Scope storage
// cannot enter this private Data/Address/Iterator/Tail cell carrier.
type nativeVMStackEmitter struct {
	forks *nativeVMStackForks
	entry *nativeVMEntryPushReady
	calls *ordinaryVMCallEmission
}

func prepareNativeVMStackEmitter(forks *nativeVMStackForks, entry *nativeVMEntryPushReady,
	calls *ordinaryVMCallEmission) *nativeVMStackEmitter {
	if forks == nil || forks.values == nil || forks.values.storage == nil || forks.values.storage.wire == nil ||
		entry == nil || entry.owner == nil || entry.owner.source == nil ||
		entry.owner.values != forks.values || calls == nil ||
		calls.proof == nil || calls.proof != forks.values.storage.wire.packet ||
		calls.proof.pkg != entry.owner.source.p || len(calls.providers) != len(calls.proof.literals) {
		return nil
	}
	return &nativeVMStackEmitter{forks, entry, calls}
}

func (q *nativeVMStackEmitter) active(c *Compiler) bool {
	if q == nil || c == nil || c != q.entry.c || c.closedPackageInit != q.entry.init {
		return false
	}
	p := q.entry.owner.source.p
	return c.hasOrdinaryAnyDataRole(p) && c.ordinaryVMCalls[p.Type] == q.calls &&
		c.ordinaryAnyScratch[p.Type] == q.forks.values.storage.wire.scratch &&
		c.ordinaryRetainedOptions[p.Type] == q.entry.io.retained && c.liveLogicalInput == q.entry.io.decoder
}

func (q *nativeVMStackEmitter) field(e Emitter, decl *ast.Field) string {
	if !q.active(e.c) || e.p != q.entry.owner.source.p || e.test || e.genericName != "" ||
		decl == nil || len(decl.Names) != 1 {
		return ""
	}
	field, _ := e.p.Info.Defs[decl.Names[0]].(*types.Var)
	code := q.forks.values.storage.fieldTypes(e.p, field)
	if code != "" {
		e.c.usesPtr, e.c.usesSlice = true, true
	}
	return code
}

func (q *nativeVMStackEmitter) expr(e Emitter, call *ast.CallExpr) string {
	if !q.active(e.c) || e.p != q.entry.owner.source.p || e.test || e.genericName != "" || call == nil {
		return ""
	}
	s := q.forks.values.storage
	if code := s.allocation(e.p, call); code != "" {
		e.c.usesPtr = true
		return code
	}
	var env *types.Var
	switch call {
	case q.forks.save:
		env = q.forks.saveEnv
	case q.forks.restore:
		env = q.forks.takeEnv
	default:
		return ""
	}
	if e.slots[env] || e.ptrElem(env.Type()) == nil {
		return ""
	}
	base := e.object(env, env.Name()) + ".with(|e| e." + name(s.stackField.Name()) + ".clone())"
	args := make([]string, len(call.Args))
	for i, arg := range call.Args {
		args[i] = e.eval(arg, types.Typ[types.Int])
	}
	e.c.usesPtr = true
	return s.stackCall(e.p, call, base, args)
}

type nativeVMStackRuntimeLeaf struct {
	path string
	decl string
	data []byte
}

// Both modules are part of the same private layout. The coordinator
// adds exactly these two leaves once; uses of retained scope frames may
// share the identical stack runtime, never overwrite it.
func (q *nativeVMStackEmitter) runtimeLeaves(c *Compiler) []nativeVMStackRuntimeLeaf {
	if !q.active(c) {
		return nil
	}
	values := q.forks.values
	cellPath, cellDecl, cellSource := values.cellLeaf()
	stackPath, stackDecl, stackSource := values.storage.runtimeLeaf()
	if cellPath == "" || stackPath == "" || len(cellSource) == 0 || len(stackSource) == 0 {
		return nil
	}
	return []nativeVMStackRuntimeLeaf{{cellPath, cellDecl, cellSource}, {stackPath, stackDecl, stackSource}}
}
