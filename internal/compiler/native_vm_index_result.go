package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// The original index opcode stays in the original evaluator. This role
// connects its true op discriminator and independent payload read to the
// actual funcIndex2 call and the success/error continuation. It does not
// narrow funcIndex2 to the single successful .foo example.
type nativeVMIndexResult struct {
	calls       *nativeVMCallResults
	words       *ordinaryWordRecordPlan
	arm         *ast.CaseClause
	payload     *ast.SelectorExpr
	pop         *ast.CallExpr
	index       *ast.CallExpr
	errorCast   *ast.TypeAssertExpr
	result      *types.Var
	push        *ast.ExprStmt
	store       *ast.CallExpr
	arrayGuard  *ast.IfStmt
	pathGuard   *ast.IfStmt
	target      *types.Label
}

func prepareNativeVMIndexResult(result *nativeVMCallResults, words *ordinaryWordRecordPlan, next, index *types.Func,
	regular, array *types.Const) *nativeVMIndexResult {
	if result == nil || result.stack == nil || words == nil || words.owner == nil ||
		next == nil || index == nil || regular == nil || array == nil || regular == array {
		return nil
	}
	w := result.stack.forks.values.storage.wire
	p := w.pkg
	if words.pkg != p || p.Info == nil || next.Pkg() != p.Type || index.Pkg() != p.Type ||
		regular.Pkg() != p.Type || array.Pkg() != p.Type ||
		!types.Identical(regular.Type(), words.discriminant.Type()) || !types.Identical(array.Type(), regular.Type()) {
		return nil
	}
	d := logicalDecl(p, next)
	if d == nil || d.Body == nil {
		return nil
	}
	var tagged *ast.CaseClause
	var host *types.Var
	for n := range ast.Preorder(d.Body) {
		sw, _ := n.(*ast.SwitchStmt)
		if sw == nil || sw.Init != nil || sw.Tag == nil {
			continue
		}
		sel, _ := ast.Unparen(sw.Tag).(*ast.SelectorExpr)
		if sel == nil {
			continue
		}
		obj := ordinaryIteratorVariable(p.Info, sel.X)
		if obj == nil || !types.Identical(obj.Type(), types.NewPointer(words.owner)) ||
			nativeVMEntryDirectField(p, sel, obj) != words.discriminant {
			continue
		}
		for _, stmt := range sw.Body.List {
			cc, _ := stmt.(*ast.CaseClause)
			if cc == nil || len(cc.List) != 2 {
				continue
			}
			a, _ := ast.Unparen(cc.List[0]).(*ast.Ident)
			b, _ := ast.Unparen(cc.List[1]).(*ast.Ident)
			if a == nil || b == nil || p.Info.Uses[a] != regular || p.Info.Uses[b] != array {
				continue
			}
			if tagged != nil {
				return nil
			}
			tagged, host = cc, obj
		}
	}
	if tagged == nil || len(tagged.Body) != 7 {
		return nil
	}
	boot := nativeVMF64Assignment(tagged.Body[1], token.DEFINE, 2, 2)
	aGuard, _ := tagged.Body[2].(*ast.IfStmt)
	produce := nativeVMF64Assignment(tagged.Body[3], token.DEFINE, 1, 1)
	check, _ := tagged.Body[4].(*ast.IfStmt)
	push, _ := tagged.Body[5].(*ast.ExprStmt)
	path, _ := tagged.Body[6].(*ast.IfStmt)
	if boot == nil || aGuard == nil || produce == nil || check == nil || push == nil || path == nil {
		return nil
	}
	key := ordinaryKeysDefined(p.Info, boot.Lhs[0])
	v := ordinaryKeysDefined(p.Info, boot.Lhs[1])
	payload, _ := ast.Unparen(boot.Rhs[0]).(*ast.SelectorExpr)
	pop, popFn := w.method(boot.Rhs[1], 0)
	call, _ := ast.Unparen(produce.Rhs[0]).(*ast.CallExpr)
	out := ordinaryKeysDefined(p.Info, produce.Lhs[0])
	save, pushFn := w.method(push.X, 1)
	if key == nil || v == nil || payload == nil ||
		nativeVMEntryDirectField(p, payload, host) != words.payload || pop == nil || popFn != w.pop ||
		call == nil || len(call.Args) != 3 || call.Ellipsis.IsValid() ||
		!p.Info.Types[call.Args[0]].IsNil() || !nativeVMWireStackRef(p, call.Args[1], v) ||
		!nativeVMWireStackRef(p, call.Args[2], key) || out == nil || !exactRecursiveEmptyInterface(out.Type()) ||
		save == nil || pushFn != w.push || !nativeVMWireStackRef(p, save.Args[0], out) || !w.errorBranch(check, out) {
		return nil
	}
	f, _ := ast.Unparen(call.Fun).(*ast.Ident)
	if f == nil || p.Info.Uses[f] != index {
		return nil
	}
	bind := nativeVMF64Assignment(check.Init, token.DEFINE, 2, 1)
	update := nativeVMF64Assignment(check.Body.List[0], token.ASSIGN, 1, 1)
	abort, _ := check.Body.List[1].(*ast.BranchStmt)
	if bind == nil || update == nil || abort == nil || abort.Label == nil ||
		p.Info.Uses[abort.Label] != result.target || !nativeVMWireStackRef(p, update.Lhs[0], result.err) {
		return nil
	}
	cast, _ := ast.Unparen(bind.Rhs[0]).(*ast.TypeAssertExpr)
	guard, _ := ast.Unparen(aGuard.Cond).(*ast.BinaryExpr)
	if cast == nil || guard == nil || guard.Op != token.LAND {
		return nil
	}
	op, _ := ast.Unparen(guard.X).(*ast.BinaryExpr)
	notNil, _ := ast.Unparen(guard.Y).(*ast.BinaryExpr)
	if op == nil || op.Op != token.EQL || nativeVMEntryDirectField(p, op.X, host) != words.discriminant ||
		notNil == nil || notNil.Op != token.NEQ || !nativeVMWireStackRef(p, notNil.X, v) ||
		!p.Info.Types[notNil.Y].IsNil() {
		return nil
	}
	arrayID, _ := ast.Unparen(op.Y).(*ast.Ident)
	if arrayID == nil || p.Info.Uses[arrayID] != array {
		return nil
	}
	return &nativeVMIndexResult{
		calls: result, words: words, arm: tagged, payload: payload, pop: pop, index: call,
		errorCast: cast, result: out, push: push, store: save, arrayGuard: aGuard, pathGuard: path, target: result.target,
	}
}

