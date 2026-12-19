package compiler

import (
	"go/ast"
	"go/types"
)

// This summary permits scalar reads in sibling operands without guessing
// about calls that might write through an alias. The admitted definition is
// one value switch plus a terminal return, with no calls or mutable places.
func readOnlyScalarSwitch(p *Package, decl *ast.FuncDecl, fn *types.Func) bool {
	sig := fn.Type().(*types.Signature)
	if sig.Variadic() || sig.TypeParams().Len() != 0 || sig.Results().Len() != 1 || len(decl.Body.List) != 2 {
		return false
	}
	scalar := func(t types.Type) bool {
		b, ok := t.Underlying().(*types.Basic)
		return ok && b.Info()&(types.IsBoolean|types.IsInteger|types.IsString) != 0
	}
	if !scalar(sig.Results().At(0).Type()) {
		return false
	}
	args := map[*types.Var]bool{}
	if recv := sig.Recv(); recv != nil {
		if !scalar(recv.Type()) {
			return false
		}
		args[recv] = true
	}
	for i := 0; i < sig.Params().Len(); i++ {
		v := sig.Params().At(i)
		if !scalar(v.Type()) {
			return false
		}
		args[v] = true
	}
	operand := func(x ast.Expr) bool {
		if p.Info.Types[x].Value != nil {
			return true
		}
		id, ok := ast.Unparen(x).(*ast.Ident)
		if !ok {
			return false
		}
		v, _ := p.Info.Uses[id].(*types.Var)
		return args[v]
	}
	ret := func(st ast.Stmt) bool {
		r, ok := st.(*ast.ReturnStmt)
		return ok && len(r.Results) == 1 && operand(r.Results[0])
	}
	switchBody, ok := decl.Body.List[0].(*ast.SwitchStmt)
	if !ok || switchBody.Init != nil || switchBody.Tag == nil || !operand(switchBody.Tag) || !ret(decl.Body.List[1]) {
		return false
	}
	for _, st := range switchBody.Body.List {
		branch, ok := st.(*ast.CaseClause)
		if !ok || len(branch.Body) != 1 || !ret(branch.Body[0]) {
			return false
		}
		for _, x := range branch.List {
			if p.Info.Types[x].Value == nil {
				return false
			}
		}
	}
	return true
}
