package compiler

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"
)

func builtinPrintType(t types.Type) *types.Basic {
	if t == nil {
		return nil
	}
	b, _ := types.Default(types.Unalias(t)).(*types.Basic)
	if b != nil && b.Kind() != types.Uintptr && b.Info()&(types.IsInteger|types.IsBoolean|types.IsString) != 0 {
		return b
	}
	return nil
}

// Pinned Go gc's builtin println is a debug primitive, not fmt.Println.
// It writes unquoted scalar bytes and single space separators to stderr.
func (e Emitter) builtinPrintln(c *ast.CallExpr) string {
	return e.builtinDebugPrint(c, true)
}

// Pinned Go gc's print shares the scalar operands and evaluation order,
// but it writes neither separators nor a final newline.
func (e Emitter) builtinDebugPrint(c *ast.CallExpr, newline bool) string {
	e.c.usesBuiltinPrintln = true
	op := "builtin print"
	if newline {
		op = "builtin println"
	}
	e.checkSiblingTrapOrder(c.Args, op+" operands mix calls with potentially trapping operands")
	var binds, out strings.Builder
	for i, a := range c.Args {
		t := builtinPrintType(e.p.Info.TypeOf(a))
		if v, ok := e.p.Info.TypeOf(a).(*types.Named); ok && e.lexicalIntegerTypes[v] {
			t = lexicalBuiltinInteger(v.Underlying())
		}
		if t == nil {
			e.reject(a, op+" supports exact integer, boolean and string values")
		}
		n := fmt.Sprintf("_g_print_%d", i)
		fmt.Fprintf(&binds, "let %s = %s; ", n, e.eval(a, t))
		if newline && i != 0 {
			out.WriteString("let _ = _g_line.write_all(b\" \"); ")
		}
		if t.Info()&types.IsString != 0 {
			fmt.Fprintf(&out, "let _ = _g_line.write_all(%s.bytes()); ", n)
		} else {
			fmt.Fprintf(&out, "let _ = write!(_g_line, \"{}\", %s); ", n)
		}
	}
	if newline {
		out.WriteString("let _ = _g_line.write_all(b\"\\n\"); ")
	}
	return "{ " + binds.String() + "use std::io::Write as _; let mut _g_line = std::io::stderr().lock(); " +
		out.String() + "}"
}
