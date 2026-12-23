package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

type liveReceiverDefer struct {
	stmt     *ast.DeferStmt
	at       int
	recv     *ast.Ident
	receiver *types.Var
	stores   *ast.AssignStmt
	fields   [2]*types.Var
	values   [2]types.Type
}

func liveReceiverScalar(t types.Type) bool {
	return types.Identical(t, types.Typ[types.Int]) || types.Identical(t, types.Typ[types.Bool])
}

func liveReceiverField(info *types.Info, receiver *types.Var, x ast.Expr) (*ast.Ident, *types.Var) {
	s, _ := ast.Unparen(x).(*ast.SelectorExpr)
	if s == nil {
		return nil, nil
	}
	id, _ := ast.Unparen(s.X).(*ast.Ident)
	sel := info.Selections[s]
	if id == nil || info.ObjectOf(id) != receiver || sel == nil ||
		sel.Kind() != types.FieldVal || len(sel.Index()) != 1 || !sel.Indirect() ||
		!types.Identical(sel.Recv(), receiver.Type()) {
		return nil, nil
	}
	field, _ := sel.Obj().(*types.Var)
	if field == nil || !field.IsField() || field.Name() == "_" || !liveReceiverScalar(field.Type()) {
		return nil, nil
	}
	return id, field
}

// The initial, already executed direct field read proves the same
// un-rebound receiver nonnil. The deferred body only reads live builtin
// scalar locals and stores two distinct scalar fields on that receiver.
// There is no deferred pointer dereference that can introduce a new panic.
func planLiveReceiverDefer(p *Package, fn *ast.FuncDecl) *liveReceiverDefer {
	if p == nil || p.Info == nil || fn == nil || fn.Body == nil || fn.Recv == nil {
		return nil
	}
	info := p.Info
	obj, _ := info.Defs[fn.Name].(*types.Func)
	if obj == nil || obj.Pkg() != p.Type {
		return nil
	}
	sig, _ := obj.Type().(*types.Signature)
	if sig == nil || sig.Recv() == nil || sig.RecvTypeParams().Len() != 0 {
		return nil
	}
	for i := 0; i < sig.Results().Len(); i++ {
		if sig.Results().At(i).Name() != "" {
			return nil // named-result cleanup has a separate frame
		}
	}
	recv := sig.Recv()
	ptr, _ := recv.Type().(*types.Pointer)
	if ptr == nil {
		return nil
	}
	host, _ := ptr.Elem().(*types.Named)
	if host == nil || host.Obj().Pkg() != p.Type || host.Obj().Parent() != p.Type.Scope() ||
		host.TypeParams().Len() != 0 {
		return nil
	}
	if _, ok := host.Underlying().(*types.Struct); !ok {
		return nil
	}
	var plan *liveReceiverDefer
	proved := false
	for i, stmt := range fn.Body.List {
		switch s := stmt.(type) {
		case *ast.AssignStmt:
			if plan == nil && s.Tok == token.DEFINE && len(s.Lhs) == len(s.Rhs) {
				for j, rhs := range s.Rhs {
					id, _ := ast.Unparen(s.Lhs[j]).(*ast.Ident)
					// Require the evaluated read to initialize a real
					// fresh binding, not a discarded blank target.
					if id == nil || id.Name == "_" || info.Defs[id] == nil {
						continue
					}
					if _, field := liveReceiverField(info, recv, rhs); field != nil {
						proved = true
					}
				}
			}
		case *ast.DeferStmt:
			if !proved || plan != nil {
				return nil
			}
			lit := directVoidFunctionLiteral(s.Call)
			if lit == nil || len(lit.Body.List) != 1 {
				return nil
			}
			store, _ := lit.Body.List[0].(*ast.AssignStmt)
			if store == nil || store.Tok != token.ASSIGN || len(store.Lhs) != 2 || len(store.Rhs) != 2 {
				return nil
			}
			plan = &liveReceiverDefer{stmt: s, at: i, receiver: recv, stores: store}
			for j, lhs := range store.Lhs {
				id, field := liveReceiverField(info, recv, lhs)
				if field == nil || (j != 0 && field == plan.fields[0]) {
					return nil
				}
				plan.recv, plan.fields[j], plan.values[j] = id, field, field.Type()
			}
		}
	}
	if plan == nil {
		return nil
	}
	upvars := map[*types.Var]bool{}
	for _, expr := range plan.stores.Rhs {
		x := ast.Unparen(expr)
		tv := info.Types[x]
		if tv.Value != nil && liveReceiverScalar(types.Default(tv.Type)) {
			continue
		}
		id, _ := x.(*ast.Ident)
		if id == nil {
			return nil
		}
		v, _ := info.Uses[id].(*types.Var)
		if v == nil || v.Pkg() != p.Type || v.Parent() == p.Type.Scope() ||
			v.Pos() <= fn.Pos() || v.Pos() >= plan.stmt.Pos() || !liveReceiverScalar(v.Type()) {
			return nil
		}
		upvars[v] = true
	}
	valid := len(upvars) != 0
	local := func(x ast.Expr) *types.Var {
		id, _ := ast.Unparen(x).(*ast.Ident)
		if id == nil {
			return nil
		}
		v, _ := info.ObjectOf(id).(*types.Var)
		return v
	}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if !valid {
			return false
		}
		switch node := n.(type) {
		case *ast.GoStmt:
			valid = false // no concurrent use of the receiver or its live locals
		case *ast.DeferStmt:
			valid = node == plan.stmt
		case *ast.AssignStmt:
			for _, lhs := range node.Lhs {
				valid = valid && local(lhs) != recv
			}
		case *ast.RangeStmt:
			valid = local(node.Key) != recv && local(node.Value) != recv
		case *ast.UnaryExpr:
			if node.Op == token.AND {
				v := local(node.X)
				valid = v != recv && !upvars[v]
			}
		case *ast.CallExpr:
			if id, _ := ast.Unparen(node.Fun).(*ast.Ident); id != nil {
				valid = info.Uses[id] != types.Universe.Lookup("recover")
			}
		case *ast.BranchStmt:
			if node.Tok == token.GOTO {
				target, _ := info.Uses[node.Label].(*types.Label)
				valid = target != nil && node.Pos() > plan.stmt.End() && target.Pos() > plan.stmt.End()
			}
		}
		return valid
	})
	if !valid {
		return nil
	}
	return plan
}

