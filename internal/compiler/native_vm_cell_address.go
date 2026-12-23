package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// Addresses live only in the private interpreter Cell. In the ordinary
// program, a two-word Go object is not automatically permission to
// make a filter call. Retain both words and the real scope cursor.
type nativeVMCellAddress struct {
	storage *nativeVMWireStorage
	scope   *nativeVMVariableAddress
	words   *ordinaryWordRecordPlan
	pack    *ast.CaseClause
	jump    *ast.CaseClause
	push    *ast.CallExpr
	pop     *ast.CallExpr
	entry   *ast.TypeAssertExpr
	capture *ast.SelectorExpr
	assert  *ast.TypeAssertExpr
	assign  *ast.AssignStmt
	restart *ast.BranchStmt
	target  *types.Label
	pc, caller, index *types.Var
	entryPC *types.Var
	entryDef *ast.AssignStmt
	entries map[*ast.CompositeLit]*ast.CallExpr
	calls   map[*ast.CompositeLit]bool
}

func prepareNativeVMCellAddress(storage *nativeVMWireStorage, scope *nativeVMVariableAddress,
	words *ordinaryWordRecordPlan,
) *nativeVMCellAddress {
	if storage == nil || storage.wire == nil || storage.stack == nil || scope == nil || scope.family == nil ||
		scope.family.wire != storage.wire || scope.stack == nil || words == nil || words.pkg != storage.wire.pkg ||
		words.owner == nil || words.discriminant == nil || words.payload == nil {
		return nil
	}
	p, w := words.pkg, storage.wire
	packOp, _ := p.Type.Scope().Lookup("oppushpc").(*types.Const)
	callOp, _ := p.Type.Scope().Lookup("opcallpc").(*types.Const)
	if packOp == nil || callOp == nil ||
		!types.Identical(packOp.Type(), words.discriminant.Type()) ||
		!types.Identical(callOp.Type(), words.discriminant.Type()) {
		return nil
	}
	q := &nativeVMCellAddress{
		storage: storage, scope: scope, words: words, entries: map[*ast.CompositeLit]*ast.CallExpr{},
		calls: map[*ast.CompositeLit]bool{},
	}
	for _, file := range p.Files {
		par := parentNodes(file)
		part, _ := par[w.dup].(*ast.BlockStmt)
		op, _ := par[part].(*ast.SwitchStmt)
		if part == nil || op == nil || op.Body != part {
			continue
		}
		for _, raw := range part.List {
			arm, _ := raw.(*ast.CaseClause)
			if arm == nil || len(arm.List) != 1 {
				continue
			}
			switch {
			case nativeVMWireStackObject(p.Info, arm.List[0], packOp):
				if q.pack != nil || !q.packSource(arm, op) {
					return nil
				}
				q.pack = arm
			case nativeVMWireStackObject(p.Info, arm.List[0], callOp):
				if q.jump != nil || !q.jumpSource(arm, op, par) {
					return nil
				}
				q.jump = arm
			}
		}
	}
	if q.pack == nil || q.jump == nil || !q.compilerSites(packOp, callOp) {
		return nil
	}
	return q
}

func (q *nativeVMCellAddress) packSource(arm *ast.CaseClause, outer *ast.SwitchStmt) bool {
	p, w := q.words.pkg, q.storage.wire
	if len(arm.Body) != 1 {
		return false
	}
	stmt, _ := arm.Body[0].(*ast.ExprStmt)
	if stmt == nil {
		return false
	}
	push, method := w.method(stmt.X, 1)
	if push == nil || method != w.push {
		return false
	}
	pair, _ := ast.Unparen(push.Args[0]).(*ast.CompositeLit)
	tag, _ := ast.Unparen(outer.Tag).(*ast.SelectorExpr)
	if pair == nil || tag == nil || len(pair.Elts) != 2 || ordinaryWordArraySize(p.Info.TypeOf(pair)) != 2 {
		return false
	}
	entry, _ := ast.Unparen(pair.Elts[0]).(*ast.TypeAssertExpr)
	capture, _ := ast.Unparen(pair.Elts[1]).(*ast.SelectorExpr)
	if entry == nil || entry.Type == nil || !types.Identical(p.Info.TypeOf(entry.Type), types.Typ[types.Int]) ||
		capture == nil {
		return false
	}
	payload, _ := ast.Unparen(entry.X).(*ast.SelectorExpr)
	if payload == nil {
		return false
	}
	op, v, cursor := p.Info.Selections[tag], p.Info.Selections[payload], p.Info.Selections[capture]
	code := ordinaryIteratorVariable(p.Info, tag.X)
	_, scopes := logicalSelector(p.Info, capture.X, types.FieldVal, w.env)
	if code == nil || ordinaryIteratorVariable(p.Info, payload.X) != code || op == nil ||
		op.Kind() != types.FieldVal || len(op.Index()) != 1 || op.Obj() != q.words.discriminant ||
		v == nil || v.Kind() != types.FieldVal || len(v.Index()) != 1 || v.Obj() != q.words.payload ||
		scopes == nil || scopes.Obj() != q.scope.scopes || len(scopes.Index()) != 1 ||
		cursor == nil || cursor.Kind() != types.FieldVal || len(cursor.Index()) != 1 || cursor.Obj() != q.scope.stack.index {
		return false
	}
	q.push, q.entry, q.capture = push, entry, capture
	return true
}

