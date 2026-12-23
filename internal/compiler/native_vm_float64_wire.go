package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// A transport receipt, not an arithmetic-domain grant. It binds only
// the real VM's tagged Float64 slots, stack relays and callback window.
// No hardware NaN selection, evaluator call reach, or import is inferred.
type nativeVMFloat64Wire struct {
	pkg     *Package
	packet  *ordinaryVMCallPacket
	scratch *ordinaryAnyScratchPlan
	env     *types.Var
	push    *types.Func
	pop     *types.Func
	values  *types.Var
	slotGet *ast.IndexExpr
	slotPut *ast.IndexExpr
	first   *ast.CallExpr
	arg     *ast.CallExpr
	fill    *ast.IndexExpr
	result  *ast.CallExpr
	dup     *ast.CaseClause
}

func nativeVMF64Carrier() bool {
	if ordinaryAnyDataTag(types.Typ[types.Float64]) != "Float64" {
		return false
	}
	count := 0
	for _, t := range recursiveAnyTags {
		if t.kind == types.Float64 {
			if t.name != "Float64" || t.rust != "f64" {
				return false
			}
			count++
		}
	}
	return count == 1
}

func prepareNativeVMFloat64Wire(packet *ordinaryVMCallPacket, scratch *ordinaryAnyScratchPlan) *nativeVMFloat64Wire {
	if packet == nil || packet.pkg == nil || packet.pkg.Info == nil || scratch == nil ||
		scratch.pkg != packet.pkg || scratch.owner == nil || scratch.window == nil ||
		scratch.window.High == nil || packet.arm == nil || packet.arity == nil || packet.invoke == nil ||
		!nativeVMF64Carrier() {
		return nil
	}
	p := packet.pkg
	info := p.Info
	var parent map[ast.Node]ast.Node
	for _, file := range p.Files {
		nodes := closedCallableParents(file)
		if nodes[packet.arm] != nil {
			if parent != nil {
				return nil
			}
			parent = nodes
		}
	}
	decl := ordinaryIteratorEnclosingDecl(parent, packet.arm)
	if decl == nil {
		return nil
	}
	fn, _ := info.Defs[decl.Name].(*types.Func)
	if fn == nil {
		return nil
	}
	sig, _ := fn.Type().(*types.Signature)
	if sig == nil || sig.Recv() == nil ||
		!types.Identical(sig.Recv().Type(), types.NewPointer(scratch.owner)) {
		return nil
	}
	block, _ := parent[packet.arm].(*ast.BlockStmt)
	ts, _ := parent[block].(*ast.TypeSwitchStmt)
	if ts == nil || ts.Body != block {
		return nil
	}
	opcall, _ := parent[ts].(*ast.CaseClause)
	body, _ := parent[opcall].(*ast.BlockStmt)
	op, _ := parent[body].(*ast.SwitchStmt)
	if opcall == nil || op == nil || op.Body != body {
		return nil
	}
	q := &nativeVMFloat64Wire{pkg: p, packet: packet, scratch: scratch, env: sig.Recv()}
	if !q.matchPacket() || !q.matchSlots(op) {
		return nil
	}
	return q
}

func nativeVMF64Assignment(stmt ast.Stmt, tok token.Token, left, right int) *ast.AssignStmt {
	a, _ := stmt.(*ast.AssignStmt)
	if a == nil || a.Tok != tok || len(a.Lhs) != left || len(a.Rhs) != right {
		return nil
	}
	return a
}

func (q *nativeVMFloat64Wire) reference(expr ast.Expr, v *types.Var) bool {
	return v != nil && ordinaryIteratorVariable(q.pkg.Info, expr) == v
}

func (q *nativeVMFloat64Wire) method(expr ast.Expr, argc int) (*ast.CallExpr, *types.Func) {
	c, _ := ast.Unparen(expr).(*ast.CallExpr)
	if c == nil || len(c.Args) != argc || c.Ellipsis.IsValid() {
		return nil, nil
	}
	s, _ := ast.Unparen(c.Fun).(*ast.SelectorExpr)
	if s == nil || !q.reference(s.X, q.env) {
		return nil, nil
	}
	selection := q.pkg.Info.Selections[s]
	if selection == nil || selection.Kind() != types.MethodVal || len(selection.Index()) != 1 ||
		!types.Identical(selection.Recv(), q.env.Type()) {
		return nil, nil
	}
	fn, _ := selection.Obj().(*types.Func)
	if fn == nil || fn.Pkg() != q.pkg.Type {
		return nil, nil
	}
	return c, fn
}

