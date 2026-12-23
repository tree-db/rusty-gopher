package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// The Go compiler uses a monotone private scope id and a monotone
// variable ordinal rather than indexing an ephemeral scope slice.
// This is an exact reservation-side proof; finite, same-compiler
// execution and the selected VM's address observer are still required.
type nativeVMAppendScopeAllocator struct {
	producers  *nativeVMAppendProducers
	p          *Package
	compiler   types.Type
	scope      *types.Named
	scopeCtor   *ast.CompositeLit
	modifyAlloc *ast.CompositeLit
	compilerID *types.Var
	scopeID    *types.Var
	wordCount  *types.Var
	scopeRead  *ast.SelectorExpr
	stepScope  *ast.IncDecStmt
	stepWord   *ast.IncDecStmt
	createWord *ast.CallExpr
}

func prepareNativeVMAppendScopeAllocator(prod *nativeVMAppendProducers) *nativeVMAppendScopeAllocator {
	if prod == nil || prod.words == nil || prod.words.pkg == nil || prod.newVariable == nil || prod.newScope == nil {
		return nil
	}
	p := prod.words.pkg
	variable := ordinaryVMCallDirectMethod(p.Info, prod.newVariable)
	scope := ordinaryVMCallDirectMethod(p.Info, prod.newScope)
	if variable == nil || scope == nil || variable.Pkg() != p.Type || scope.Pkg() != p.Type {
		return nil
	}
	q := &nativeVMAppendScopeAllocator{producers: prod, p: p}
	if !q.matchScope(scope) || !q.matchNewVariable(variable) || !q.matchModifySlots() || !q.closedCounterUses() {
		return nil
	}
	return q
}

func (q *nativeVMAppendScopeAllocator) method(f *types.Func) (*types.Signature, *ast.FuncDecl) {
	if f == nil || f.Pkg() != q.p.Type {
		return nil, nil
	}
	sig, _ := f.Type().(*types.Signature)
	d := logicalDecl(q.p, f)
	if sig == nil || sig.Recv() == nil || sig.Variadic() || d == nil || d.Body == nil {
		return nil, nil
	}
	if q.compiler != nil && !types.Identical(sig.Recv().Type(), q.compiler) {
		return nil, nil
	}
	return sig, d
}

func (q *nativeVMAppendScopeAllocator) ownerField(x ast.Expr, recv *types.Var) (*ast.SelectorExpr, *types.Var) {
	s, pick := logicalSelector(q.p.Info, x, types.FieldVal, recv)
	if s == nil || pick == nil || len(pick.Index()) != 1 {
		return nil, nil
	}
	f, _ := pick.Obj().(*types.Var)
	if f == nil || f.Exported() || f.Embedded() {
		return nil, nil
	}
	return s, f
}

