package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

type nativeVMVariableAddress struct {
	family    *nativeVMValueFamily
	index     *types.Func
	decl      *ast.FuncDecl
	recv      *types.Var
	words     *types.Var
	scopes    *types.Var
	alloc     *ast.CallExpr
	stack     *nativeVMWireStackShape
	observers map[*ast.Ident]bool
	id        *types.Var
	offset    *types.Var
	outer     *types.Var
	fail      *ast.CallExpr
}

// The real Go index loop searches by scope id along retained outer
// edges. Indexing the current word offset or current scope directly is
// not equivalent after a saved fork or a captured filter call.
func prepareNativeVMVariableAddress(family *nativeVMValueFamily) *nativeVMVariableAddress {
	if family == nil || family.wire == nil || family.wire.pkg == nil || family.wire.slotGet == nil ||
		family.wire.slotPut == nil {
		return nil
	}
	w, p := family.wire, family.wire.pkg
	_, index := w.method(w.slotPut.Index, 1)
	_, same := w.method(w.slotGet.Index, 1)
	if index == nil || same != index {
		return nil
	}
	sig, _ := index.Type().(*types.Signature)
	d := logicalDecl(p, index)
	if sig == nil || sig.Recv() == nil || sig.Params().Len() != 1 || sig.Results().Len() != 1 ||
		d == nil || d.Body == nil || len(d.Body.List) != 2 ||
		!types.Identical(sig.Recv().Type(), w.env.Type()) ||
		ordinaryWordArraySize(sig.Params().At(0).Type()) != 2 ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.Int]) {
		return nil
	}
	r := &nativeVMVariableAddress{family: family, index: index, decl: d, recv: sig.Recv(), words: sig.Params().At(0)}
	if !r.matchBody() || !r.matchAllocation() {
		return nil
	}
	return r
}

func (q *nativeVMVariableAddress) int(e ast.Expr, n int64) bool {
	v := q.family.wire.pkg.Info.Types[ast.Unparen(e)].Value
	if v == nil || v.Kind() != constant.Int {
		return false
	}
	i, ok := constant.Int64Val(v)
	return ok && i == n
}

func (q *nativeVMVariableAddress) field(e ast.Expr, recv *types.Var) *types.Var {
	s, pick := logicalSelector(q.family.wire.pkg.Info, e, types.FieldVal, recv)
	if s == nil || pick == nil || len(pick.Index()) != 1 {
		return nil
	}
	v, _ := pick.Obj().(*types.Var)
	if v == nil || v.Exported() || v.Embedded() {
		return nil
	}
	return v
}

func (q *nativeVMVariableAddress) subfield(e ast.Expr) (*types.Var, *types.Var) {
	s, _ := ast.Unparen(e).(*ast.SelectorExpr)
	if s == nil {
		return nil, nil
	}
	scope := q.field(s.X, q.recv)
	sel := q.family.wire.pkg.Info.Selections[s]
	if scope == nil || sel == nil || sel.Kind() != types.FieldVal || len(sel.Index()) != 1 {
		return nil, nil
	}
	inner, _ := sel.Obj().(*types.Var)
	return scope, inner
}

func (q *nativeVMVariableAddress) word(e ast.Expr, at int64) bool {
	x, _ := ast.Unparen(e).(*ast.IndexExpr)
	return x != nil && nativeVMWireStackRef(q.family.wire.pkg, x.X, q.words) && q.int(x.Index, at)
}

