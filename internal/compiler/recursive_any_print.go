package compiler

import (
	"fmt"
	"go/ast"
	"strings"
)

// One exact builtin Println operand, in statement position. The finite
// dynamic tag eliminates implicit methods and all fmt fallback dispatch.
func (e Emitter) recursiveAnyPrintln(n *ast.ExprStmt) string {
	call, ok := ast.Unparen(n.X).(*ast.CallExpr)
	if !ok || len(call.Args) != 1 || call.Ellipsis.IsValid() ||
		!e.recursiveAnyType(e.p.Info.TypeOf(call.Args[0])) {
		return ""
	}
	fn := e.c.standardImportedFunc(e.p, call)
	if fn == nil || fn.Pkg().Path() != "fmt" || fn.Pkg().Scope().Lookup("Println") != fn {
		return ""
	}
	e.markFloat()
	e.c.usesGoShortestFloat, e.c.usesDefaultFloatPrint64 = true, true
	var body strings.Builder
	fmt.Fprintf(&body, "{ let _g_text = match %s {\n", e.eval(call.Args[0], nil))
	fmt.Fprintf(&body, "%s::Nil => crate::go_string::Str::new(b\"<nil>\"),\n", recursiveScalarAnyRustType)
	for _, variant := range recursiveAnyTags {
		var render string
		switch variant.name {
		case "Str":
			render = "value"
		case "Float64":
			render = "{ let mut bytes=Vec::new(); crate::go_string::append_go_shortest_f64(&mut bytes,value); crate::go_string::Str::new(&bytes) }"
		default:
			render = "crate::go_string::display(value)"
		}
		fmt.Fprintf(&body, "%s::%s(value) => %s,\n", recursiveScalarAnyRustType, variant.name, render)
	}
	body.WriteString("}; crate::go_string::line(&[_g_text]); }\n")
	return body.String()
}