func (q *nativeVMCellAddress) indexOf(e ast.Expr, tuple *types.Var, n int64) bool {
	info := q.words.pkg.Info
	x, _ := ast.Unparen(e).(*ast.IndexExpr)
	if x == nil || ordinaryIteratorVariable(info, x.X) != tuple {
		return false
	}
	return q.int(x.Index, n)
}

func (q *nativeVMCellAddress) int(e ast.Expr, n int64) bool {
	v := q.words.pkg.Info.Types[ast.Unparen(e)].Value
	if v == nil || v.Kind() != constant.Int {
		return false
	}
	i, ok := constant.Int64Val(v)
	return ok && i == n
}

func (q *nativeVMCellAddress) jumpSource(arm *ast.CaseClause, outer *ast.SwitchStmt, par map[ast.Node]ast.Node) bool {
	p, w := q.words.pkg, q.storage.wire
	if len(arm.Body) != 3 {
		return false
	}
	first := nativeVMF64Assignment(arm.Body[0], token.DEFINE, 1, 1)
	set := nativeVMF64Assignment(arm.Body[1], token.ASSIGN, 3, 3)
	branch, _ := arm.Body[2].(*ast.BranchStmt)
	if first == nil || set == nil || branch == nil || branch.Tok != token.GOTO || branch.Label == nil {
		return false
	}
	tuple := ordinaryKeysDefined(p.Info, first.Lhs[0])
	assert, _ := ast.Unparen(first.Rhs[0]).(*ast.TypeAssertExpr)
	if tuple == nil || assert == nil || assert.Type == nil || ordinaryWordArraySize(p.Info.TypeOf(assert.Type)) != 2 ||
		!q.indexOf(set.Rhs[0], tuple, 0) || !q.indexOf(set.Rhs[2], tuple, 1) {
		return false
	}
	pop, fn := w.method(assert.X, 0)
	pc := ordinaryIteratorVariable(p.Info, set.Lhs[0])
	caller := ordinaryIteratorVariable(p.Info, set.Lhs[1])
	index := ordinaryIteratorVariable(p.Info, set.Lhs[2])
	if pop == nil || fn != w.pop || pc == nil || caller == nil || index == nil ||
		pc == caller || pc == index || caller == index || !w.reference(set.Rhs[1], pc) {
		return false
	}
	for _, x := range []*types.Var{pc, caller, index} {
		if !types.Identical(x.Type(), types.Typ[types.Int]) {
			return false
		}
	}
	block, _ := par[outer].(*ast.BlockStmt)
	loop, _ := par[block].(*ast.ForStmt)
	label, _ := par[loop].(*ast.LabeledStmt)
	target, _ := p.Info.Uses[branch.Label].(*types.Label)
	if block == nil || loop == nil || loop.Body != block || label == nil || label.Stmt != loop ||
		target == nil || p.Info.Defs[label.Label] != target {
		return false
	}
	post, _ := loop.Post.(*ast.IncDecStmt)
	if post == nil || post.Tok != token.INC || !w.reference(post.X, pc) {
		return false
	}
	q.pop, q.assert, q.assign, q.restart, q.target = pop, assert, set, branch, target
	q.pc, q.caller, q.index = pc, caller, index
	return true
}

