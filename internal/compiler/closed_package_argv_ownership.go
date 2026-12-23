package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

type closedArgvFreshSlice struct {
	v       *types.Var
	results map[int]bool
}

func (p *closedArgvPackage) argvBuiltin(call *ast.CallExpr, name string) bool {
	if call == nil {
		return false
	}
	id, ok := ast.Unparen(call.Fun).(*ast.Ident)
	return ok && p.p.Info.Uses[id] == types.Universe.Lookup(name)
}

func (p *closedArgvPackage) argvVariable(e ast.Expr) *types.Var {
	id, ok := ast.Unparen(e).(*ast.Ident)
	if !ok {
		return nil
	}
	v, _ := p.p.Info.Uses[id].(*types.Var)
	return v
}

func (p *closedArgvPackage) argvExpressionOwner(x ast.Expr) (ast.Expr, ast.Node) {
	for node := p.parents[x]; node != nil; node = p.parents[x] {
		if parens, ok := node.(*ast.ParenExpr); ok {
			x = parens
			continue
		}
		return x, node
	}
	return x, nil
}

func (p *closedArgvPackage) argvEnclosingFunction(n ast.Node) *ast.FuncDecl {
	for parent := p.parents[n]; parent != nil; parent = p.parents[parent] {
		switch item := parent.(type) {
		case *ast.FuncLit:
			return nil
		case *ast.FuncDecl:
			return item
		}
	}
	return nil
}

func (p *closedArgvPackage) argvOwnedAppend(a *ast.AssignStmt, v *types.Var) *ast.CallExpr {
	if a == nil || v == nil || a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 ||
		p.argvVariable(a.Lhs[0]) != v {
		return nil
	}
	call, _ := ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
	if !p.argvBuiltin(call, "append") || len(call.Args) < 1 || p.argvVariable(call.Args[0]) != v {
		return nil
	}
	return call
}

// A result owns its slice backing if the local header begins at a fresh
// make and all of its updates are self-append. It may be returned directly,
// but must not be passed or captured. Only explicitly returned fresh or
// nil results enter the summary; there is no assumption about cap(arg).
func (p *closedArgvPackage) argvFreshSlice(fn *ast.FuncDecl) *closedArgvFreshSlice {
	if fn == nil || fn.Body == nil || len(fn.Body.List) == 0 {
		return nil
	}
	first, ok := fn.Body.List[0].(*ast.AssignStmt)
	if !ok || first.Tok != token.DEFINE || len(first.Lhs) != 1 || len(first.Rhs) != 1 {
		return nil
	}
	id, _ := first.Lhs[0].(*ast.Ident)
	v, _ := p.p.Info.Defs[id].(*types.Var)
	makeCall, _ := ast.Unparen(first.Rhs[0]).(*ast.CallExpr)
	if v == nil || !processStringSliceType(v.Type()) || !p.argvBuiltin(makeCall, "make") ||
		makeCall.Ellipsis.IsValid() || len(makeCall.Args) != 3 {
		return nil
	}
	length := p.p.Info.Types[ast.Unparen(makeCall.Args[1])].Value
	if length == nil || length.Kind() != constant.Int || constant.Sign(length) != 0 {
		return nil
	}
	for id, object := range p.p.Info.Uses {
		if object != v {
			continue
		}
		if p.argvEnclosingFunction(id) != fn {
			return nil
		}
		x, context := p.argvExpressionOwner(id)
		switch use := context.(type) {
		case *ast.ReturnStmt:
			continue
		case *ast.AssignStmt:
			if p.argvOwnedAppend(use, v) != nil && use.Lhs[0] == x {
				continue
			}
		case *ast.CallExpr:
			if p.argvBuiltin(use, "len") && len(use.Args) == 1 && use.Args[0] == x {
				continue
			}
			y, parent := p.argvExpressionOwner(use)
			a, _ := parent.(*ast.AssignStmt)
			if p.argvOwnedAppend(a, v) == use && use.Args[0] == x && a.Rhs[0] == y {
				continue
			}
		}
		return nil
	}

	object, _ := p.p.Info.Defs[fn.Name].(*types.Func)
	if object == nil {
		return nil
	}
	sig, _ := object.Type().(*types.Signature)
	if sig == nil {
		return nil
	}
	slots := make(map[int]bool)
	seen := make(map[int]bool)
	for i := 0; i < sig.Results().Len(); i++ {
		if processStringSliceType(sig.Results().At(i).Type()) {
			slots[i] = true
		}
	}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if _, local := n.(*ast.FuncLit); local {
			return false
		}
		ret, ok := n.(*ast.ReturnStmt)
		if !ok {
			return true
		}
		for i := range slots {
			if len(ret.Results) != sig.Results().Len() {
				delete(slots, i)
				continue
			}
			r := ret.Results[i]
			if p.argvVariable(r) == v {
				seen[i] = true
			} else if !p.p.Info.Types[ast.Unparen(r)].IsNil() {
				delete(slots, i)
			}
		}
		return true
	})
	for i := range slots {
		if !seen[i] {
			delete(slots, i)
		}
	}
	return &closedArgvFreshSlice{v: v, results: slots}
}

