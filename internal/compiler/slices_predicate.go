package compiler

import (
	"go/ast"
	"go/types"
)

func (e Emitter) emitSlicesPredicate(n *ast.CallExpr, st, elem types.Type, contains bool) string {
	seq, _ := types.Unalias(st).(*types.Slice)
	b, _ := types.Unalias(elem).(*types.Basic)
	if seq == nil || b == nil || !genericScalar(b) || !types.Identical(seq.Elem(), elem) ||
		!types.Identical(e.p.Info.TypeOf(n.Args[0]), st) {
		e.reject(n, "slices predicate requires an unnamed supported scalar slice")
	}
	pred := e.slicesPredicateValue(n.Args[1], elem, n)
	e.c.usesSlicesPredicate = true
	result := "crate::go_slices::index_func(_g_predicate_slice, " + pred + ")"
	if contains {
		result += " >= 0"
	}
	return "{ let _g_predicate_slice = " + e.eval(n.Args[0], st) + "; " + result + " }"
}

func (e Emitter) slicesPredicateValue(x ast.Expr, elem types.Type, at ast.Node) string {
	argType := e.valueType(elem, at)
	var pred string
	if e.nilLiteral(x) {
		pred = "None::<fn(" + argType + ")->bool>"
	} else {
		lit, ok := ast.Unparen(x).(*ast.FuncLit)
		if !ok {
			e.reject(x, "slices predicate requires an inline function or nil")
		}
		sig := e.p.Info.TypeOf(lit).(*types.Signature)
		if sig.Variadic() || sig.Params().Len() != 1 || sig.Results().Len() != 1 ||
			sig.Results().At(0).Name() != "" ||
			!types.Identical(sig.Params().At(0).Type(), elem) ||
			!types.Identical(sig.Results().At(0).Type(), types.Typ[types.Bool]) {
			e.reject(lit, "slices predicate requires func(E) bool")
		}
		arg := sig.Params().At(0)
		if arg.Name() == "" || arg.Name() == "_" || e.slots[arg] {
			e.reject(lit, "slices predicate requires a named non-addressed parameter")
		}
		e.checkSearchCaptures(lit)
		child := e
		child.naked, child.loopExit, child.loopNext = "", "", ""
		child.loopLabels = nil
		pred = "Some(|mut " + name(arg.Name()) + ": " + argType + "| -> bool {\n" +
			child.seq(lit.Body.List, types.Typ[types.Bool]) + terminalSwitchTail(lit.Body, true) + "})"
	}
	return pred
}

const slicesPredicateRuntime = `
pub(crate) fn index_func<T: Clone + Default, F: FnMut(T) -> bool>(s: Slice<T>, mut pred: Option<F>) -> i64 {
    let len = s.len();
    for i in 0..len {
        let item = s.get(i as usize);
        if pred.as_mut().expect("call of nil predicate")(item) {
            return i;
        }
    }
    -1
}
`