func (q *nativeVMAppendScopeAllocator) matchScope(f *types.Func) bool {
	info := q.p.Info
	sig, d := q.method(f)
	if sig == nil || sig.Params().Len() != 0 || sig.Results().Len() != 1 || len(d.Body.List) != 3 {
		return false
	}
	ptr, _ := types.Unalias(sig.Results().At(0).Type()).(*types.Pointer)
	if ptr == nil {
		return false
	}
	scope, _ := types.Unalias(ptr.Elem()).(*types.Named)
	if scope == nil || scope.Obj().Pkg() != q.p.Type || scope.Obj().Exported() {
		return false
	}
	if _, ok := scope.Underlying().(*types.Struct); !ok {
		return false
	}
	q.compiler, q.scope = sig.Recv().Type(), scope
	a := nativeVMF64Assignment(d.Body.List[0], token.DEFINE, 1, 1)
	step, _ := d.Body.List[1].(*ast.IncDecStmt)
	address, _ := nativeVMWireStackReturn(d.Body.List[2]).(*ast.UnaryExpr)
	if a == nil || step == nil || step.Tok != token.INC || address == nil || address.Op != token.AND {
		return false
	}
	id := ordinaryKeysDefined(info, a.Lhs[0])
	read, first := q.ownerField(a.Rhs[0], sig.Recv())
	_, second := q.ownerField(step.X, sig.Recv())
	r, _ := ast.Unparen(address.X).(*ast.CompositeLit)
	if id == nil || !types.Identical(id.Type(), types.Typ[types.Int]) ||
		first == nil || first != second || !types.Identical(first.Type(), types.Typ[types.Int]) ||
		r == nil || !types.Identical(info.TypeOf(r), scope) || len(r.Elts) != 1 {
		return false
	}
	kv, _ := r.Elts[0].(*ast.KeyValueExpr)
	if kv == nil || ordinaryIteratorVariable(info, kv.Value) != id {
		return false
	}
	key, _ := ast.Unparen(kv.Key).(*ast.Ident)
	field, _ := info.Uses[key].(*types.Var)
	if field == nil || field.Exported() || field.Embedded() || !types.Identical(field.Type(), types.Typ[types.Int]) {
		return false
	}
	q.scopeCtor, q.compilerID, q.scopeID, q.scopeRead, q.stepScope = r, first, field, read, step
	return true
}

func (q *nativeVMAppendScopeAllocator) matchNewVariable(f *types.Func) bool {
	p, info := q.p, q.p.Info
	sig, d := q.method(f)
	if sig == nil || sig.Params().Len() != 0 || sig.Results().Len() != 1 ||
		ordinaryWordArraySize(sig.Results().At(0).Type()) != 2 || len(d.Body.List) != 1 {
		return false
	}
	call, _ := nativeVMWireStackReturn(d.Body.List[0]).(*ast.CallExpr)
	creator := ordinaryVMCallDirectMethod(info, call)
	if call == nil || len(call.Args) != 1 || call.Ellipsis.IsValid() || creator == nil {
		return false
	}
	lit := info.Types[ast.Unparen(call.Args[0])].Value
	sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if sel == nil || ordinaryIteratorVariable(info, sel.X) != sig.Recv() ||
		lit == nil || lit.Kind() != constant.String || constant.StringVal(lit) != "" {
		return false
	}
	q.createWord = call
	cs, cd := q.method(creator)
	if cs == nil || cs.Params().Len() != 1 || cs.Results().Len() != 1 ||
		!types.Identical(cs.Params().At(0).Type(), types.Typ[types.String]) ||
		ordinaryWordArraySize(cs.Results().At(0).Type()) != 2 || len(cd.Body.List) != 5 {
		return false
	}
	b := cd.Body.List
	boundScope := nativeVMF64Assignment(b[0], token.DEFINE, 1, 1)
	word := nativeVMF64Assignment(b[1], token.DEFINE, 1, 1)
	step, _ := b[2].(*ast.IncDecStmt)
	if boundScope == nil || word == nil || step == nil || step.Tok != token.INC {
		return false
	}
	s := ordinaryKeysDefined(info, boundScope.Lhs[0])
	w := ordinaryKeysDefined(info, word.Lhs[0])
	if s == nil || w == nil || !types.Identical(s.Type(), types.NewPointer(q.scope)) ||
		!q.currentScope(boundScope.Rhs[0], cs.Recv()) ||
		ordinaryIteratorVariable(info, nativeVMWireStackReturn(b[4])) != w {
		return false
	}
	array, _ := ast.Unparen(word.Rhs[0]).(*ast.CompositeLit)
	if array == nil || len(array.Elts) != 2 || ordinaryWordArraySize(info.TypeOf(array)) != 2 {
		return false
	}
	_, id := q.ownerField(array.Elts[0], s)
	_, counter := q.ownerField(array.Elts[1], s)
	_, inc := q.ownerField(step.X, s)
	if id != q.scopeID || counter == nil || inc != counter || !types.Identical(counter.Type(), types.Typ[types.Int]) {
		return false
	}
	q.wordCount, q.stepWord = counter, step
	return q.variableEntry(b[3], s, cs.Params().At(0), w)
}