func (q *nativeVMFloat64Wire) matchPacket() bool {
	info, b := q.pkg.Info, q.packet.arm.Body
	if len(b) < 6 || !exactRecursiveEmptyInterface(info.TypeOf(q.packet.invoke)) {
		return false
	}
	n := nativeVMF64Assignment(b[0], token.DEFINE, 1, 1)
	stage := nativeVMF64Assignment(b[1], token.DEFINE, 2, 2)
	loop, _ := b[2].(*ast.ForStmt)
	output := nativeVMF64Assignment(b[3], token.DEFINE, 1, 1)
	push, _ := b[5].(*ast.ExprStmt)
	if n == nil || ast.Unparen(n.Rhs[0]) != q.packet.arity || stage == nil ||
		ast.Unparen(stage.Rhs[1]) != q.scratch.window || loop == nil || loop.Body == nil ||
		len(loop.Body.List) != 1 || output == nil || ast.Unparen(output.Rhs[0]) != q.packet.invoke || push == nil {
		return false
	}
	arity := ordinaryKeysDefined(info, n.Lhs[0])
	head := ordinaryKeysDefined(info, stage.Lhs[0])
	args := ordinaryKeysDefined(info, stage.Lhs[1])
	value := ordinaryKeysDefined(info, output.Lhs[0])
	if arity == nil || head == nil || args == nil || value == nil ||
		!types.Identical(arity.Type(), types.Typ[types.Int]) || !q.reference(q.scratch.window.High, arity) ||
		!exactRecursiveEmptyInterface(head.Type()) || !exactRecursiveEmptyInterface(value.Type()) ||
		ordinaryAnyCollectionTag(types.Unalias(args.Type())) != "Array" ||
		!ordinaryKeysUses(info, q.packet.invoke.Args, head, args) {
		return false
	}
	q.first, q.pop = q.method(stage.Rhs[0], 0)
	q.result, q.push = q.method(push.X, 1)
	if q.first == nil || q.result == nil || !exactRecursiveEmptyInterface(info.TypeOf(q.first)) ||
		!q.reference(q.result.Args[0], value) || !q.errorBranch(b[4], value) {
		return false
	}
	i := nativeVMF64Assignment(loop.Init, token.DEFINE, 1, 1)
	test, _ := ast.Unparen(loop.Cond).(*ast.BinaryExpr)
	post, _ := loop.Post.(*ast.IncDecStmt)
	if i == nil || test == nil || test.Op != token.LSS || post == nil || post.Tok != token.INC {
		return false
	}
	slot := ordinaryKeysDefined(info, i.Lhs[0])
	zero := info.Types[ast.Unparen(i.Rhs[0])].Value
	if slot == nil || !types.Identical(slot.Type(), types.Typ[types.Int]) || zero == nil ||
		zero.Kind() != constant.Int || constant.Sign(zero) != 0 || !q.reference(test.X, slot) ||
		!q.reference(test.Y, arity) || !q.reference(post.X, slot) {
		return false
	}
	put := nativeVMF64Assignment(loop.Body.List[0], token.ASSIGN, 1, 1)
	if put == nil {
		return false
	}
	q.fill, _ = ast.Unparen(put.Lhs[0]).(*ast.IndexExpr)
	a, f := q.method(put.Rhs[0], 0)
	q.arg = a
	return q.fill != nil && a != nil && f == q.pop && q.reference(q.fill.X, args) &&
		q.reference(q.fill.Index, slot) && exactRecursiveEmptyInterface(info.TypeOf(q.fill))
}

func (q *nativeVMFloat64Wire) errorBranch(stmt ast.Stmt, value *types.Var) bool {
	info := q.pkg.Info
	g, _ := stmt.(*ast.IfStmt)
	if g == nil || g.Else != nil || g.Body == nil || len(g.Body.List) != 2 {
		return false
	}
	a := nativeVMF64Assignment(g.Init, token.DEFINE, 2, 1)
	if a == nil {
		return false
	}
	cast, _ := ast.Unparen(a.Rhs[0]).(*ast.TypeAssertExpr)
	err, ok := ordinaryKeysDefined(info, a.Lhs[0]), ordinaryKeysDefined(info, a.Lhs[1])
	store := nativeVMF64Assignment(g.Body.List[0], token.ASSIGN, 1, 1)
	stop, _ := g.Body.List[1].(*ast.BranchStmt)
	if cast == nil || cast.Type == nil || !goError(info.TypeOf(cast.Type)) ||
		!q.reference(cast.X, value) || err == nil || !goError(err.Type()) || !q.reference(g.Cond, ok) ||
		store == nil || !q.reference(store.Rhs[0], err) ||
		stop == nil || stop.Tok != token.BREAK || stop.Label == nil {
		return false
	}
	dst := ordinaryIteratorVariable(info, store.Lhs[0])
	label, _ := info.Uses[stop.Label].(*types.Label)
	return dst != nil && goError(dst.Type()) && label != nil
}

