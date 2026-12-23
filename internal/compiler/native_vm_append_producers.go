package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

type nativeVMAccumulatorSites struct {
	append *ast.CompositeLit
	initial *ast.CompositeLit
	store  *ast.CompositeLit
	read   *ast.CompositeLit
	slot   *types.Var
	owner  *ast.FuncDecl
}

// Physical producer closure for both original accumulation sites.
// The compiler calls preserving user values and path frames remain
// independent data-flow obligations; source shape doesn't prove them.
type nativeVMAppendProducers struct {
	values *nativeVMValueFamily
	words  *ordinaryWordRecordPlan
	query  nativeVMAccumulatorSites
	modify nativeVMAccumulatorSites
	queryCall *ast.CallExpr
	newVariable *ast.CallExpr
	newScope *ast.CallExpr
	pathStore *ast.CompositeLit
	pathEnd *ast.CompositeLit
	opAppend, opPush, opStore, opLoad *types.Const
}

func prepareNativeVMAppendProducers(v *nativeVMValueFamily, words *ordinaryWordRecordPlan) *nativeVMAppendProducers {
	if v == nil || v.wire == nil || v.append == nil || words == nil || words.pkg != v.wire.pkg ||
		words.owner == nil || words.discriminant == nil || words.payload == nil {
		return nil
	}
	p := words.pkg
	q := &nativeVMAppendProducers{values: v, words: words}
	dst := [4]**types.Const{&q.opAppend, &q.opPush, &q.opStore, &q.opLoad}
	for i, name := range [...]string{"opappend", "oppush", "opstore", "opload"} {
		c, _ := p.Type.Scope().Lookup(name).(*types.Const)
		if c == nil || !types.Identical(c.Type(), words.discriminant.Type()) {
			return nil
		}
		*dst[i] = c
	}
	producers := 0
	appendSite := false
	for _, file := range p.Files {
		par := parentNodes(file)
		if arm, _ := par[v.append.bind].(*ast.CaseClause); arm != nil {
			appendSite = len(arm.List) == 1 && nativeVMWireStackObject(p.Info, arm.List[0], q.opAppend)
		}
		for n := range ast.Preorder(file) {
			lit, _ := n.(*ast.CompositeLit)
			if lit == nil || !types.Identical(p.Info.TypeOf(lit), words.owner) {
				continue
			}
			tag, ok := ordinaryVMCallLiteralField(p.Info, lit, words.discriminant)
			if !ok || tag == nil {
				continue
			}
			observed := p.Info.Types[ast.Unparen(tag)].Value
			if observed == nil || observed.Kind() != constant.Int || !constant.Compare(observed, token.EQL, q.opAppend.Val()) {
				continue
			}
			operand := q.payload(lit)
			if !nativeVMWireStackObject(p.Info, tag, q.opAppend) || operand == nil ||
				ordinaryWordArraySize(p.Info.TypeOf(operand)) != 2 ||
				words.boxes[operand] != 2 && words.boxes[ast.Unparen(operand)] != 2 {
				return nil
			}
			slot := ordinaryIteratorVariable(p.Info, operand)
			address, _ := par[lit].(*ast.UnaryExpr)
			call, _ := par[address].(*ast.CallExpr)
			owner := ordinaryIteratorEnclosingDecl(par, lit)
			if slot == nil || address == nil || address.Op != token.AND || call == nil || owner == nil ||
				call.Ellipsis.IsValid() {
				return nil
			}
			x := nativeVMAccumulatorSites{append: lit, slot: slot, owner: owner}
			if len(call.Args) == 1 {
				if q.query.append != nil || !q.matchQuery(par, call, address, &x) {
					return nil
				}
				q.query = x
			} else {
				if q.modify.append != nil || !q.matchModify(par, call, address, &x) {
					return nil
				}
				q.modify = x
			}
			producers++
		}
	}
	if !appendSite || producers != 2 || q.query.append == nil || q.modify.append == nil {
		return nil
	}
	return q
}

func nativeVMWireStackObject(info *types.Info, expr ast.Expr, o types.Object) bool {
	id, _ := ast.Unparen(expr).(*ast.Ident)
	return id != nil && o != nil && info.ObjectOf(id) == o
}

func (q *nativeVMAppendProducers) payload(lit *ast.CompositeLit) ast.Expr {
	if lit == nil {
		return nil
	}
	e, _ := ordinaryVMCallLiteralField(q.words.pkg.Info, lit, q.words.payload)
	return e
}