func (q *nativeVMCellAddress) compilerSites(pack, call *types.Const) bool {
	p := q.words.pkg
	var initial *types.Var
	var owner *ast.FuncDecl
	claimed := map[*ast.Ident]bool{}
	for _, file := range p.Files {
		par := parentNodes(file)
		for n := range ast.Preorder(file) {
			if arm, _ := n.(*ast.CaseClause); arm != nil && len(arm.List) == 1 {
				id, _ := ast.Unparen(arm.List[0]).(*ast.Ident)
				obj := p.Info.Uses[id]
				if obj == pack || obj == call {
					if arm != q.pack && arm != q.jump {
						d := ordinaryIteratorEnclosingDecl(par, arm)
						if d == nil {
							return false
						}
						method, _ := p.Info.Defs[d.Name].(*types.Func)
						if method == nil {
							return false
						}
						sig, _ := method.Type().(*types.Signature)
						if sig == nil || sig.Recv() == nil || !types.Identical(sig.Recv().Type(), q.words.discriminant.Type()) ||
							method.Name() != "String" || len(arm.Body) != 1 {
							return false
						}
						res := nativeVMWireStackReturn(arm.Body[0])
						label := p.Info.Types[res].Value
						want := "pushpc"
						if obj == call {
							want = "callpc"
						}
						if label == nil || label.Kind() != constant.String || constant.StringVal(label) != want {
							return false
						}
					}
					claimed[id] = true
				}
			}
			lit, _ := n.(*ast.CompositeLit)
			if lit == nil || !types.Identical(p.Info.TypeOf(lit), q.words.owner) {
				continue
			}
			op, _ := ordinaryVMCallLiteralField(p.Info, lit, q.words.discriminant)
			if op == nil {
				continue
			}
			tag := p.Info.Types[ast.Unparen(op)].Value
			if tag == nil || tag.Kind() != constant.Int {
				continue
			}
			packTag, callTag := constant.Compare(tag, token.EQL, pack.Val()), constant.Compare(tag, token.EQL, call.Val())
			if !packTag && !callTag {
				continue
			}
			payload, _ := ordinaryVMCallLiteralField(p.Info, lit, q.words.payload)
			source, _ := ast.Unparen(op).(*ast.Ident)
			if source == nil {
				return false
			}
			claimed[source] = true
			if callTag {
				if !nativeVMWireStackObject(p.Info, op, call) || payload != nil {
					return false
				}
				q.calls[lit] = true
				continue
			}
			addr, _ := par[lit].(*ast.UnaryExpr)
			stmt, _ := par[addr].(*ast.CallExpr)
			pc := ordinaryIteratorVariable(p.Info, payload)
			if !nativeVMWireStackObject(p.Info, op, pack) || addr == nil || addr.Op != token.AND ||
				stmt == nil || stmt.Ellipsis.IsValid() || len(stmt.Args) != 1 || ast.Unparen(stmt.Args[0]) != addr ||
				ordinaryVMCallDirectMethod(p.Info, stmt) == nil || pc == nil ||
				!types.Identical(pc.Type(), types.Typ[types.Int]) || initial != nil && initial != pc {
				return false
			}
			d := ordinaryIteratorEnclosingDecl(par, lit)
			if d == nil || owner != nil && owner != d {
				return false
			}
			owner, initial, q.entries[lit] = d, pc, stmt
		}
	}
	for id, obj := range p.Info.Uses {
		if (obj == pack || obj == call) && !claimed[id] {
			return false
		}
	}
	return initial != nil && owner != nil && len(q.entries) == 2 && len(q.calls) == 8 && q.entryDefinition(owner, initial)
}

