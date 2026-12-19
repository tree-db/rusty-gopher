package compiler

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"
)

const wrappedFloatSnapshotDiagnostic = "wrapped floating error formatting requires stable eager operands across sibling calls"

func (e Emitter) appendWrappedDefaultFloat(pre, out *strings.Builder, call *ast.CallExpr, x ast.Expr, slot string) bool {
	// The caller recognizes a bare %v, in the existing exact single-%w
	// error ABI. Do not add interface, named Formatter, or other verb
	// dispatch, and do not alter the ordering of evaluation and formatting.
	if !e.production() || e.example || e.genericName != "" || e.exactWrappedErrorOp(call) != wrapFormat {
		return false
	}
	t, ok := types.Default(types.Unalias(e.p.Info.TypeOf(x))).(*types.Basic)
	if !ok || t.Kind() != types.Float32 && t.Kind() != types.Float64 {
		return false
	}
	e.checkStableScalarSnapshots(call.Args[1:], wrappedFloatSnapshotDiagnostic)
	e.markFloat()
	e.c.usesGoShortestFloat = true
	width := 64
	if t.Kind() == types.Float32 {
		e.c.usesFloat32, e.c.usesWrappedFloat32 = true, true
		width = 32
	} else {
		e.c.usesWrappedFloat64 = true
	}
	fmt.Fprintf(pre, "let %s = %s; ", slot, e.eval(x, t))
	fmt.Fprintf(out, "crate::go_string::append_go_shortest_f%d(&mut _g_error_line, %s); ", width, slot)
	return true
}
