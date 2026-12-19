package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

func (s *plainSlicePrintScope) printStableSliceHeader(e Emitter, x ast.Expr) bool {
	// Field selections, dereferences, globals, index/view expressions and
	// captured or address-taken identifiers are not invariant headers.
	if t := e.p.Info.TypeOf(x); t != nil {
		if _, ok := types.Unalias(t).(*types.Slice); ok {
			return s.stable(e, x)
		}
	}
	return false
}

func (s *plainSlicePrintScope) printTotalHeaderRead(e Emitter, x ast.Expr) bool {
	n, ok := ast.Unparen(x).(*ast.CallExpr)
	if !ok || n.Ellipsis.IsValid() || len(n.Args) != 1 {
		return false
	}
	// Bare typed builtin only. A shadowed function is a real call; the
	// existing grouped-builtin guard still owns parenthesized callees.
	id, ok := n.Fun.(*ast.Ident)
	if !ok {
		return false
	}
	obj := e.p.Info.Uses[id]
	if obj != types.Universe.Lookup("len") && obj != types.Universe.Lookup("cap") {
		return false
	}
	return s.printStableSliceHeader(e, n.Args[0])
}

// This is a local sibling-read admission, not an optimizer. The ordinary
// emitter still evaluates each expression once and guards actual traps and
// calls. The proof gives no allocation or append capacity guarantee.
func (s *plainSlicePrintScope) printTotalHeaderOperand(e Emitter, x ast.Expr) bool {
	if s.printTotalHeaderRead(e, x) {
		return true
	}
	b, ok := ast.Unparen(x).(*ast.BinaryExpr)
	if !ok {
		return false
	}
	switch b.Op {
	case token.EQL, token.NEQ:
		if e.nilLiteral(b.X) && s.printStableSliceHeader(e, b.Y) ||
			e.nilLiteral(b.Y) && s.printStableSliceHeader(e, b.X) {
			return true
		}
	case token.LSS, token.LEQ, token.GTR, token.GEQ:
	default:
		return false
	}
	c := func(x ast.Expr) bool {
		v := e.p.Info.Types[x].Value
		return v != nil && v.Kind() == constant.Int
	}
	return c(b.X) && s.printTotalHeaderRead(e, b.Y) ||
		c(b.Y) && s.printTotalHeaderRead(e, b.X)
}
