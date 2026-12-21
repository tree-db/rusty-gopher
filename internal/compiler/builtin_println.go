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

// Go 1.26.3's runtime.printfloat64 uses strconv.AppendFloat('g', -1, 64).
// Only extend direct ordinary println with simple local reads and constants;
// do not broaden print, deferred operands, generic bodies or fmt dispatch.
func (e Emitter) plainBinary64Println(call *ast.CallExpr) bool {
	if !e.production() || e.example || e.genericName != "" {
		return false
	}
	hasFloat := false
	for _, arg := range call.Args {
		t := e.p.Info.TypeOf(arg)
		hasFloat = hasFloat || types.Identical(t, types.Typ[types.Float64])
		if e.p.Info.Types[arg].Value != nil {
			continue
		}
		id, _ := ast.Unparen(arg).(*ast.Ident)
		v, _ := e.p.Info.Uses[id].(*types.Var)
		if v == nil || v.Pkg() != e.p.Type || v.Parent() == e.p.Type.Scope() {
			return false
		}
	}
	return hasFloat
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
	binary64 := newline && e.plainBinary64Println(c)
	var binds, out strings.Builder
	for i, a := range c.Args {
		t := builtinPrintType(e.p.Info.TypeOf(a))
		if v, ok := e.p.Info.TypeOf(a).(*types.Named); ok && e.lexicalIntegerTypes[v] {
			t = lexicalBuiltinInteger(v.Underlying())
		}
		if binary64 && types.Identical(e.p.Info.TypeOf(a), types.Typ[types.Float64]) {
			t = types.Typ[types.Float64]
			e.markFloat()
			e.c.usesGoShortestFloat = true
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
		} else if t.Kind() == types.Float64 {
			fmt.Fprintf(&out, "{ let mut bytes = Vec::new(); crate::go_string::append_go_shortest_f64(&mut bytes, %s); let _ = _g_line.write_all(&bytes); } ", n)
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
