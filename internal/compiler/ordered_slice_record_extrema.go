package compiler

import (
	"go/ast"
	"go/types"
)

const recordSliceExtremeDiagnostic = "slices.MinFunc/MaxFunc requires an unnamed lexical flat test-record slice and an ordinary inline comparator"

func (e Emitter) emitRecordSliceExtreme(call *ast.CallExpr, id *ast.Ident) string {
	seq, record, lit := orderedRecordComparatorTypes(e.p, call, id)
	if seq == nil || !e.test || e.genericName != "" || e.sliceType(seq, call) == nil {
		e.reject(call, recordSliceExtremeDiagnostic)
	}
	if !e.c.orderedSliceReadOrder {
		e.reject(call, "ordered slice read requires prechecked operand order")
	}
	e.checkSiblingTrapOrder(call.Args, "ordered slice read arguments mix calls with potentially trapping operands")
	_, args := e.recordComparatorArguments(lit, record, recordSliceExtremeDiagnostic)
	e.checkSearchCaptures(lit)
	child := e
	child.naked, child.loopExit, child.loopNext = "", "", ""
	child.loopLabels = nil
	maximum := "false"
	if id.Name == "MaxFunc" {
		maximum = "true"
	}
	e.c.usesRecordSliceExtrema = true
	return "{ let _g_extreme_slice = " + e.eval(call.Args[0], seq) +
		"; crate::go_slices::record_extreme_func(_g_extreme_slice, " + maximum + ", |" + args +
		"| -> i64 {\n" + child.seq(lit.Body.List, types.Typ[types.Int]) + terminalSwitchTail(lit.Body, true) + "}) }"
}

const recordSliceExtremaRuntime = `
// Adapted from Go 1.26.3 slices.MinFunc and slices.MaxFunc.
// Copyright 2022 The Go Authors. All rights reserved. See LICENSE-Go.
pub(crate) fn record_extreme_func<T: Clone + Default>(
    data: Slice<T>, maximum: bool, mut compare: impl FnMut(T, T) -> i64,
) -> T {
    let len = data.len() as usize;
    if len == 0 {
        if maximum { panic!("slices.MaxFunc: empty list"); }
        panic!("slices.MinFunc: empty list");
    }
    let mut winner = data.get(0);
    for index in 1..len {
        let order = compare(data.get(index), winner.clone());
        let better = if maximum { order > 0 } else { order < 0 };
        if better {
            // Go reads this slot again after compare. A callback may have
            // changed it through an alias. Keep the selected record by value.
            winner = data.get(index);
        }
    }
    winner
}
`
