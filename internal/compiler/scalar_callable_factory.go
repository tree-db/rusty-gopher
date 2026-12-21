package compiler

import (
	"go/ast"
	"go/types"
)

// A returned noncapturing callable needs a function-pointer ABI rather than
// the in-place scalar expression used for an immediately invoked literal.
// Restrict the ABI to complete zero-argument chains: there is no general Go
// function storage, nil function behavior, or closure environment here.
const maxScalarCallableStages = 8

type scalarCallableFactory struct {
	stages int
	result *types.Basic
	leaf   ast.Expr
}

func soleCallableReturn(body *ast.BlockStmt) ast.Expr {
	if body == nil || len(body.List) != 1 {
		return nil
	}
	ret, _ := body.List[0].(*ast.ReturnStmt)
	if ret == nil || len(ret.Results) != 1 {
		return nil
	}
	return ast.Unparen(ret.Results[0])
}

func scalarCallableFactoryDecl(p *Package, f *ast.FuncDecl, sig *types.Signature) *scalarCallableFactory {
	if ast.IsExported(f.Name.Name) || sig.Recv() != nil || sig.Variadic() ||
		sig.Params().Len() != 0 || sig.Results().Len() != 1 || sig.Results().At(0).Name() != "" {
		return nil
	}
	expr := soleCallableReturn(f.Body)
	want := sig.Results().At(0).Type()
	for stages := 0; expr != nil && stages <= maxScalarCallableStages; stages++ {
		if result, ok := want.(*types.Basic); ok {
			if stages == 0 || !genericScalar(result) ||
				result.Info()&(types.IsBoolean|types.IsInteger|types.IsString) == 0 ||
				!scalarCallableTerminal(p, expr, result) {
				return nil
			}
			return &scalarCallableFactory{stages: stages, result: result, leaf: expr}
		}
		lit, ok := expr.(*ast.FuncLit)
		result, _ := want.(*types.Signature)
		if !ok || result == nil || result.Recv() != nil || result.TypeParams().Len() != 0 ||
			result.Variadic() || result.Params().Len() != 0 || result.Results().Len() != 1 ||
			!types.Identical(p.Info.TypeOf(lit), result) {
			return nil
		}
		declared, _ := p.Info.TypeOf(lit).(*types.Signature)
		if declared.Results().At(0).Name() != "" {
			return nil
		}
		expr = soleCallableReturn(lit.Body)
		want = result.Results().At(0).Type()
	}
	return nil
}

func scalarCallableTerminal(p *Package, expr ast.Expr, want *types.Basic) bool {
	if tv := p.Info.Types[expr]; tv.Value != nil {
		// The original Go return was already type checked, including constant
		// representability. A constant cannot capture a runtime environment.
		return types.AssignableTo(tv.Type, want)
	}
	call, ok := expr.(*ast.CallExpr)
	if !ok || len(call.Args) != 0 || call.Ellipsis.IsValid() {
		return false
	}
	id, ok := ast.Unparen(call.Fun).(*ast.Ident)
	if !ok {
		return false
	}
	f, ok := p.Info.Uses[id].(*types.Func)
	if !ok || f.Pkg() != p.Type || f.Parent() != p.Type.Scope() {
		return false
	}
	sig := f.Type().(*types.Signature)
	return sig.Recv() == nil && sig.TypeParams().Len() == 0 && !sig.Variadic() &&
		sig.Params().Len() == 0 && sig.Results().Len() == 1 &&
		types.Identical(sig.Results().At(0).Type(), want)
}

type scalarCallableUses struct {
	next      map[*ast.CallExpr]*ast.CallExpr
	scheduled map[*ast.CallExpr]bool
}

// The generic-body traversal is preorder, so the outer calls and scheduling
// statements have already been seen when the direct base call is discovered.
func (u *scalarCallableUses) observe(n ast.Node) {
	switch s := n.(type) {
	case *ast.CallExpr:
		if prev, ok := ast.Unparen(s.Fun).(*ast.CallExpr); ok {
			u.next[prev] = s
		}
	case *ast.GoStmt:
		u.scheduled[s.Call] = true
	case *ast.DeferStmt:
		u.scheduled[s.Call] = true
	}
}

func (u *scalarCallableUses) complete(info *types.Info, base *ast.CallExpr, factory *scalarCallableFactory) bool {
	if u == nil {
		return false
	}
	pos := base
	for i := 0; i < factory.stages; i++ {
		next := u.next[pos]
		sig, _ := info.TypeOf(pos).(*types.Signature)
		if next == nil || sig == nil || sig.Params().Len() != 0 || sig.Results().Len() != 1 ||
			len(next.Args) != 0 || next.Ellipsis.IsValid() || !types.Identical(info.TypeOf(next), sig.Results().At(0).Type()) {
			return false
		}
		pos = next
	}
	return !u.scheduled[pos] && types.Identical(info.TypeOf(pos), factory.result)
}

func (e Emitter) emitScalarCallableFactory(factory *scalarCallableFactory, symbol string) string {
	ty := e.valueType(factory.result, factory.leaf)
	body := e.eval(factory.leaf, factory.result)
	for i := 0; i < factory.stages; i++ {
		next := "fn() -> " + ty
		body = "{ let _g_callable: " + next + " = || -> " + ty + " { " + body + " }; _g_callable }"
		ty = next
	}
	return "pub(crate) fn " + symbol + "() -> " + ty + " {\n" + body + "\n}\n"
}