func (q *nativeVMVariableAddress) matchBody() bool {
	p := q.family.wire.pkg
	b := q.decl.Body.List
	loop, _ := b[0].(*ast.ForStmt)
	failed, _ := b[1].(*ast.ExprStmt)
	if loop == nil || loop.Post != nil || loop.Body == nil || len(loop.Body.List) != 3 || failed == nil {
		return false
	}
	enter := nativeVMF64Assignment(loop.Init, token.DEFINE, 2, 2)
	cond, _ := ast.Unparen(loop.Cond).(*ast.BinaryExpr)
	if enter == nil || cond == nil || cond.Op != token.GEQ || !q.int(cond.Y, 0) || !q.word(enter.Rhs[0], 0) {
		return false
	}
	id := ordinaryKeysDefined(p.Info, enter.Lhs[0])
	cursor := ordinaryKeysDefined(p.Info, enter.Lhs[1])
	scopeField, start := q.subfield(enter.Rhs[1])
	if id == nil || cursor == nil || scopeField == nil || start == nil ||
		!nativeVMWireStackRef(p, cond.X, cursor) {
		return false
	}
	pick := nativeVMF64Assignment(loop.Body.List[0], token.DEFINE, 1, 1)
	branch, _ := loop.Body.List[1].(*ast.IfStmt)
	bump := nativeVMF64Assignment(loop.Body.List[2], token.ASSIGN, 1, 1)
	if pick == nil || branch == nil || branch.Init != nil || branch.Else != nil || branch.Body == nil ||
		len(branch.Body.List) != 1 || bump == nil || !nativeVMWireStackRef(p, bump.Lhs[0], cursor) {
		return false
	}
	saved := ordinaryKeysDefined(p.Info, pick.Lhs[0])
	value, _ := ast.Unparen(pick.Rhs[0]).(*ast.SelectorExpr)
	if saved == nil || value == nil {
		return false
	}
	data, _ := ast.Unparen(value.X).(*ast.IndexExpr)
	selection := p.Info.Selections[value]
	if data == nil || selection == nil || selection.Kind() != types.FieldVal || len(selection.Index()) != 1 ||
		!nativeVMWireStackRef(p, data.Index, cursor) {
		return false
	}
	actualScope, backing := q.subfield(data.X)
	blockValue, _ := selection.Obj().(*types.Var)
	if actualScope != scopeField || backing == nil || blockValue == nil {
		return false
	}

	check, _ := ast.Unparen(branch.Cond).(*ast.BinaryExpr)
	total, _ := nativeVMWireStackReturn(branch.Body.List[0]).(*ast.BinaryExpr)
	if check == nil || check.Op != token.EQL || !nativeVMWireStackRef(p, check.Y, id) ||
		total == nil || total.Op != token.ADD || !q.word(total.Y, 1) {
		return false
	}
	q.id = q.field(check.X, saved)
	q.offset = q.field(total.X, saved)
	q.outer = q.field(bump.Rhs[0], saved)
	fields := map[*types.Var]bool{}
	for _, f := range []*types.Var{q.id, q.offset, q.outer} {
		if f == nil || !types.Identical(f.Type(), types.Typ[types.Int]) || fields[f] {
			return false
		}
		fields[f] = true
	}
	c, _ := ast.Unparen(failed.X).(*ast.CallExpr)
	if c == nil || c.Ellipsis.IsValid() || len(c.Args) != 1 ||
		!nativeVMWireStackObject(p.Info, c.Fun, types.Universe.Lookup("panic")) {
		return false
	}
	x := p.Info.Types[ast.Unparen(c.Args[0])].Value
	if x == nil || x.Kind() != constant.String || constant.StringVal(x) != "env.index" {
		return false
	}
	q.scopes, q.fail = scopeField, c
	// Keep the precise original stack members for comparison against
	// its constructor and all retained frame/cursor operations below.
	q.stack = &nativeVMWireStackShape{pkg: p, index: start, data: backing, value: blockValue}
	return true
}

func (q *nativeVMVariableAddress) matchAllocation() bool {
	w, p := q.family.wire, q.family.wire.pkg
	if w.scratch == nil || w.scratch.owner == nil {
		return false
	}
	ptr, _ := types.Unalias(q.scopes.Type()).(*types.Pointer)
	if ptr == nil {
		return false
	}
	named, _ := types.Unalias(ptr.Elem()).(*types.Named)
	if named == nil {
		return false
	}
	var ctor *types.Func
	for _, file := range p.Files {
		for node := range ast.Preorder(file) {
			r, _ := node.(*ast.CompositeLit)
			if r == nil || !types.Identical(p.Info.TypeOf(r), w.scratch.owner) {
				continue
			}
			operand, ok := ordinaryVMCallLiteralField(p.Info, r, q.scopes)
			if !ok || q.alloc != nil {
				return false
			}
			call, _ := ast.Unparen(operand).(*ast.CallExpr)
			if call == nil || len(call.Args) != 0 || call.Ellipsis.IsValid() {
				return false
			}
			id, _ := ast.Unparen(call.Fun).(*ast.Ident)
			ctor, _ = p.Info.Uses[id].(*types.Func)
			if ctor == nil {
				return false
			}
			q.alloc = call
		}
	}
	s := prepareNativeVMWireStackShapeObserved(p, named, ctor, q.scopeObservers)
	if s == nil || s.data != q.stack.data || s.index != q.stack.index || s.value != q.stack.value {
		return false
	}
	q.stack = s
	return true
}


