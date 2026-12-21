package compiler

import (
	"go/ast"
	"go/types"
	"strings"
)

func (e Emitter) builtinStringExtremum(n *ast.CallExpr) string {
	info := e.p.Info
	id, _ := ast.Unparen(n.Fun).(*ast.Ident)
	if id == nil || id.Name != "min" && id.Name != "max" ||
		info.Uses[id] != types.Universe.Lookup(id.Name) ||
		!types.Identical(info.TypeOf(n), types.Typ[types.String]) ||
		n.Ellipsis.IsValid() || len(n.Args) == 0 || !e.production() || e.genericName != "" {
		return ""
	}
	leaf := func(x ast.Expr) bool {
		x = ast.Unparen(x)
		if info.Types[x].Value != nil {
			return true
		}
		if name, ok := x.(*ast.Ident); ok {
			_, ok := info.Uses[name].(*types.Var)
			return ok
		}
		return false
	}
	cmp := "<"
	if id.Name == "max" {
		cmp = ">"
	}
	var out strings.Builder
	out.WriteString("{")
	for i, a := range n.Args {
		t := info.TypeOf(a)
		if !types.Identical(t, types.Typ[types.String]) && !types.Identical(t, types.Typ[types.UntypedString]) {
			e.reject(a, "string min/max requires builtin string operands")
		}
		if !leaf(a) {
			call, _ := ast.Unparen(a).(*ast.CallExpr)
			var x ast.Expr
			if call != nil {
				x = runeScalarTextInput(e.p, call)
			}
			if x == nil || !leaf(x) {
				e.reject(a, "string min/max requires inert operands; split calls and other expressions into separate statements")
			}
		}
		val := e.eval(a, types.Typ[types.String])
		if i == 0 {
			if len(n.Args) == 1 {
				return val
			}
			out.WriteString(" let mut _g_extreme = " + val + ";")
		} else {
			out.WriteString(" let _g_candidate = " + val + "; if _g_candidate.bytes() " + cmp + " _g_extreme.bytes() { _g_extreme = _g_candidate; }")
		}
	}
	return out.String() + " _g_extreme }"
}