func (e Emitter) liveReceiverDeferPlan(f *ast.FuncDecl) *liveReceiverDefer {
	plan := e.c.staticDeferFrames[f].liveReceiver
	if plan == nil || !e.production() || e.genericName != "" || e.c.stdlibCallAudit != nil {
		return nil
	}
	if e.ptrElem(plan.receiver.Type()) == nil || e.recursivePointer(plan.receiver.Type()) != nil || e.slots[plan.receiver] {
		return nil
	}
	return plan
}

func (e Emitter) emitLiveReceiverDefer(body *ast.BlockStmt, plan *liveReceiverDefer, ret types.Type) string {
	prefix := e.seq(body.List[:plan.at], ret)
	suffix := &ast.BlockStmt{Lbrace: body.Lbrace, List: body.List[plan.at+1:], Rbrace: body.Rbrace}
	tail := e.emitLexicalLoopRestart(suffix, ret)
	if tail == "" {
		tail = e.seq(suffix.List, ret) + terminalSwitchTail(suffix, ret != nil)
	}
	value := e.eval(plan.recv, plan.receiver.Type())
	pair := e.tupleValues(plan.stores.Rhs, plan.values[:], plan.stores)
	e.c.usesStaticDefers, e.c.staticDeferProduction = true, true
	return prefix + "let _rg_defer_receiver = " + value + ";\n" +
		"let _rg_defer_result = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {\n" +
		tail + "}));\n" +
		"let (_rg_defer_v0, _rg_defer_v1) = " + pair + ";\n" +
		fmt.Sprintf("_rg_defer_receiver.with_mut(|r| { r.%s = _rg_defer_v0; r.%s = _rg_defer_v1; });\n",
			name(plan.fields[0].Name()), name(plan.fields[1].Name())) +
		"match _rg_defer_result { Ok(value) => value, Err(panic) => std::panic::resume_unwind(panic) }\n"
}