func (q *nativeVMAppendProducers) opcode(lit *ast.CompositeLit, op *types.Const) bool {
	if lit == nil || op == nil {
		return false
	}
	info := q.words.pkg.Info
	e, found := ordinaryVMCallLiteralField(info, lit, q.words.discriminant)
	return found && nativeVMWireStackObject(info, e, op)
}

func (q *nativeVMAppendProducers) code(e ast.Expr) *ast.CompositeLit {
	u, _ := ast.Unparen(e).(*ast.UnaryExpr)
	if u == nil || u.Op != token.AND {
		return nil
	}
	lit, _ := ast.Unparen(u.X).(*ast.CompositeLit)
	if lit == nil || !types.Identical(q.words.pkg.Info.TypeOf(lit), q.words.owner) {
		return nil
	}
	return lit
}

func (q *nativeVMAppendProducers) emptyArray(lit *ast.CompositeLit) bool {
	if !q.opcode(lit, q.opPush) {
		return false
	}
	x, _ := ast.Unparen(q.payload(lit)).(*ast.CompositeLit)
	if x == nil || len(x.Elts) != 0 {
		return false
	}
	t := q.words.pkg.Info.TypeOf(x)
	return t != nil && ordinaryAnyCollectionTag(types.Unalias(t)) == "Array"
}

func (q *nativeVMAppendProducers) alsoUses(lit *ast.CompositeLit, op *types.Const, slot *types.Var) bool {
	return q.opcode(lit, op) && nativeVMWireStackObject(q.words.pkg.Info, q.payload(lit), slot)
}

func (q *nativeVMAppendProducers) singleCode(s ast.Stmt, emit *types.Func) *ast.CompositeLit {
	e, _ := s.(*ast.ExprStmt)
	if e == nil {
		return nil
	}
	call, _ := ast.Unparen(e.X).(*ast.CallExpr)
	if call == nil || len(call.Args) != 1 || call.Ellipsis.IsValid() ||
		ordinaryVMCallDirectMethod(q.words.pkg.Info, call) != emit {
		return nil
	}
	return q.code(call.Args[0])
}

func (q *nativeVMAppendProducers) matchQuery(par map[ast.Node]ast.Node, call *ast.CallExpr, addr *ast.UnaryExpr,
	a *nativeVMAccumulatorSites,
) bool {
	p := q.words.pkg
	s, _ := par[call].(*ast.ExprStmt)
	if s == nil || par[s] != a.owner.Body || ast.Unparen(call.Args[0]) != addr {
		return false
	}
	emit := ordinaryVMCallDirectMethod(p.Info, call)
	if emit == nil {
		return false
	}
	storeAt, useAt, readAt := -1, -1, -1
	for i, raw := range a.owner.Body.List {
		if s == raw {
			useAt = i
		}
		n := q.singleCode(raw, emit)
		if q.alsoUses(n, q.opStore, a.slot) {
			if storeAt != -1 {
				return false
			}
			storeAt, a.store = i, n
		}
		if q.alsoUses(n, q.opLoad, a.slot) {
			if readAt != -1 {
				return false
			}
			readAt, a.read = i, n
		}
	}
	body := a.owner.Body.List
	if storeAt < 2 || useAt <= storeAt || readAt <= useAt {
		return false
	}
	a.initial = q.singleCode(body[storeAt-2], emit)
	bind := nativeVMF64Assignment(body[storeAt-1], token.DEFINE, 1, 1)
	g, _ := body[useAt-1].(*ast.IfStmt)
	if !q.emptyArray(a.initial) || bind == nil || ordinaryKeysDefined(p.Info, bind.Lhs[0]) != a.slot ||
		g == nil || g.Else != nil {
		return false
	}
	q.newVariable, _ = ast.Unparen(bind.Rhs[0]).(*ast.CallExpr)
	query := nativeVMF64Assignment(g.Init, token.DEFINE, 1, 1)
	if q.newVariable == nil || len(q.newVariable.Args) != 0 || query == nil ||
		ordinaryVMCallDirectMethod(p.Info, q.newVariable) == nil {
		return false
	}
	q.queryCall, _ = ast.Unparen(query.Rhs[0]).(*ast.CallExpr)
	if q.queryCall == nil || ordinaryVMCallDirectMethod(p.Info, q.queryCall) == nil {
		return false
	}
	return q.onlyAccumulatorUses(a)
}

