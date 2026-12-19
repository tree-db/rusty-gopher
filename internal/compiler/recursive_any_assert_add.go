package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// No observable evaluation of the plain captured/local target can race the
// assertion: it has no addressed aliases, and the operand is a plain any
// local, not an arbitrary callable or mutable field. Commit only after match.
func (e Emitter) recursiveAnyAssertAdd(n *ast.AssignStmt) string {
	if !e.recursiveAnyClosureBody || n.Tok != token.ADD_ASSIGN || len(n.Lhs) != 1 || len(n.Rhs) != 1 {
		return ""
	}
	lhs, ok := ast.Unparen(n.Lhs[0]).(*ast.Ident)
	if !ok {
		return ""
	}
	dst, ok := e.p.Info.Uses[lhs].(*types.Var)
	if !ok || !types.Identical(dst.Type(), types.Typ[types.Int]) || dst.Pkg() != e.p.Type ||
		dst.Parent() == nil || dst.Parent() == e.p.Type.Scope() || e.slots[dst] || e.recursiveBorrow[dst] != "" {
		return ""
	}
	assertion, ok := ast.Unparen(n.Rhs[0]).(*ast.TypeAssertExpr)
	if !ok || assertion.Type == nil || !types.Identical(e.p.Info.TypeOf(assertion.Type), types.Typ[types.Int]) {
		return ""
	}
	rhs, ok := ast.Unparen(assertion.X).(*ast.Ident)
	if !ok {
		return ""
	}
	src, ok := e.p.Info.Uses[rhs].(*types.Var)
	if !ok || !e.recursiveAnyType(src.Type()) || src.Pkg() != e.p.Type || src.Parent() == nil ||
		src.Parent() == e.p.Type.Scope() || e.slots[src] || e.recursiveBorrow[src] != "" {
		return ""
	}
	target := e.lhs(lhs)
	return "{ let _g_addend = " + e.recursiveAnyCheckedMatch(assertion, types.Typ[types.Int], "Int") +
		"; " + target + " = " + target + ".wrapping_add(_g_addend); }\n"
}
