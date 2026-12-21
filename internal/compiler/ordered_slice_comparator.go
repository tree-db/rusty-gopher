package compiler

import (
	"go/ast"
	"go/types"
	"strings"
)

const sortedSliceComparatorDiagnostic = "slices.IsSortedFunc requires an ordinary exact []string and inline nonescaping func(string, string) int"

// The existing stock ordered-slice selector proves the origin. Keep the
// value ABI and callback shape explicit in the same pre-emission order plan
// as IsSorted/BinarySearch; never accept a function slot or named slice.
func sortedSliceComparatorTypes(p *Package, call *ast.CallExpr, id *ast.Ident) (*types.Slice, *types.Basic) {
	inst, ok := p.Info.Instances[id]
	if !ok || inst.TypeArgs.Len() != 2 || len(call.Args) != 2 || call.Ellipsis.IsValid() {
		return nil, nil
	}
	seq, _ := types.Unalias(inst.TypeArgs.At(0)).(*types.Slice)
	elem := types.Typ[types.String]
	if seq == nil || !types.Identical(seq.Elem(), elem) || !types.Identical(inst.TypeArgs.At(1), elem) ||
		!types.Identical(p.Info.TypeOf(call.Args[0]), seq) {
		return nil, nil
	}
	sig, _ := inst.Type.(*types.Signature)
	if sig == nil || sig.Recv() != nil || sig.Variadic() || sig.Params().Len() != 2 ||
		sig.Results().Len() != 1 || !types.Identical(sig.Params().At(0).Type(), seq) ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.Bool]) {
		return nil, nil
	}
	lit, _ := ast.Unparen(call.Args[1]).(*ast.FuncLit)
	if lit == nil {
		return nil, nil
	}
	pred, _ := p.Info.TypeOf(lit).(*types.Signature)
	if pred == nil || !types.Identical(pred, sig.Params().At(1).Type()) || pred.Recv() != nil ||
		pred.Variadic() || pred.Params().Len() != 2 || pred.Results().Len() != 1 ||
		!types.Identical(pred.Results().At(0).Type(), types.Typ[types.Int]) || pred.Results().At(0).Name() != "" {
		return nil, nil
	}
	for i := 0; i < pred.Params().Len(); i++ {
		x := pred.Params().At(i)
		if x.Name() == "" || x.Name() == "_" || !types.Identical(x.Type(), elem) {
			return nil, nil
		}
	}
	if !ordinaryInlineSliceCallback(lit) {
		return nil, nil
	}
	return seq, elem
}

func (e Emitter) emitSortedSliceComparator(call *ast.CallExpr, seq *types.Slice, elem *types.Basic) string {
	if e.genericName != "" {
		e.reject(call, sortedSliceComparatorDiagnostic)
	}
	lit := ast.Unparen(call.Args[1]).(*ast.FuncLit)
	pred := e.p.Info.TypeOf(lit).(*types.Signature)
	rt := e.valueType(elem, lit)
	args := make([]string, 0, 2)
	for i := 0; i < pred.Params().Len(); i++ {
		arg := pred.Params().At(i)
		if e.slots[arg] {
			e.reject(lit, sortedSliceComparatorDiagnostic)
		}
		args = append(args, "mut "+name(arg.Name())+": "+rt)
	}
	e.checkSearchCaptures(lit)
	child := e
	child.naked, child.loopExit, child.loopNext = "", "", ""
	child.loopLabels = nil
	e.c.usesSortedSliceComparator = true
	return "{ let _g_ordered_slice = " + e.eval(call.Args[0], seq) +
		"; crate::go_slices::is_sorted_func(_g_ordered_slice, |" + strings.Join(args, ", ") +
		"| -> i64 {\n" + child.seq(lit.Body.List, types.Typ[types.Int]) + terminalSwitchTail(lit.Body, true) + "}) }"
}

const sortedSliceComparatorRuntime = `
// Adapted from Go 1.26.3 slices.IsSortedFunc.
// Copyright 2022 The Go Authors. All rights reserved. See LICENSE-Go.
pub(crate) fn is_sorted_func<T: Clone + Default>(data: Slice<T>, mut compare: impl FnMut(T, T) -> i64) -> bool {
    let length = data.len();
    for right in (1..length).rev() {
        // The live header is fixed for this call. Copy both visible Go
        // elements before invoking user code and release all backing borrows.
        let a = data.get(right as usize);
        let b = data.get((right - 1) as usize);
        if compare(a, b) < 0 {
            return false;
        }
    }
    true
}
`
