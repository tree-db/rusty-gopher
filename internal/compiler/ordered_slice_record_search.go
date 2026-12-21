package compiler

import (
	"go/ast"
	"go/types"
	"strings"
)

const recordBinarySearchDiagnostic = "slices.BinarySearchFunc requires an unnamed lexical flat test-record slice, its record target, and an ordinary inline comparator"

func orderedRecordComparatorName(name string) bool {
	switch name {
	case "BinarySearchFunc", "MinFunc", "MaxFunc":
		return true
	}
	return false
}

// The caller establishes the imported stock binding. Retain the already
// supported field-only lexical test-record ABI and the original direct call.
func orderedRecordComparatorTypes(p *Package, call *ast.CallExpr, id *ast.Ident) (*types.Slice, *types.Named, *ast.FuncLit) {
	arity, resultCount := 2, 1
	search := id.Name == "BinarySearchFunc"
	if search {
		arity, resultCount = 3, 2
	} else if id.Name != "MinFunc" && id.Name != "MaxFunc" {
		return nil, nil, nil
	}
	inst, ok := p.Info.Instances[id]
	if !ok || inst.TypeArgs.Len() != arity || len(call.Args) != arity || call.Ellipsis.IsValid() {
		return nil, nil, nil
	}
	seq, _ := types.Unalias(inst.TypeArgs.At(0)).(*types.Slice)
	record := localSortRecord(types.Unalias(inst.TypeArgs.At(1)), p)
	if seq == nil || record == nil || !types.Identical(seq.Elem(), record) ||
		!types.Identical(p.Info.TypeOf(call.Args[0]), seq) {
		return nil, nil, nil
	}
	sig, _ := inst.Type.(*types.Signature)
	if sig == nil || sig.Recv() != nil || sig.Variadic() || sig.Params().Len() != arity || sig.Results().Len() != resultCount ||
		!types.Identical(sig.Params().At(0).Type(), seq) {
		return nil, nil, nil
	}
	if search {
		if !types.Identical(inst.TypeArgs.At(2), record) || !types.Identical(p.Info.TypeOf(call.Args[1]), record) ||
			!types.Identical(sig.Params().At(1).Type(), record) ||
			!types.Identical(sig.Results().At(0).Type(), types.Typ[types.Int]) ||
			!types.Identical(sig.Results().At(1).Type(), types.Typ[types.Bool]) {
			return nil, nil, nil
		}
	} else if !types.Identical(sig.Results().At(0).Type(), record) {
		return nil, nil, nil
	}
	cmpIndex := arity - 1
	lit, _ := ast.Unparen(call.Args[cmpIndex]).(*ast.FuncLit)
	if lit == nil || !exactLocalSortSignature(p.Info.TypeOf(lit), record) ||
		!types.Identical(p.Info.TypeOf(lit), sig.Params().At(cmpIndex).Type()) || !ordinaryInlineSliceCallback(lit) {
		return nil, nil, nil
	}
	return seq, record, lit
}

func (e Emitter) emitRecordBinarySearch(call *ast.CallExpr, id *ast.Ident) string {
	seq, record, lit := orderedRecordComparatorTypes(e.p, call, id)
	if seq == nil || !e.test || e.genericName != "" || e.sliceType(seq, call) == nil {
		e.reject(call, recordBinarySearchDiagnostic)
	}
	if !e.c.orderedSliceReadOrder {
		e.reject(call, "ordered slice read requires prechecked operand order")
	}
	e.checkSiblingTrapOrder(call.Args, "ordered slice read arguments mix calls with potentially trapping operands")
	rt, args := e.recordComparatorArguments(lit, record, recordBinarySearchDiagnostic)
	e.checkSearchCaptures(lit)
	child := e
	child.naked, child.loopExit, child.loopNext = "", "", ""
	child.loopLabels = nil
	e.c.usesRecordBinarySearch = true
	return "{ let _g_search_slice = " + e.eval(call.Args[0], seq) +
		"; let _g_search_target: " + rt + " = " + e.eval(call.Args[1], record) +
		"; crate::go_slices::binary_search_func(_g_search_slice, _g_search_target, |" + args +
		"| -> i64 {\n" + child.seq(lit.Body.List, types.Typ[types.Int]) + terminalSwitchTail(lit.Body, true) + "}) }"
}

func (e Emitter) recordComparatorArguments(lit *ast.FuncLit, record *types.Named, diagnostic string) (string, string) {
	sig := e.p.Info.TypeOf(lit).(*types.Signature)
	rt := e.valueType(record, lit)
	args := make([]string, 0, 2)
	for i := 0; i < sig.Params().Len(); i++ {
		arg := sig.Params().At(i)
		if e.slots[arg] {
			e.reject(lit, diagnostic)
		}
		args = append(args, "mut "+name(arg.Name())+": "+rt)
	}
	return rt, strings.Join(args, ", ")
}

const recordBinarySearchRuntime = `
// Adapted from Go 1.26.3 slices.BinarySearchFunc.
// Copyright 2022 The Go Authors. All rights reserved. See LICENSE-Go.
pub(crate) fn binary_search_func<T: Clone + Default>(
    data: Slice<T>, target: T, mut compare: impl FnMut(T, T) -> i64,
) -> (i64, bool) {
    let len = data.len() as usize;
    let (mut left, mut right) = (0, len);
    while left < right {
        let mid = left + (right - left) / 2;
        // The comparator receives value copies. Don't hold the slice
        // backing borrow: the call can change later observations via aliases.
        let item = data.get(mid);
        if compare(item, target.clone()) < 0 {
            left = mid + 1;
        } else {
            right = mid;
        }
    }
    // This is a fresh read and a separate comparison, not a cached result
    // from the loop. A past-end insertion has no final equality call.
    let found = left < len && compare(data.get(left), target) == 0;
    (left as i64, found)
}
`
