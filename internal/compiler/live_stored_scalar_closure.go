package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// In a closed zero-argument local closure, read-only scalar captures can
// arrive as explicit inputs at each direct call. This observes the current
// Go binding, not the value at declaration, without freezing a Rust borrow
// over intervening writes. Never use this plan for an escaped, deferred,
// nested, recursive, or callback-valued use of the closure.
func (e Emitter) admitLiveStoredScalarClosure(parent *ast.FuncDecl, stored *types.Var, lit *ast.FuncLit, captures []*types.Var) bool {
	if !e.production() || e.genericName != "" || e.recursiveLocal != nil || e.typedRecover != nil || e.staticDefers ||
		len(captures) == 0 || len(captures) > 16 {
		return false
	}
	sig, ok := e.p.Info.TypeOf(lit).(*types.Signature)
	if !ok || sig.Variadic() || sig.Params().Len() != 0 || sig.Results().Len() > 1 {
		return false
	}
	if sig.Results().Len() == 1 {
		result := sig.Results().At(0)
		if result.Name() != "" || !liveStoredClosureScalar(result.Type()) {
			return false
		}
	}
	allowed := map[*types.Var]bool{}
	for _, v := range captures {
		if v.Pkg() != e.p.Type || v.Parent() == nil || v.Parent() == e.p.Type.Scope() || e.slots[v] || e.arraySlots[v] ||
			!liveStoredClosureScalar(v.Type()) {
			return false
		}
		allowed[v] = true
	}
	if !e.liveStoredClosureBody(lit.Body, allowed) {
		return false
	}
	// The existing lexical census already rejects escaping references.
	// This added check ensures that call-time scalar inputs are never
	// smuggled into a different invocation context.
	ordinary := true
	ast.Inspect(parent.Body, func(n ast.Node) bool {
		var subtree ast.Node
		switch x := n.(type) {
		case *ast.FuncLit:
			subtree = x.Body
		case *ast.GoStmt:
			subtree = x.Call
		case *ast.DeferStmt:
			subtree = x.Call
		}
		if subtree != nil {
			ast.Inspect(subtree, func(c ast.Node) bool {
				if id, ok := c.(*ast.Ident); ok && e.p.Info.Uses[id] == stored {
					ordinary = false
				}
				return ordinary
			})
			return false
		}
		if id, ok := n.(*ast.Ident); ok && e.p.Info.Uses[id] == stored {
			// The legacy Rust layout names locals by spelling. A
			// synthetic read at the call must resolve the same
			// lexically live binding that the closure captured.
			scope := e.p.Type.Scope().Innermost(id.Pos())
			if scope == nil {
				ordinary = false
				return false
			}
			for _, input := range captures {
				if _, obj := scope.LookupParent(input.Name(), id.Pos()); obj != input {
					ordinary = false
					break
				}
			}
		}
		return ordinary
	})
	return ordinary
}

func liveStoredClosureScalar(t types.Type) bool {
	b, ok := t.(*types.Basic)
	return ok && b.Kind() != types.Uintptr &&
		b.Info()&(types.IsInteger|types.IsBoolean) != 0
}

func (e Emitter) liveStoredClosureExpr(x ast.Expr, permitted map[*types.Var]bool) bool {
	if x == nil || !liveStoredClosureScalar(e.p.Info.TypeOf(x)) {
		return false
	}
	if e.p.Info.Types[x].Value != nil {
		return true
	}
	switch v := ast.Unparen(x).(type) {
	case *ast.Ident:
		obj, _ := e.p.Info.Uses[v].(*types.Var)
		return permitted[obj]
	case *ast.UnaryExpr:
		switch v.Op {
		case token.ADD, token.SUB, token.XOR, token.NOT:
			return e.liveStoredClosureExpr(v.X, permitted)
		}
	case *ast.BinaryExpr:
		switch v.Op {
		case token.ADD, token.SUB, token.MUL, token.AND, token.OR, token.XOR, token.AND_NOT,
			token.LAND, token.LOR, token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ:
			return e.liveStoredClosureExpr(v.X, permitted) && e.liveStoredClosureExpr(v.Y, permitted)
		}
	}
	return false
}

func (e Emitter) liveStoredClosureBody(stmt ast.Stmt, permitted map[*types.Var]bool) bool {
	switch s := stmt.(type) {
	case *ast.BlockStmt:
		for _, child := range s.List {
			if !e.liveStoredClosureBody(child, permitted) {
				return false
			}
		}
		return true
	case *ast.IfStmt:
		return s.Init == nil && e.liveStoredClosureExpr(s.Cond, permitted) &&
			e.liveStoredClosureBody(s.Body, permitted) &&
			(s.Else == nil || e.liveStoredClosureBody(s.Else, permitted))
	case *ast.ReturnStmt:
		return len(s.Results) == 0 || len(s.Results) == 1 && e.liveStoredClosureExpr(s.Results[0], permitted)
	case *ast.ExprStmt:
		call, ok := ast.Unparen(s.X).(*ast.CallExpr)
		if !ok || call.Ellipsis.IsValid() || !e.recoverBuiltin(call, "panic", 1) {
			return false
		}
		v, ok := ast.Unparen(call.Args[0]).(*ast.BasicLit)
		return ok && v.Kind == token.STRING
	}
	return false
}