func (q *nativeVMCellAddress) entryDefinition(owner *ast.FuncDecl, pc *types.Var) bool {
	p := q.words.pkg
	_, recv := nativeInputOwner(p, owner)
	if recv == nil || owner.Body == nil {
		return false
	}
	par := parentNodes(owner.Body)
	var def *ast.AssignStmt
	for id, obj := range p.Info.Defs {
		if obj == pc {
			here, _ := closedCallableParent(par, id).(*ast.AssignStmt)
			bind := nativeVMF64Assignment(here, token.DEFINE, 1, 1)
			if bind == nil || def != nil || ast.Unparen(bind.Lhs[0]) != id {
				return false
			}
			def = bind
		}
	}
	if def == nil {
		return false
	}
	add, _ := ast.Unparen(def.Rhs[0]).(*ast.BinaryExpr)
	if add == nil || add.Op != token.ADD || !q.int(add.Y, 1) {
		return false
	}
	l := q.scope.family.builtin(add.X, "len", 1)
	if l == nil {
		return false
	}
	s, field := logicalSelector(p.Info, l.Args[0], types.FieldVal, recv)
	if s == nil || field == nil || len(field.Index()) != 1 || p.Info.TypeOf(s) == nil {
		return false
	}
	slice, _ := types.Unalias(p.Info.TypeOf(s)).(*types.Slice)
	if slice == nil || !types.Identical(slice.Elem(), types.NewPointer(q.words.owner)) {
		return false
	}
	for id, obj := range p.Info.Uses {
		if obj != pc {
			continue
		}
		switch where := closedCallableParent(par, id).(type) {
		case *ast.AssignStmt:
			for _, x := range where.Lhs {
				if ast.Unparen(x) == id {
					return false
				}
			}
		case *ast.UnaryExpr:
			if where.Op == token.AND {
				return false
			}
		case *ast.IncDecStmt, nil:
			return false
		}
	}
	q.entryPC, q.entryDef = pc, def
	return true
}

type nativeVMCellAddressReady struct {
	shape *nativeVMCellAddress
	scope *nativeVMVariableAddressReady
}

type nativeVMCellAddressAuthorities struct {
	// The two original pc sources are the real captured filter-entry
	// words, not an unchecked integer baked into the renderer.
	entries func(*Package, *ast.TypeAssertExpr, map[*ast.CompositeLit]*ast.CallExpr) bool
	// All physical call sites flow a retained packed address into this
	// exact slot/stack pop. A public ordinary [2]int cannot opt in.
	calls   func(*Package, *ast.TypeAssertExpr, *ast.CallExpr, map[*ast.CompositeLit]bool) bool
	restart func(*Package, *ast.BranchStmt, *types.Label) bool
}

func (q *nativeVMCellAddress) finish(scope *nativeVMVariableAddressReady,
	a nativeVMCellAddressAuthorities,
) *nativeVMCellAddressReady {
	if q == nil || scope == nil || scope.role != q.scope || a.entries == nil || a.calls == nil || a.restart == nil {
		return nil
	}
	p := q.words.pkg
	if !a.entries(p, q.entry, q.entries) || !a.calls(p, q.assert, q.pop, q.calls) ||
		!a.restart(p, q.restart, q.target) {
		return nil
	}
	return &nativeVMCellAddressReady{q, scope}
}

// The renderings are the actual source receiver, scalar payload, and
// active scope cursor. Stage all before borrowing the retained stack.
func (q *nativeVMCellAddressReady) pushAddress(p *Package, site *ast.CaseClause, recv, entry, scope string) string {
	if q == nil || q.shape == nil || p != q.shape.words.pkg || site != q.shape.pack ||
		recv == "" || entry == "" || scope == "" {
		return ""
	}
	return fmt.Sprintf("{ let (_g_env, _g_entry, _g_scope) = (%s, %s, %s); "+
		"let _g_cell = crate::go_retained_vm_cell::Cell::Address(crate::go_retained_vm_cell::CallAddress::new(_g_entry, _g_scope)); "+
		"_g_env.with(|e| e.%s.clone()).with_mut(|s| s.push(_g_cell)); }",
		recv, entry, scope, name(q.shape.storage.stackField.Name()))
}

// Keep the original caller PC before any parallel store. The exact
// goto is emitted by the existing lexical restart owner, after stores.
func (q *nativeVMCellAddressReady) jumpAddress(p *Package, site *ast.CaseClause,
	recv, pc, caller, index, originalRestart string,
) string {
	if q == nil || q.shape == nil || p != q.shape.words.pkg || site != q.shape.jump ||
		recv == "" || pc == "" || caller == "" || index == "" || originalRestart == "" {
		return ""
	}
	return fmt.Sprintf("{ let _g_env = %s; let _g_cell = _g_env.with(|e| e.%s.clone()).with_mut(|s| s.pop()); "+
		"let Ok(_g_addr) = _g_cell.take_address() else { unreachable!(\"checked filter call requires its retained address\") }; "+
		"let _g_words = _g_addr.words(); let (_g_entry, _g_caller, _g_scope) = (_g_words[0], %s, _g_words[1]); "+
		"%s = _g_entry; %s = _g_caller; %s = _g_scope; %s }",
		recv, name(q.shape.storage.stackField.Name()), pc, pc, caller, index, originalRestart)
}