type nativeVMIndexRender struct {
	index *nativeVMIndexResult
}

// The call remains original and the concrete op payload, incoming stack
// slot, expected-array branch and path continuation must have real owners.
// The successful map projection alone does not establish any of them.
func (q *nativeVMIndexResult) finish(ownsOperands func(*Package, *ast.CaseClause, *ast.SelectorExpr, *ast.CallExpr) bool,
	ownsIndexAndPath func(*Package, *ast.CallExpr, *ast.IfStmt, *ast.IfStmt) bool) *nativeVMIndexRender {
	if q == nil || ownsOperands == nil || ownsIndexAndPath == nil || q.words == nil ||
		!ownsOperands(q.words.pkg, q.arm, q.payload, q.pop) ||
		!ownsIndexAndPath(q.words.pkg, q.index, q.arrayGuard, q.pathGuard) {
		return nil
	}
	return &nativeVMIndexRender{q}
}

func (q *nativeVMIndexRender) active(e Emitter) bool {
	return q != nil && q.index.calls.stack.active(e.c) && e.p == q.index.words.pkg &&
		!e.test && e.genericName == "" && e.c.ordinaryWordRecords[e.p.Type] == q.index.words
}

func (q *nativeVMIndexRender) expr(e Emitter, expr ast.Expr) string {
	if !q.active(e) {
		return ""
	}
	n := q.index
	switch ast.Unparen(expr) {
	case n.errorCast:
		return nativeVMAnyErrorTuple(e, n.errorCast.X, n.result.Type())
	case n.pop:
		return nativeVMEmitDataPop(e, n.calls.stack.forks.values.storage)
	}
	return ""
}

func (q *nativeVMIndexRender) stmt(e Emitter, node ast.Stmt) string {
	if !q.active(e) || node != q.index.push {
		return ""
	}
	n := q.index
	return nativeVMEmitDataPush(e, n.calls.stack.forks.values.storage, n.store.Args[0], n.result.Type())
}
