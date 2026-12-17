package main

import (
	"go/ast"
	"go/types"
)

// cmp.Compare on exact Go strings compares bytes, including invalid UTF-8.
// Builtin ints compare in Go's signed word width, without subtraction. Other
// specializations (notably float NaN ordering) need separate support.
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

func (e Emitter) compareExactOrdered(call *ast.CallExpr, id *ast.Ident) string {
	inst, ok := e.p.Info.Instances[id]
	if !ok || inst.TypeArgs.Len() != 1 || call.Ellipsis.IsValid() || len(call.Args) != 2 {
		e.reject(call, "cmp.Compare requires two direct builtin string or int arguments")
	}
	t := inst.TypeArgs.At(0)
	var compare string
	switch {
	case types.Identical(t, types.Typ[types.String]):
		e.checkNamedPanicOperands(call.Args, "string cmp.Compare mixes calls with potentially trapping operands")
		compare = "_g_cmp_a.bytes().cmp(_g_cmp_b.bytes())"
	case types.Identical(t, types.Typ[types.Int]):
		e.checkSiblingTrapOrder(call.Args, "integer cmp.Compare mixes calls with potentially trapping operands")
		compare = "_g_cmp_a.cmp(&_g_cmp_b)"
	default:
		e.reject(call, "cmp.Compare requires two direct builtin string or int arguments")
	}
	a, b := e.eval(call.Args[0], t), e.eval(call.Args[1], t)
	return "{ let _g_cmp_a = " + a + "; let _g_cmp_b = " + b + "; match " + compare + " { std::cmp::Ordering::Less => -1i64, std::cmp::Ordering::Equal => 0i64, std::cmp::Ordering::Greater => 1i64 } }"
}
