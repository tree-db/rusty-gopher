package main

import (
	"go/ast"
	"go/types"
)

// cmp.Compare on exact Go strings compares bytes, including invalid UTF-8.
// Other specializations (notably float NaN ordering) need separate support.
func standardCompare(p *Package, call *ast.CallExpr) *ast.Ident {
	fun := ast.Unparen(call.Fun)
	switch x := fun.(type) {
	case *ast.IndexExpr:
		fun = ast.Unparen(x.X)
	case *ast.IndexListExpr:
		fun = ast.Unparen(x.X)
	}
	sel, ok := fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Compare" {
		return nil
	}
	pkg, ok := ast.Unparen(sel.X).(*ast.Ident)
	if !ok {
		return nil
	}
	pn, ok := p.Info.Uses[pkg].(*types.PkgName)
	if !ok || pn.Imported().Path() != "cmp" {
		return nil
	}
	fn, ok := p.Info.Uses[sel.Sel].(*types.Func)
	if !ok || fn.Pkg() != pn.Imported() {
		return nil
	}
	return sel.Sel
}

func (e Emitter) compareStrings(call *ast.CallExpr, id *ast.Ident) string {
	inst, ok := e.p.Info.Instances[id]
	if !ok || inst.TypeArgs.Len() != 1 || !types.Identical(inst.TypeArgs.At(0), types.Typ[types.String]) || call.Ellipsis.IsValid() || len(call.Args) != 2 {
		e.reject(call, "cmp.Compare requires two direct builtin string arguments")
	}
	a := e.eval(call.Args[0], types.Typ[types.String])
	b := e.eval(call.Args[1], types.Typ[types.String])
	return "{ let _g_cmp_a = " + a + "; let _g_cmp_b = " + b + "; match _g_cmp_a.bytes().cmp(_g_cmp_b.bytes()) { std::cmp::Ordering::Less => -1i64, std::cmp::Ordering::Equal => 0i64, std::cmp::Ordering::Greater => 1i64 } }"
}
