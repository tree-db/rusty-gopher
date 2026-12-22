package compiler

import (
	"go/ast"
	"go/types"
)

// cmp.Compare on exact Go strings compares bytes, including invalid UTF-8.
// Builtin ints and bytes compare at their exact signedness and width,
// without subtraction. Other specializations (notably float NaN ordering)
// need separate support.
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

func compareOrderedType(p *Package, call *ast.CallExpr, id *ast.Ident) types.Type {
	inst, ok := p.Info.Instances[id]
	if !ok || inst.TypeArgs.Len() != 1 || call.Ellipsis.IsValid() || len(call.Args) != 2 {
		return nil
	}
	return inst.TypeArgs.At(0)
}

// Byte comparison can make a previously refused wrapper translatable. Apply
// the ordering proof before emitting any caller, even when the callee lives
// in a later file or another selected package and hides the standard call.
func (c *Compiler) collectByteCompareOrder() {
	for _, key := range c.keys() {
		p := c.pkgs[key]
		scanCmp, scanBytes, scanByteSort := false, false, false
		for _, imp := range p.Type.Imports() {
			scanCmp = scanCmp || imp.Path() == "cmp" && c.pkgs["cmp"] == nil && !c.byteCompareOrder
			if imp.Path() == "bytes" && c.pkgs["bytes"] == nil {
				scanBytes = !c.bytesLexCompareOrder
				scanByteSort = !c.byteSliceSortOrder
			}
		}
		if !scanCmp && !scanBytes && !scanByteSort {
			continue
		}
		e := Emitter{p: p, c: c}
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				if !scanCmp && !scanBytes && !scanByteSort {
					return false
				}
				if x, ok := n.(ast.Expr); ok && e.unevaluatedOrderExpr(x) {
					return false
				}
				if call, ok := n.(*ast.CallExpr); ok {
					if scanCmp {
						if id := standardCompare(p, call); id != nil && types.Identical(compareOrderedType(p, call, id), types.Typ[types.Uint8]) {
							c.byteCompareOrder, scanCmp = true, false
						}
					}
					if scanBytes && e.exactBytesLexCompare(call) {
						c.bytesLexCompareOrder, scanBytes = true, false
					}
					if scanByteSort && e.exactByteSliceSortSite(call) {
						// Direct bytes.Compare also admits independent byte
						// operations. The sorter grants only the order fence.
						c.byteSliceSortOrder, scanByteSort = true, false
					}
				}
				return true
			})
			if !scanCmp && !scanBytes && !scanByteSort {
				break
			}
		}
	}
}

func (e Emitter) compareExactOrdered(call *ast.CallExpr, id *ast.Ident) string {
	t := compareOrderedType(e.p, call, id)
	annotation := ""
	var compare string
	switch {
	case types.Identical(t, types.Typ[types.String]):
		e.checkNamedPanicOperands(call.Args, "string cmp.Compare mixes calls with potentially trapping operands")
		compare = "_g_cmp_a.bytes().cmp(_g_cmp_b.bytes())"
	case types.Identical(t, types.Typ[types.Int]):
		e.checkSiblingTrapOrder(call.Args, "integer cmp.Compare mixes calls with potentially trapping operands")
		compare = "_g_cmp_a.cmp(&_g_cmp_b)"
	case types.Identical(t, types.Typ[types.Uint8]):
		e.checkSiblingTrapOrder(call.Args, "byte cmp.Compare mixes calls with potentially trapping operands")
		annotation = ": u8"
		compare = "_g_cmp_a.cmp(&_g_cmp_b)"
	default:
		e.reject(call, "cmp.Compare requires two direct builtin string, int, or byte arguments")
	}
	return orderedComparisonRust(annotation, compare, e.eval(call.Args[0], t), e.eval(call.Args[1], t))
}

func orderedComparisonRust(annotation, compare, a, b string) string {
	return "{ let _g_cmp_a" + annotation + " = " + a + "; let _g_cmp_b" + annotation + " = " + b + "; match " + compare + " { std::cmp::Ordering::Less => -1i64, std::cmp::Ordering::Equal => 0i64, std::cmp::Ordering::Greater => 1i64 } }"
}