func (q *nativeVMVariableAddress) scopeObservers(shape *nativeVMWireStackShape) map[*ast.Ident]bool {
	p := q.family.wire.pkg
	if shape == nil || shape.data != q.stack.data || shape.index != q.stack.index || shape.value != q.stack.value {
		return nil
	}
	approved := map[*ast.Ident]bool{}
	writes, limits, reads := 0, 0, 0
	for _, file := range p.Files {
		par := parentNodes(file)
		for node := range ast.Preorder(file) {
			s, _ := node.(*ast.SelectorExpr)
			if s == nil {
				continue
			}
			sel := p.Info.Selections[s]
			if sel == nil || sel.Kind() != types.FieldVal || len(sel.Index()) != 1 ||
				(sel.Obj() != shape.index && sel.Obj() != shape.limit && sel.Obj() != shape.data) {
				continue
			}
			scope, _ := ast.Unparen(s.X).(*ast.SelectorExpr)
			if scope == nil || p.Info.Uses[scope.Sel] != q.scopes {
				continue // source shape rejects other external backing uses
			}
			d := ordinaryIteratorEnclosingDecl(par, scope)
			_, recv := nativeInputOwner(p, d)
			if recv == nil || !types.Identical(recv.Type(), q.recv.Type()) || q.field(scope, recv) != q.scopes {
				return nil
			}
			parent := closedCallableParent(par, s)
			if x, _ := parent.(*ast.UnaryExpr); x != nil && x.Op == token.AND {
				return nil
			}
			switch sel.Obj() {
			case shape.index:
				switch x := parent.(type) {
				case *ast.AssignStmt:
					for _, lhs := range x.Lhs {
						if ast.Unparen(lhs) == s {
							if x.Tok != token.ASSIGN {
								return nil
							}
							writes++
						}
					}
				case *ast.IncDecStmt:
					return nil
				}
			case shape.limit:
				switch x := parent.(type) {
				case *ast.AssignStmt:
					for _, lhs := range x.Lhs {
						if ast.Unparen(lhs) == s {
							return nil
						}
					}
				case *ast.IncDecStmt:
					return nil
				}
				limits++
			case shape.data:
				index, _ := parent.(*ast.IndexExpr)
				if index == nil || ast.Unparen(index.X) != s ||
					!types.Identical(p.Info.TypeOf(index.Index), types.Typ[types.Int]) {
					return nil
				}
				value, _ := closedCallableParent(par, index).(*ast.SelectorExpr)
				if value == nil || ast.Unparen(value.X) != index || p.Info.Uses[value.Sel] != shape.value {
					return nil
				}
				switch x := closedCallableParent(par, value).(type) {
				case *ast.UnaryExpr:
					if x.Op == token.AND {
						return nil
					}
				case *ast.IncDecStmt:
					return nil
				case *ast.AssignStmt:
					for _, lhs := range x.Lhs {
						if ast.Unparen(lhs) == value {
							return nil
						}
					}
				}
				approved[value.Sel] = true
				reads++
			}
			approved[s.Sel] = true
		}
	}
	if writes != 2 || limits != 1 || reads != 2 {
		return nil
	}
	q.observers = approved
	return approved
}

type nativeVMVariableAddressReady struct {
	role *nativeVMVariableAddress
	allocator *nativeVMAppendScopeAllocator
}

// The final role binds the actual scope stack (including its save,
// restore, cursor updates, frame pushes and emitted payload) and the
// original invariant-failure statement, not a default integer answer.
func (q *nativeVMVariableAddress) finish(a *nativeVMAppendScopeAllocator,
	liveScope func(*Package, *types.Var, *ast.CallExpr, *nativeVMWireStackShape, map[*ast.Ident]bool, *types.Var, *types.Var, *types.Var) bool,
	panicRole func(*Package, *ast.CallExpr) bool,
) *nativeVMVariableAddressReady {
	if q == nil || a == nil || a.producers == nil || a.producers.values != q.family ||
		q.stack == nil || q.observers == nil || liveScope == nil || panicRole == nil ||
		!liveScope(q.family.wire.pkg, q.scopes, q.alloc, q.stack, q.observers, q.id, q.offset, q.outer) ||
		!panicRole(q.family.wire.pkg, q.fail) {
		return nil
	}
	return &nativeVMVariableAddressReady{q, a}
}

func (q *nativeVMVariableAddressReady) ownsRuntimeAddresses(p *Package, compilerScopeID, compilerSlot *types.Var) bool {
	return q != nil && q.allocator != nil && q.role != nil && p == q.allocator.p &&
		compilerScopeID == q.allocator.scopeID && compilerSlot == q.allocator.wordCount
}

// The original nonescaping lookup can keep a shared stack handle only
// after the live-scope proof excludes replacement/reentry throughout the
// lookup. word and recv are already lowered actual source operands.
func (q *nativeVMVariableAddressReady) render(p *Package, fn *types.Func, recv, word, actualPanic string) string {
	if q == nil || q.role == nil || q.role.family.wire.pkg != p || q.role.index != fn ||
		recv == "" || word == "" || actualPanic == "" {
		return ""
	}
	r := q.role
	return fmt.Sprintf("{ let (_g_env, _g_word) = (%s, %s); "+
		"let _g_scopes = _g_env.with(|e| e.%s.clone()); "+
		"let mut _g_cursor = _g_scopes.with(|s| s.current_index()); "+
		"loop { if _g_cursor < 0 { %s; } "+
		"let _g_scope = _g_scopes.with(|s| s.value_at(_g_cursor)); "+
		"if _g_scope.%s == _g_word[0] { break _g_scope.%s.wrapping_add(_g_word[1]); } "+
		"_g_cursor = _g_scope.%s; } }",
		recv, word, name(r.scopes.Name()), actualPanic, name(r.id.Name()), name(r.offset.Name()), name(r.outer.Name()))
}
