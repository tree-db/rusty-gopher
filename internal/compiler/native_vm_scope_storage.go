package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

type nativeVMScopeExpr struct {
	receiver *types.Var
	method   string
	index    ast.Expr
	fn       *types.Func
}

type nativeVMScopeStorage struct {
	addr   *nativeVMVariableAddress
	stack  *nativeVMStackEmitter
	exprs  map[ast.Expr]nativeVMScopeExpr
	writes map[*ast.AssignStmt]nativeVMScopeExpr
}

// Scope frames are not Go Data. This binds every use of the one real
// env.scopes field to the existing generic indexed-stack runtime with
// its actual original scope record as T.
func prepareNativeVMScopeStorage(addr *nativeVMVariableAddress, stack *nativeVMStackEmitter) *nativeVMScopeStorage {
	if addr == nil || addr.family == nil || addr.stack == nil || addr.alloc == nil ||
		stack == nil || stack.forks == nil || stack.forks.values == nil || stack.forks.values.family != addr.family {
		return nil
	}
	p := addr.family.wire.pkg
	q := &nativeVMScopeStorage{addr, stack, make(map[ast.Expr]nativeVMScopeExpr), make(map[*ast.AssignStmt]nativeVMScopeExpr)}
	for _, f := range p.Files {
		parents := parentNodes(f)
		for n := range ast.Preorder(f) {
			id, _ := n.(*ast.Ident)
			if id == nil || p.Info.Uses[id] != addr.scopes {
				continue
			}
			s, _ := closedCallableParent(parents, id).(*ast.SelectorExpr)
			if s == nil {
				kv, _ := closedCallableParent(parents, id).(*ast.KeyValueExpr)
				if kv == nil || ast.Unparen(kv.Key) != id || ast.Unparen(kv.Value) != addr.alloc {
					return nil
				}
				continue
			}
			host := ordinaryIteratorVariable(p.Info, s.X)
			if s.Sel != id || host == nil || !types.Identical(host.Type(), addr.recv.Type()) ||
				nativeVMEntryDirectField(p, s, host) != addr.scopes {
				return nil
			}
			op, _ := closedCallableParent(parents, s).(*ast.SelectorExpr)
			if op == nil || ast.Unparen(op.X) != s {
				return nil // a standalone alias/whole pointer observation
			}
			sel := p.Info.Selections[op]
			if sel == nil || len(sel.Index()) != 1 {
				return nil
			}
			if sel.Kind() == types.MethodVal {
				fn, _ := sel.Obj().(*types.Func)
				call, _ := closedCallableParent(parents, op).(*ast.CallExpr)
				if call == nil || ast.Unparen(call.Fun) != op || call.Ellipsis.IsValid() {
					return nil
				}
				kind := addr.stack.methods[fn]
				switch kind {
				case "push", "pop", "empty", "save", "restore":
				default:
					return nil
				}
				if len(call.Args) != fn.Type().(*types.Signature).Params().Len() {
					return nil
				}
				q.exprs[call] = nativeVMScopeExpr{receiver: host, method: kind, fn: fn}
				continue
			}
			if sel.Kind() != types.FieldVal || !addr.observers[op.Sel] {
				return nil
			}
			switch sel.Obj() {
			case addr.stack.index:
				a, _ := closedCallableParent(parents, op).(*ast.AssignStmt)
				write := false
				if a != nil {
					for j, lhs := range a.Lhs {
						if ast.Unparen(lhs) != op {
							continue
						}
						write = true
						if a.Tok != token.ASSIGN || q.writes[a].receiver != nil || len(a.Rhs) != 1 {
							return nil
						}
						if len(a.Lhs) == 1 {
							// This is the actual freshly read integer cursor;
							// it cannot read/replace a stack header or execute Go.
							src := ordinaryIteratorVariable(p.Info, a.Rhs[0])
							if src == nil || !types.Identical(src.Type(), types.Typ[types.Int]) {
								return nil
							}
						} else {
							tup, _ := p.Info.TypeOf(a.Rhs[0]).(*types.Tuple)
							pc := ordinaryIteratorVariable(p.Info, a.Lhs[0])
							if j != 1 || len(a.Lhs) != 2 || pc == nil ||
								!types.Identical(pc.Type(), types.Typ[types.Int]) || tup == nil || tup.Len() != 2 ||
								!types.Identical(tup.At(0).Type(), pc.Type()) ||
								!types.Identical(tup.At(1).Type(), types.Typ[types.Int]) {
								return nil
							}
						}
						q.writes[a] = nativeVMScopeExpr{receiver: host}
					}
				}
				if !write {
					q.exprs[op] = nativeVMScopeExpr{receiver: host, method: "current_index"}
				}
			case addr.stack.limit:
				q.exprs[op] = nativeVMScopeExpr{receiver: host, method: "saved_limit"}
			case addr.stack.data:
				i, _ := closedCallableParent(parents, op).(*ast.IndexExpr)
				if i == nil {
					return nil
				}
				v, _ := closedCallableParent(parents, i).(*ast.SelectorExpr)
				if v == nil || !addr.observers[v.Sel] || p.Info.Uses[v.Sel] != addr.stack.value {
					return nil
				}
				q.exprs[v] = nativeVMScopeExpr{receiver: host, method: "value_at", index: i.Index}
			default:
				return nil
			}
		}
	}
	if len(q.writes) != 2 || len(q.exprs) == 0 {
		return nil
	}
	return q
}

