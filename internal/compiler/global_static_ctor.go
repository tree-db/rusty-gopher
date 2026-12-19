package compiler

import (
	"go/ast"
	"go/types"
)

// A same-package no-argument constructor that only returns a constant
// record literal is observationally that literal. In particular this admits
// neither a lazy execution of real initialization work nor a read of another
// package variable before its initialization.
func (e Emitter) staticRecordConstructor(x ast.Expr, target types.Type) *ast.CompositeLit {
	call, ok := ast.Unparen(x).(*ast.CallExpr)
	if !ok || len(call.Args) != 0 || call.Ellipsis.IsValid() {
		return nil
	}
	id, ok := ast.Unparen(call.Fun).(*ast.Ident)
	if !ok {
		return nil
	}
	fn, ok := e.p.Info.ObjectOf(id).(*types.Func)
	if !ok || fn.Pkg() != e.p.Type {
		return nil
	}
	sig := fn.Type().(*types.Signature)
	if sig.Recv() != nil || sig.Params().Len() != 0 || sig.TypeParams().Len() != 0 ||
		sig.Results().Len() != 1 || !types.Identical(sig.Results().At(0).Type(), target) {
		return nil
	}
	d := e.localBody(fn)
	if d == nil || len(d.Body.List) != 1 {
		return nil
	}
	r, ok := d.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(r.Results) != 1 {
		return nil
	}
	lit, ok := ast.Unparen(r.Results[0]).(*ast.CompositeLit)
	if !ok || !types.Identical(e.p.Info.TypeOf(lit), target) || !e.literalRecordRow(lit) {
		return nil
	}
	return lit
}
