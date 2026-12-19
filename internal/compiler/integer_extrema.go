package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
	"strings"
)

// Resolve the predeclared object, never a user function named min or max.
func extremumBuiltin(p *Package, n *ast.CallExpr) string {
	id, ok := ast.Unparen(n.Fun).(*ast.Ident)
	if !ok || (id.Name != "min" && id.Name != "max") ||
		p.Info.Uses[id] != types.Universe.Lookup(id.Name) {
		return ""
	}
	return id.Name
}

func integerExtremumType(p *Package, n *ast.CallExpr) *types.Basic {
	if extremumBuiltin(p, n) == "" || n.Ellipsis.IsValid() || len(n.Args) == 0 ||
		p.Info.Types[n].Value != nil {
		return nil
	}
	t, _ := p.Info.TypeOf(n).(*types.Basic)
	if t == nil || t.Info()&types.IsInteger == 0 || t.Info()&types.IsUntyped != 0 ||
		t.Kind() == types.Uintptr {
		return nil
	}
	for _, arg := range n.Args {
		a := p.Info.Types[arg]
		if types.Identical(a.Type, t) {
			continue
		}
		b, _ := a.Type.(*types.Basic)
		if a.Value == nil || b == nil || b.Info()&types.IsUntyped == 0 ||
			constant.ToInt(a.Value).Kind() != constant.Int {
			return nil
		}
	}
	return t
}

// A sibling can hide a new builtin call behind an ordinary helper. Collect
// the active mode from the selected typed files before emitting any body.
func (c *Compiler) collectIntegerExtremumOrder() {
	for _, key := range c.keys() {
		p := c.pkgs[key]
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				if c.integerExtremumOrder {
					return false
				}
				if call, ok := n.(*ast.CallExpr); ok && integerExtremumType(p, call) != nil {
					c.integerExtremumOrder = true
				}
				return !c.integerExtremumOrder
			})
			if c.integerExtremumOrder {
				return
			}
		}
	}
}

func (e Emitter) integerExtremum(n *ast.CallExpr, builtin string) string {
	t := integerExtremumType(e.p, n)
	if t == nil {
		e.reject(n, "runtime builtin "+builtin+" requires exact builtin integers and direct non-spread operands")
	}
	e.checkSiblingTrapOrder(n.Args, "integer min/max operands mix calls with potentially trapping operands")
	operand := func(x ast.Expr) string {
		v := e.p.Info.Types[x]
		if v.Value != nil {
			v.Value = constant.ToInt(v.Value)
			if v.Value.Kind() != constant.Int {
				e.reject(x, "integer min/max constant is not an exact integer")
			}
			// go/types checked representability in the original call.
			return e.constant(v, x, t)
		}
		return e.eval(x, t)
	}
	if len(n.Args) == 1 {
		return operand(n.Args[0])
	}
	// Stage each original operand exactly once, in lexical call order.
	// All comparisons are pure, at the original signedness and width;
	// there is no subtraction, widening, heap storage, or runtime adapter.
	kind := e.basic(t, n)
	var out strings.Builder
	out.WriteString("{ ")
	for i, x := range n.Args {
		fmt.Fprintf(&out, "let _g_extreme_arg%d: %s = %s; ", i, kind, operand(x))
	}
	out.WriteString("let _g_extreme_best = _g_extreme_arg0; ")
	for i := 1; i < len(n.Args); i++ {
		fmt.Fprintf(&out, "let _g_extreme_best = std::cmp::%s(_g_extreme_best, _g_extreme_arg%d); ", builtin, i)
	}
	out.WriteString("_g_extreme_best }")
	return out.String()
}