func (q *nativeVMFloat64Wire) indexed(x ast.Expr) (*ast.IndexExpr, *types.Var, *types.Func) {
	info := q.pkg.Info
	i, _ := ast.Unparen(x).(*ast.IndexExpr)
	if i == nil || !exactRecursiveEmptyInterface(info.TypeOf(i)) {
		return nil, nil, nil
	}
	field, _ := ast.Unparen(i.X).(*ast.SelectorExpr)
	if field == nil || !q.reference(field.X, q.env) {
		return nil, nil, nil
	}
	sel := info.Selections[field]
	if sel == nil || sel.Kind() != types.FieldVal || len(sel.Index()) != 1 {
		return nil, nil, nil
	}
	v, _ := sel.Obj().(*types.Var)
	index, fn := q.method(i.Index, 1)
	if v == nil || v.Exported() || v.Embedded() || ordinaryAnyCollectionTag(types.Unalias(v.Type())) != "Array" ||
		index == nil || !types.Identical(info.TypeOf(index), types.Typ[types.Int]) {
		return nil, nil, nil
	}
	return i, v, fn
}

func (q *nativeVMFloat64Wire) matchDup(b []ast.Stmt) bool {
	info := q.pkg.Info
	if len(b) != 3 {
		return false
	}
	a := nativeVMF64Assignment(b[0], token.DEFINE, 1, 1)
	if a == nil {
		return false
	}
	v := ordinaryKeysDefined(info, a.Lhs[0])
	call, f := q.method(a.Rhs[0], 0)
	if v == nil || !exactRecursiveEmptyInterface(v.Type()) || call == nil || f != q.pop {
		return false
	}
	for _, st := range b[1:] {
		s, _ := st.(*ast.ExprStmt)
		if s == nil {
			return false
		}
		c, f := q.method(s.X, 1)
		if c == nil || f != q.push || !q.reference(c.Args[0], v) {
			return false
		}
	}
	return true
}

func (q *nativeVMFloat64Wire) matchSlots(switcher *ast.SwitchStmt) bool {
	var getIndex, putIndex *types.Func
	var getField, putField *types.Var
	for _, raw := range switcher.Body.List {
		arm, _ := raw.(*ast.CaseClause)
		if arm == nil {
			return false
		}
		if q.matchDup(arm.Body) {
			if q.dup != nil {
				return false
			}
			q.dup = arm
			continue
		}
		if len(arm.Body) != 1 {
			continue
		}
		if s, _ := arm.Body[0].(*ast.ExprStmt); s != nil {
			c, f := q.method(s.X, 1)
			if c != nil && f == q.push {
				i, v, fn := q.indexed(c.Args[0])
				if i != nil {
					if q.slotGet != nil {
						return false
					}
					q.slotGet, getField, getIndex = i, v, fn
				}
			}
		}
		if a := nativeVMF64Assignment(arm.Body[0], token.ASSIGN, 1, 1); a != nil {
			c, f := q.method(a.Rhs[0], 0)
			if c != nil && f == q.pop {
				i, v, fn := q.indexed(a.Lhs[0])
				if i != nil {
					if q.slotPut != nil {
						return false
					}
					q.slotPut, putField, putIndex = i, v, fn
				}
			}
		}
	}
	q.values = getField
	return q.slotGet != nil && q.slotPut != nil && q.dup != nil && getField == putField && getIndex == putIndex
}

// At final builder commit, require the actual installed roles and an
// independent actual stack/slot emitter receipt with physical identities.
// That receipt owns clone/move semantics, not just the type named Array.
func (q *nativeVMFloat64Wire) matchesInstalled(c *Compiler, p *Package,
	packet *ordinaryVMCallEmission, scratch *ordinaryAnyScratchPlan,
	ownsStackAndSlots func(*Package, *types.Var, *types.Func, *types.Func, *ast.IndexExpr, *ast.IndexExpr, *ast.CaseClause) bool,
) bool {
	return q != nil && c != nil && p == q.pkg && c.hasOrdinaryAnyDataRole(p) &&
		packet != nil && packet.proof == q.packet && c.ordinaryVMCalls[p.Type] == packet &&
		scratch == q.scratch && c.ordinaryAnyScratch[p.Type] == scratch && nativeVMF64Carrier() &&
		ownsStackAndSlots != nil && ownsStackAndSlots(p, q.values, q.push, q.pop, q.slotGet, q.slotPut, q.dup)
}