func (q *nativeVMAppendScopeAllocator) currentScope(x ast.Expr, recv *types.Var) bool {
	info := q.p.Info
	i, _ := ast.Unparen(x).(*ast.IndexExpr)
	if i == nil {
		return false
	}
	_, stack := q.ownerField(i.X, recv)
	n, _ := ast.Unparen(i.Index).(*ast.BinaryExpr)
	if stack == nil || n == nil || n.Op != token.SUB || !q.num(n.Y, 1) {
		return false
	}
	ln, _ := ast.Unparen(n.X).(*ast.CallExpr)
	if ln == nil || len(ln.Args) != 1 || ln.Ellipsis.IsValid() ||
		!nativeVMWireStackObject(info, ln.Fun, types.Universe.Lookup("len")) {
		return false
	}
	_, same := q.ownerField(ln.Args[0], recv)
	return same == stack
}

func (q *nativeVMAppendScopeAllocator) variableEntry(stmt ast.Stmt, scope, name, word *types.Var) bool {
	info := q.p.Info
	a := nativeVMF64Assignment(stmt, token.ASSIGN, 1, 1)
	if a == nil {
		return false
	}
	_, list := q.ownerField(a.Lhs[0], scope)
	c, _ := ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
	if list == nil || c == nil || len(c.Args) != 2 || c.Ellipsis.IsValid() ||
		!nativeVMWireStackObject(info, c.Fun, types.Universe.Lookup("append")) {
		return false
	}
	_, same := q.ownerField(c.Args[0], scope)
	address, _ := ast.Unparen(c.Args[1]).(*ast.UnaryExpr)
	if same != list || address == nil || address.Op != token.AND {
		return false
	}
	v, _ := ast.Unparen(address.X).(*ast.CompositeLit)
	if v == nil || len(v.Elts) != 3 || ordinaryIteratorVariable(info, v.Elts[0]) != name ||
		ordinaryIteratorVariable(info, v.Elts[1]) != word {
		return false
	}
	_, depth := q.ownerField(v.Elts[2], scope)
	return depth != nil && depth != q.scopeID && depth != q.wordCount &&
		types.Identical(depth.Type(), types.Typ[types.Int])
}

func (q *nativeVMAppendScopeAllocator) num(x ast.Expr, i int64) bool {
	v := q.p.Info.Types[ast.Unparen(x)].Value
	if v == nil || v.Kind() != constant.Int {
		return false
	}
	n, ok := constant.Int64Val(v)
	return ok && n == i
}

func (q *nativeVMAppendScopeAllocator) matchModifySlots() bool {
	x, info := q.producers, q.p.Info
	var scope *types.Var
	words := map[int64]*types.Var{}
	for _, s := range x.modify.owner.Body.List {
		if bind := nativeVMF64Assignment(s, token.DEFINE, 1, 1); bind != nil &&
			ast.Unparen(bind.Rhs[0]) == x.newScope {
			scope = ordinaryKeysDefined(info, bind.Lhs[0])
			continue
		}
		assign := nativeVMF64Assignment(s, token.DEFINE, 2, 2)
		if assign == nil || scope == nil {
			continue
		}
		for k, raw := range assign.Rhs {
			array, _ := ast.Unparen(raw).(*ast.CompositeLit)
			if array == nil || len(array.Elts) != 2 || ordinaryWordArraySize(info.TypeOf(array)) != 2 {
				return false
			}
			_, field := q.ownerField(array.Elts[0], scope)
			v := info.Types[ast.Unparen(array.Elts[1])].Value
			if field != q.scopeID || v == nil || v.Kind() != constant.Int {
				return false
			}
			n, ok := constant.Int64Val(v)
			word := ordinaryKeysDefined(info, assign.Lhs[k])
			if !ok || n < 0 || n >= 6 || words[n] != nil || word == nil {
				return false
			}
			words[n] = word
		}
	}
	if scope == nil || len(words) != 6 || words[3] != x.modify.slot ||
		ordinaryIteratorVariable(info, x.payload(x.pathStore)) != words[1] {
		return false
	}
	par := parentNodes(x.modify.owner.Body)
	addr, _ := par[x.modify.append].(*ast.UnaryExpr)
	call, _ := par[addr].(*ast.CallExpr)
	op, _ := q.p.Type.Scope().Lookup("opscope").(*types.Const)
	if addr == nil || call == nil || len(call.Args) == 0 || op == nil {
		return false
	}
	c := x.code(call.Args[0])
	array, _ := ast.Unparen(x.payload(c)).(*ast.CompositeLit)
	if !x.opcode(c, op) || array == nil || len(array.Elts) != 3 ||
		ordinaryWordArraySize(info.TypeOf(array)) != 3 {
		return false
	}
	_, field := q.ownerField(array.Elts[0], scope)
	if field != q.scopeID || !q.num(array.Elts[1], 6) || !q.num(array.Elts[2], 2) {
		return false
	}
	q.modifyAlloc = c
	return true
}

