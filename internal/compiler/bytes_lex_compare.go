package compiler

import (
	"go/ast"
	"go/types"
)

func (e Emitter) exactBytesLexCompare(call *ast.CallExpr) bool {
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Compare" {
		return false
	}
	f := e.c.standardBytesFunc(e.p, call)
	if f == nil || f.Name() != "Compare" || f.Pkg().Scope().Lookup(f.Name()) != f ||
		call.Ellipsis.IsValid() || len(call.Args) != 2 {
		return false
	}
	t := f.Type().(*types.Signature)
	return t.Recv() == nil && !t.Variadic() && t.TypeParams().Len() == 0 &&
		t.Params().Len() == 2 && goBytes(t.Params().At(0).Type()) && goBytes(t.Params().At(1).Type()) &&
		t.Results().Len() == 1 && types.Identical(t.Results().At(0).Type(), types.Typ[types.Int])
}

func (e Emitter) emitBytesLexCompare(call *ast.CallExpr) string {
	if !e.skipPanicOrder {
		e.checkSiblingTrapOrder(call.Args, "bytes.Compare mixes calls with potentially trapping operands")
	}
	e.c.usesStd, e.c.usesSlice, e.c.usesBytesLexCompare = true, true, true
	arg := types.NewSlice(types.Typ[types.Uint8])
	a, b := e.evalReadOnlySlice(call.Args[0], arg), e.evalReadOnlySlice(call.Args[1], arg)
	return "crate::go_std::compare_bytes(" + a + ", " + b + ")"
}

const bytesLexCompareRuntime = `
pub fn compare_bytes(a: Slice<u8>, b: Slice<u8>) -> i64 {
    match a.with_values(|x| b.with_values(|y| x.cmp(y))) {
        std::cmp::Ordering::Less => -1,
        std::cmp::Ordering::Equal => 0,
        std::cmp::Ordering::Greater => 1,
    }
}
`
