package compiler

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"
)

const scalarStdoutPrintFeature = "native plain scalar fmt.Print"

// Exact underlying builtin aliases only. A defined name could dispatch to
// a Formatter, Stringer or error method. Float/complex and uintptr have
// separate text/proof rules and are not opened here.
func scalarStdoutPrintOperand(t types.Type) types.Type {
	b, ok := types.Unalias(types.Default(t)).(*types.Basic)
	if !ok {
		return nil
	}
	switch b.Kind() {
	case types.Bool, types.String, types.Int, types.Int8, types.Int16, types.Int32, types.Int64,
		types.Uint, types.Uint8, types.Uint16, types.Uint32, types.Uint64:
		return b
	}
	return nil
}

func (e Emitter) scalarStdoutPrintArgs(n *ast.CallExpr) bool {
	if len(n.Args) == 0 || len(n.Args) > 16 {
		return false
	}
	for _, a := range n.Args {
		if scalarStdoutPrintOperand(e.p.Info.TypeOf(a)) == nil {
			return false
		}
	}
	return true
}

func (e Emitter) emitScalarStdoutPrint(n *ast.CallExpr, scope *plainSlicePrintScope) string {
	e.checkSiblingTrapOrder(n.Args, scalarStdoutPrintFeature+" mixes calls with potentially trapping operands")
	scope.prepare(e)
	var out strings.Builder
	out.WriteString("{ ")
	kinds := make([]bool, len(n.Args))
	for i, a := range n.Args {
		t := scalarStdoutPrintOperand(e.p.Info.TypeOf(a))
		if !scope.stable(e, a) && !scope.directCall(e, a) {
			e.reject(a, scalarStdoutPrintFeature+" requires constants, stable locals or direct calls over them")
		}
		kinds[i] = types.Identical(t, types.Typ[types.String])
		fmt.Fprintf(&out, "let _g_print_scalar%d = %s; ", i, e.eval(a, t))
	}
	// fmt.Print first evaluates all arguments, then inserts a space only
	// between two adjacent non-string values. An empty Go string still
	// interrupts a pair. Render strings as the original bytes, not UTF-8.
	out.WriteString("let mut _g_scalar_print_buf = Vec::<u8>::new(); { use std::io::Write as _; ")
	for i, str := range kinds {
		if i > 0 && !kinds[i-1] && !str {
			out.WriteString("_g_scalar_print_buf.push(b' '); ")
		}
		if str {
			fmt.Fprintf(&out, "_g_scalar_print_buf.extend_from_slice(_g_print_scalar%d.bytes()); ", i)
		} else {
			fmt.Fprintf(&out, "write!(&mut _g_scalar_print_buf, \"{}\", _g_print_scalar%d).unwrap(); ", i)
		}
	}
	out.WriteString("if !_g_scalar_print_buf.is_empty() { let mut out = std::io::stdout().lock(); " +
		"let _ = out.write_all(&_g_scalar_print_buf); let _ = out.flush(); } } };\n")
	return out.String()
}