func (q *nativeVMAppendProducers) matchModify(par map[ast.Node]ast.Node, call *ast.CallExpr, addr *ast.UnaryExpr,
	a *nativeVMAccumulatorSites,
) bool {
	p := q.words.pkg
	stmt, _ := par[call].(*ast.ExprStmt)
	if stmt == nil || par[stmt] != a.owner.Body || ordinaryVMCallDirectMethod(p.Info, call) == nil {
		return false
	}
	earlier, at, later := -1, -1, -1
	for i, x := range call.Args {
		if ast.Unparen(x) == addr {
			at = i
		}
		code := q.code(x)
		if q.alsoUses(code, q.opStore, a.slot) {
			if earlier != -1 {
				return false
			}
			earlier, a.store = i, code
		}
		if q.alsoUses(code, q.opLoad, a.slot) {
			if later != -1 {
				return false
			}
			later, a.read = i, code
		}
	}
	if earlier < 1 || at <= earlier+1 || later <= at {
		return false
	}
	a.initial = q.code(call.Args[earlier-1])
	loadPath := q.code(call.Args[at-1])
	pathSlot := ordinaryIteratorVariable(p.Info, q.payload(loadPath))
	pathEnd, _ := p.Type.Scope().Lookup("oppathend").(*types.Const)
	if !q.emptyArray(a.initial) || !q.opcode(loadPath, q.opLoad) || pathSlot == nil || pathSlot == a.slot || pathEnd == nil {
		return false
	}
	for i := earlier + 1; i < at-1; i++ {
		code := q.code(call.Args[i])
		if q.alsoUses(code, q.opStore, pathSlot) {
			if q.pathStore != nil || !q.opcode(q.code(call.Args[i-1]), pathEnd) {
				return false
			}
			q.pathStore, q.pathEnd = code, q.code(call.Args[i-1])
		}
	}
	for _, raw := range a.owner.Body.List {
		if raw == stmt {
			break
		}
		bind := nativeVMF64Assignment(raw, token.DEFINE, 1, 1)
		if bind == nil {
			continue
		}
		v, _ := ast.Unparen(bind.Rhs[0]).(*ast.CallExpr)
		m := ordinaryVMCallDirectMethod(p.Info, v)
		if v != nil && m != nil && m.Name() == "newScope" && len(v.Args) == 0 {
			if q.newScope != nil {
				return false
			}
			q.newScope = v
		}
	}
	return q.pathStore != nil && q.newScope != nil && q.onlyAccumulatorUses(a)
}

func (q *nativeVMAppendProducers) onlyAccumulatorUses(a *nativeVMAccumulatorSites) bool {
	uses := map[*ast.Ident]bool{}
	for _, lit := range []*ast.CompositeLit{a.append, a.store, a.read} {
		i, _ := ast.Unparen(q.payload(lit)).(*ast.Ident)
		if i == nil || uses[i] {
			return false
		}
		uses[i] = true
	}
	n := 0
	for i, obj := range q.words.pkg.Info.Uses {
		if obj == a.slot {
			if !uses[i] {
				return false
			}
			n++
		}
	}
	return n == len(uses)
}

type nativeVMAppendAdmission struct {
	producers *nativeVMAppendProducers
}

func (q *nativeVMAppendProducers) finish(
	ownsDistinctScopes func(*Package, *ast.CallExpr, *ast.CallExpr, *types.Var, *types.Var) bool,
	ownsQueryResult func(*Package, *ast.CallExpr, *ast.CompositeLit) bool,
	ownsPathResult func(*Package, *ast.CompositeLit, *ast.CompositeLit, *ast.CompositeLit) bool,
) *nativeVMAppendAdmission {
	if q == nil || ownsDistinctScopes == nil || ownsQueryResult == nil || ownsPathResult == nil ||
		!ownsDistinctScopes(q.words.pkg, q.newVariable, q.newScope, q.query.slot, q.modify.slot) ||
		!ownsQueryResult(q.words.pkg, q.queryCall, q.query.append) ||
		!ownsPathResult(q.words.pkg, q.pathEnd, q.pathStore, q.modify.append) {
		return nil
	}
	return &nativeVMAppendAdmission{q}
}

func (q *nativeVMAppendAdmission) ownsAppend(p *Package, assert *ast.TypeAssertExpr, pop, append *ast.CallExpr) bool {
	return q != nil && q.producers != nil && p == q.producers.words.pkg &&
		assert == q.producers.values.append.assert && pop == q.producers.values.append.pop &&
		append == q.producers.values.append.append
}