func (q *nativeVMAppendScopeAllocator) closedCounterUses() bool {
	p := q.p
	for _, file := range p.Files {
		par := parentNodes(file)
		for n := range ast.Preorder(file) {
			switch x := n.(type) {
			case *ast.CompositeLit:
				if types.Identical(p.Info.TypeOf(x), q.scope) && x != q.scopeCtor {
					return false
				}
			case *ast.Ident:
				obj := p.Info.Uses[x]
				if obj != q.compilerID && obj != q.scopeID && obj != q.wordCount {
					continue
				}
				if kv, _ := par[x].(*ast.KeyValueExpr); kv != nil {
					if obj != q.scopeID || par[kv] != q.scopeCtor || ast.Unparen(kv.Key) != x {
						return false
					}
					continue
				}
				s, _ := par[x].(*ast.SelectorExpr)
				if s == nil || s.Sel != x {
					return false
				}
				at := closedCallableParent(par, s)
				switch a := at.(type) {
				case *ast.AssignStmt:
					for _, e := range a.Lhs {
						if ast.Unparen(e) == s {
							return false
						}
					}
				case *ast.UnaryExpr:
					if a.Op == token.AND {
						return false
					}
				case *ast.IncDecStmt:
					if a != q.stepScope && a != q.stepWord {
						return false
					}
				}
				if obj == q.compilerID && s != q.scopeRead && at != q.stepScope {
					return false
				}
			}
		}
	}
	return true
}

type nativeVMAppendScopeReady struct {
	allocator *nativeVMAppendScopeAllocator
}

// These counters are Go machine ints. A typed position proof cannot
// justify wrapped counters, a restarted/copied state or an independent
// runtime mapping of the captured and active scope addresses.
func (q *nativeVMAppendScopeAllocator) finish(
	oneState func(*Package, types.Type, *types.Named, *ast.IncDecStmt, *ast.IncDecStmt) bool,
	runtimeAddresses func(*Package, *types.Var, *types.Var) bool,
) *nativeVMAppendScopeReady {
	if q == nil || oneState == nil || runtimeAddresses == nil ||
		!oneState(q.p, q.compiler, q.scope, q.stepScope, q.stepWord) ||
		!runtimeAddresses(q.p, q.scopeID, q.wordCount) {
		return nil
	}
	return &nativeVMAppendScopeReady{q}
}

func (q *nativeVMAppendScopeReady) ownsDistinct(p *Package, newVariable, newScope *ast.CallExpr,
	query, modify *types.Var,
) bool {
	if q == nil || q.allocator == nil || q.allocator.producers == nil {
		return false
	}
	x := q.allocator.producers
	return p == q.allocator.p && newVariable == x.newVariable && newScope == x.newScope &&
		query == x.query.slot && modify == x.modify.slot
}
