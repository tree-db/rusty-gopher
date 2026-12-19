package compiler

import (
	"go/ast"
	"go/types"
)

// A synchronous method whose formal has passed collectRecursiveAnyCallbacks
// cannot store or defer the argument. Delegate its literal's actual captures
// to the existing recursiveAnyCallbackLiteral proof; this is not an exception
// for arbitrary closures or for passing the active test handle across it.
func (c *Compiler) scopedTestHelperRecursiveLiterals(p *Package, h *testHelper) map[*ast.FuncLit]bool {
	if len(c.recursiveAnyCallbacks) == 0 {
		return nil
	}
	proved := map[*ast.FuncLit]bool{}
	ast.Inspect(h.decl.Body, func(node ast.Node) bool {
		if _, nested := node.(*ast.FuncLit); nested {
			return false
		}
		stmt, ok := node.(*ast.ExprStmt)
		if !ok {
			return true
		}
		call, ok := ast.Unparen(stmt.X).(*ast.CallExpr)
		if !ok || len(call.Args) != 1 || call.Ellipsis.IsValid() {
			return true
		}
		sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if !ok {
			return true
		}
		pick := p.Info.Selections[sel]
		if pick == nil || pick.Kind() != types.MethodVal || len(pick.Index()) != 1 {
			return true
		}
		fn, ok := pick.Obj().(*types.Func)
		if !ok || c.recursiveAnyCallbacks[fn] == nil {
			return true
		}
		lit, ok := ast.Unparen(call.Args[0]).(*ast.FuncLit)
		if ok {
			proved[lit] = true
		}
		return true
	})
	return proved
}
