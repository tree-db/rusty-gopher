package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// Returning the existing immutable string instead of a newly materialized
// constant is transparent if the complete canonical backing matches the result.
// Restrict the first optimization to the late fallback in selected stock
// path.Clean; leave the earlier empty input fallback and ordinary paths alone.
func (e Emitter) planPathDotReturn(f *ast.FuncDecl, fn *types.Func, sig *types.Signature) (*ast.ReturnStmt, *types.Var) {
	p := e.p
	if !e.c.stockPathReturnReuse || !p.Standard || !p.Goroot || p.ImportPath != "path" || p.ForTest != "" ||
		e.test || e.genericName != "" || e.staticDefers || e.typedRecover != nil ||
		fn == nil || fn.Name() != "Clean" || fn.Pkg() != p.Type || fn.Parent() != p.Type.Scope() ||
		sig.Recv() != nil || sig.Variadic() || sig.Params().Len() != 1 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.String]) {
		return nil, nil
	}
	v := sig.Params().At(0)
	if v.Name() == "" || v.Name() == "_" || !types.Identical(v.Type(), types.Typ[types.String]) || e.slots[v] {
		return nil, nil
	}
	body := f.Body.List
	if len(body) < 2 {
		return nil, nil
	}
	tail, ok := body[len(body)-1].(*ast.ReturnStmt)
	if !ok || len(tail.Results) != 1 {
		return nil, nil
	}
	stmt, ok := body[len(body)-2].(*ast.IfStmt)
	if !ok || stmt.Init != nil || stmt.Else != nil || len(stmt.Body.List) != 1 {
		return nil, nil
	}
	cond, ok := ast.Unparen(stmt.Cond).(*ast.BinaryExpr)
	if !ok || cond.Op != token.EQL {
		return nil, nil
	}
	field, ok := ast.Unparen(cond.X).(*ast.SelectorExpr)
	if !ok {
		return nil, nil
	}
	sel := p.Info.Selections[field]
	if sel == nil || sel.Kind() != types.FieldVal || !types.Identical(sel.Type(), types.Typ[types.Int]) {
		return nil, nil
	}
	if n, ok := workerConstInt(p, cond.Y); !ok || n != 0 {
		return nil, nil
	}
	hit, ok := stmt.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(hit.Results) != 1 {
		return nil, nil
	}
	if dot, ok := workerConstString(p, hit.Results[0]); !ok || dot != "." {
		return nil, nil
	}
	return hit, v
}

// Keep clipped views and tiny slices of large backing allocations on the old
// owned-literal return path. The representation itself is not changed.
func (c *Compiler) emitPathDotReuseRuntime(shared bool) {
	guard := "self.0.capacity() == 1 && self.0.as_slice() == b\".\""
	if shared {
		guard = "self.1 == 0 && self.2 == 1 && " + guard
	}
	c.files["src/go_string.rs"] = append(c.files["src/go_string.rs"], "\nimpl Str { pub(crate) fn go_path_dot_reusable(&self) -> bool { "+guard+" } }\n"...)
}