func (q *closedArgvProof) argvFresh(f closedArgvFunction) *closedArgvFreshSlice {
	if q.fresh == nil {
		q.fresh = make(map[*ast.FuncDecl]*closedArgvFreshSlice)
	}
	if result, checked := q.fresh[f.decl]; checked {
		return result
	}
	result := f.owner.argvFreshSlice(f.decl)
	q.fresh[f.decl] = result
	return result
}

func (q *closedArgvProof) argvCopiedIntoFresh(p *closedArgvPackage, call *ast.CallExpr, x ast.Node) bool {
	if !p.argvBuiltin(call, "append") || !call.Ellipsis.IsValid() || len(call.Args) != 2 ||
		call.Args[1] != x {
		return false
	}
	fn := p.argvEnclosingFunction(call)
	if fn == nil {
		return false
	}
	fresh := q.argvFresh(closedArgvFunction{p, fn})
	if fresh == nil {
		return false
	}
	y, parent := p.argvExpressionOwner(call)
	a, _ := parent.(*ast.AssignStmt)
	return p.argvOwnedAppend(a, fresh.v) == call && a.Rhs[0] == y
}

// Skip uses of the old parameter only after a direct top-level assignment
// from a locally proven fresh result. Without goto, every reached source
// statement after that assignment has executed the rebinding; the RHS is
// still checked as a use of the old header. Other left sides must be plain
// identifiers, so assignment does not also index through the old header.
func (q *closedArgvProof) argvFreshRebind(f closedArgvFunction, variable *types.Var) (*ast.Ident, token.Pos) {
	p := f.owner
	for _, stmt := range f.decl.Body.List {
		a, ok := stmt.(*ast.AssignStmt)
		if !ok || a.Tok != token.ASSIGN || len(a.Rhs) != 1 || len(a.Lhs) == 0 {
			continue
		}
		left, ok := a.Lhs[0].(*ast.Ident)
		if !ok || p.p.Info.Uses[left] != variable {
			continue
		}
		allSimple := true
		for _, dst := range a.Lhs[1:] {
			id, ok := dst.(*ast.Ident)
			if !ok || p.p.Info.Uses[id] == variable {
				allSimple = false
				break
			}
		}
		call, _ := ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
		if !allSimple || call == nil || call.Ellipsis.IsValid() {
			return nil, token.NoPos
		}
		var target *types.Func
		switch x := ast.Unparen(call.Fun).(type) {
		case *ast.Ident:
			target, _ = p.p.Info.Uses[x].(*types.Func)
		case *ast.SelectorExpr:
			if p.p.Info.Selections[x] == nil {
				target, _ = p.p.Info.Uses[x.Sel].(*types.Func)
			}
		}
		d := q.functions[target]
		if d.owner == nil {
			return nil, token.NoPos
		}
		sig, _ := target.Type().(*types.Signature)
		if sig == nil || sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 0 ||
			sig.Params().Len() != len(call.Args) || sig.Results().Len() != len(a.Lhs) {
			return nil, token.NoPos
		}
		fresh := q.argvFresh(d)
		if fresh == nil || !fresh.results[0] {
			return nil, token.NoPos
		}
		hasGoto := false
		ast.Inspect(f.decl.Body, func(n ast.Node) bool {
			if b, ok := n.(*ast.BranchStmt); ok && b.Tok == token.GOTO {
				hasGoto = true
			}
			return !hasGoto
		})
		if !hasGoto {
			return left, a.End()
		}
		return nil, token.NoPos
	}
	return nil, token.NoPos
}
