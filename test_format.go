package main

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
	"strings"
)

func (e Emitter) testErrorf(n *ast.CallExpr) string {
	if len(n.Args) == 0 {
		e.reject(n, "Errorf requires a format")
	}
	tv := e.p.Info.Types[n.Args[0]]
	if tv.Value == nil || tv.Value.Kind() != constant.String {
		e.reject(n.Args[0], "Errorf requires a constant format")
	}
	f := []byte(constant.StringVal(tv.Value))
	var b, pre strings.Builder
	b.WriteString("let mut _g_error_line = Vec::<u8>::new(); ")
	arg := 1
	for i := 0; i < len(f); i++ {
		if f[i] != '%' {
			fmt.Fprintf(&b, "_g_error_line.push(%d); ", f[i])
			continue
		}
		i++
		if i == len(f) {
			e.reject(n, "incomplete Errorf format")
		}
		if f[i] == '%' {
			b.WriteString("_g_error_line.push(37); ")
			continue
		}
		if arg >= len(n.Args) {
			e.reject(n, "Errorf argument count mismatch")
		}
		x := n.Args[arg]
		arg++
		typ := e.p.Info.TypeOf(x)
		y := fmt.Sprintf("_g_format_arg_%d", arg)
		fmt.Fprintf(&pre, "let %s = %s; ", y, e.eval(x, nil))
		if goBytes(typ) && f[i] == 'q' {
			fmt.Fprintf(&b, "_g_error_line.extend(crate::go_string::go_quote(&crate::go_string::Str::new(&(%s).to_vec()))); ", y)
			continue
		}
		ty, ok := typ.(*types.Basic)
		if !ok {
			e.reject(x, "Errorf supports exact builtin scalars")
		}
		switch f[i] {
		case 'd':
			if ty.Info()&types.IsInteger == 0 {
				e.reject(x, "Errorf %d requires integer")
			}
			fmt.Fprintf(&b, "_g_error_line.extend_from_slice((%s).to_string().as_bytes()); ", y)
		case 's':
			if !goStr(ty) {
				e.reject(x, "Errorf %s requires string")
			}
			fmt.Fprintf(&b, "_g_error_line.extend_from_slice((%s).bytes()); ", y)
		case 'q':
			if !goStr(ty) {
				e.reject(x, "Errorf %q requires string")
			}
			fmt.Fprintf(&b, "_g_error_line.extend(crate::go_string::go_quote(&(%s))); ", y)
		default:
			e.reject(n, "Errorf supports only %d, %s, %q and %%")
		}
	}
	if arg != len(n.Args) {
		e.reject(n, "Errorf argument count mismatch")
	}
	b.WriteString(e.markTestFailure() + " _g_error_line.push(10); { use std::io::Write as _; let _ = std::io::stderr().lock().write_all(&_g_error_line); } }")
	return "{ " + pre.String() + b.String()
}