func (q *nativeVMScopeStorage) ownsScope(p *Package, field *types.Var, ctor *ast.CallExpr,
	shape *nativeVMWireStackShape, observers map[*ast.Ident]bool, id, offset, outer *types.Var) bool {
	if q == nil || q.addr == nil || q.addr.family.wire.pkg != p || q.addr.scopes != field ||
		q.addr.alloc != ctor || q.addr.stack != shape || q.addr.id != id || q.addr.offset != offset ||
		q.addr.outer != outer || len(q.addr.observers) != len(observers) {
		return false
	}
	for held := range q.addr.observers {
		if !observers[held] {
			return false
		}
	}
	return true
}

func (q *nativeVMScopeStorage) active(e Emitter) bool {
	return q != nil && q.stack.active(e.c) && e.p == q.addr.family.wire.pkg && !e.test && e.genericName == ""
}

func (q *nativeVMScopeStorage) field(e Emitter, source *ast.Field) string {
	if !q.active(e) || source == nil || len(source.Names) != 1 || e.p.Info.Defs[source.Names[0]] != q.addr.scopes {
		return ""
	}
	ty := e.valueType(q.addr.stack.value.Type(), source)
	e.c.usesPtr = true
	return "crate::go_ptr::Ptr<" + nativeVMWireStackRustModule + "::RetainedStack<" + ty + ">>"
}

func (q *nativeVMScopeStorage) handle(e Emitter, recv *types.Var) string {
	if recv == nil || e.slots[recv] || e.ptrElem(recv.Type()) == nil {
		return ""
	}
	e.c.usesPtr = true
	return e.object(recv, recv.Name()) + ".with(|e| e." + name(q.addr.scopes.Name()) + ".clone())"
}

func (q *nativeVMScopeStorage) expr(e Emitter, expr ast.Expr) string {
	if !q.active(e) {
		return ""
	}
	x := ast.Unparen(expr)
	if x == q.addr.alloc {
		e.c.usesPtr = true
		return "crate::go_ptr::Ptr::new(" + nativeVMWireStackRustModule + "::RetainedStack::new())"
	}
	op := q.exprs[x]
	host := q.handle(e, op.receiver)
	if host == "" {
		return ""
	}
	switch op.method {
	case "value_at":
		// The record pointer cannot change in this closed body. Still
		// evaluate the original Go index once, without any live borrow.
		at := e.eval(op.index, types.Typ[types.Int])
		return "{ let _g_scope = " + host + "; let _g_index = " + at +
			"; _g_scope.with(|s| s.value_at(_g_index)) }"
	case "empty", "current_index", "saved_limit":
		return host + ".with(|s| s." + op.method + "())"
	case "pop", "save":
		return host + ".with_mut(|s| s." + op.method + "())"
	case "push":
		call := x.(*ast.CallExpr)
		n := e.eval(call.Args[0], op.fn.Type().(*types.Signature).Params().At(0).Type())
		return "{ let (_g_scope, _g_frame) = (" + host + ", " + n +
			"); _g_scope.with_mut(|s| s.push(_g_frame)) }"
	case "restore":
		call := x.(*ast.CallExpr)
		index := e.eval(call.Args[0], types.Typ[types.Int])
		limit := e.eval(call.Args[1], types.Typ[types.Int])
		return "{ let (_g_scope, _g_index, _g_limit) = (" + host + ", " + index + ", " + limit +
			"); _g_scope.with_mut(|s| s.restore(_g_index, _g_limit)) }"
	}
	return ""
}

func (q *nativeVMScopeStorage) write(e Emitter, stmt *ast.AssignStmt) string {
	if !q.active(e) || stmt == nil {
		return ""
	}
	host := q.handle(e, q.writes[stmt].receiver)
	if host == "" {
		return ""
	}
	if len(stmt.Lhs) == 1 {
		n := e.eval(stmt.Rhs[0], types.Typ[types.Int])
		return "{ let (_g_scope, _g_index) = (" + host + ", " + n +
			"); _g_scope.with_mut(|s| s.set_current_index(_g_index)); }\n"
	}
	pc := ordinaryIteratorVariable(e.p.Info, stmt.Lhs[0])
	if pc == nil || e.slots[pc] {
		return ""
	}
	tuple := e.tupleValues(stmt.Rhs, []types.Type{types.Typ[types.Int], types.Typ[types.Int]}, stmt)
	return "{ let _g_scopes = " + host + "; let (_g_pc, _g_saved) = " + tuple + "; " +
		e.lhs(stmt.Lhs[0]) + " = _g_pc; _g_scopes.with_mut(|s| s.set_current_index(_g_saved)); }\n"
}
