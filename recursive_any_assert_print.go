package main

import (
	"fmt"
	"go/ast"
	"go/types"
)

// The statement has exactly one argument and no receiver or other evaluated
// operands, so the assertion trap cannot move relative to a sibling call.
// Leave arbitrary expression-position (including multi-argument) assertions
// to the ordinary proof path, which still refuses the one-result form.
func (e Emitter) recursiveAnyAssertPrintln(n *ast.ExprStmt) string {
	call, ok := ast.Unparen(n.X).(*ast.CallExpr)
	if !ok || len(call.Args) != 1 || call.Ellipsis.IsValid() {
		return ""
	}
	assertion, ok := ast.Unparen(call.Args[0]).(*ast.TypeAssertExpr)
	if !ok || assertion.Type == nil || !e.recursiveAnyType(e.p.Info.TypeOf(assertion.X)) {
		return ""
	}
	fn := e.c.standardImportedFunc(e.p, call)
	if fn == nil || fn.Pkg().Path() != "fmt" || fn.Pkg().Scope().Lookup("Println") != fn {
		return ""
	}
	target, ok := types.Unalias(e.p.Info.TypeOf(assertion.Type)).(*types.Basic)
	tag := recursiveAnyScalarTag(e.p.Info.TypeOf(assertion.Type))
	if !ok || tag == "" {
		e.reject(assertion, "recursive payload assertion requires an exact supported builtin scalar")
	}
	targetName := types.Typ[target.Kind()].Name()
	var render string
	switch tag {
	case "Str":
		render = "_g_value"
	case "Float64":
		e.markFloat()
		e.c.usesGoShortestFloat, e.c.usesDefaultFloatPrint64 = true, true
		render = "{ let mut bytes = Vec::new(); crate::go_string::append_go_shortest_f64(&mut bytes,_g_value); crate::go_string::Str::new(&bytes) }"
	default:
		render = "crate::go_string::display(_g_value)"
	}
	code := fmt.Sprintf("{ let _g_text = match %s {\n%s::%s(_g_value) => %s,\n",
		e.eval(assertion.X, nil), recursiveScalarAnyRustType, tag, render)
	code += fmt.Sprintf("%s::Nil => panic!(\"{}\",\"interface conversion: interface {} is nil, not %s\"),\n", recursiveScalarAnyRustType, targetName)
	for _, variant := range recursiveAnyTags {
		if variant.name == tag {
			continue
		}
		code += fmt.Sprintf("%s::%s(_) => panic!(\"{}\",\"interface conversion: interface {} is %s, not %s\"),\n",
			recursiveScalarAnyRustType, variant.name, types.Typ[variant.kind].Name(), targetName)
	}
	return code + "}; crate::go_string::line(&[_g_text]); }\n"
}
