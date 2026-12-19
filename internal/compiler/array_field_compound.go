package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

func (e Emitter) arrayFieldCompound(s *ast.SelectorExpr, ix ast.Expr, n *ast.AssignStmt) string {
	rhs := n.Rhs[0]
	itemType := e.p.Info.TypeOf(s).(*types.Array).Elem()
	bits, ok := itemType.Underlying().(*types.Basic)
	index := e.p.Info.Types[ix].Value
	owner, id := ast.Unparen(s.X).(*ast.Ident)
	if !ok || bits.Info()&types.IsInteger == 0 || index == nil || !id {
		e.reject(n, "indexed array field compound requires an integer field slot, compile-time index and direct local owner")
	}
	slot, exact := constant.Int64Val(index)
	if !exact || slot < 0 || slot >= e.p.Info.TypeOf(s).(*types.Array).Len() {
		e.reject(ix, "indexed array field compound needs a compile-checked in-bounds slot")
	}
	base, ok := e.p.Info.ObjectOf(owner).(*types.Var)
	if !ok || e.globalVar(owner) != nil {
		e.reject(s, "indexed array field compound needs a direct local owner")
	}
	order := e.goOperandOrder(rhs)
	if order.call || order.unorderedEffect ||
		(order.trap != nil && !e.arrayCompoundCounter(rhs, base)) {
		e.reject(rhs, "indexed array field compound needs an effect-free operand with no independent trap")
	}
	a := e.arrayFieldPlace(s)
	out := "{ " + a.prepare + "let _g_af_view = " + a.using(".shared_view()") +
		"; let _g_af_index = " + e.index(ix) + "; "
	old := "_g_af_view.get(_g_af_index)"
	var value string
	switch n.Tok {
	case token.SHL_ASSIGN, token.SHR_ASSIGN:
		count, unsigned := e.p.Info.TypeOf(rhs).Underlying().(*types.Basic)
		if e.p.Info.Types[rhs].Value == nil && (!unsigned || count.Info()&types.IsUnsigned == 0) {
			e.reject(rhs, "indexed array field shift requires a nonnegative constant or an unsigned count")
		}
		value = e.shift(n.Tok, old, rhs, itemType, n)
	case token.AND_ASSIGN, token.OR_ASSIGN, token.XOR_ASSIGN, token.AND_NOT_ASSIGN:
		op := map[token.Token]string{token.AND_ASSIGN: "&", token.OR_ASSIGN: "|", token.XOR_ASSIGN: "^", token.AND_NOT_ASSIGN: "& !"}[n.Tok]
		value = old + " " + op + " (" + e.eval(rhs, itemType) + ")"
	default:
		e.reject(n, "indexed array field compound supports bitwise operations and shifts")
	}
	return out + "let _g_af_update = " + value + "; _g_af_view.set(_g_af_index, _g_af_update); }\n"
}

// Permit integer computations containing direct scalar field reads of the
// same stable local receiver. The only possible nil access in such an
// expression belongs to that same array owner; its check cannot cross a
// callback, an independent divide/bounds/shift trap, or another pointer.
func (e Emitter) arrayCompoundCounter(x ast.Expr, owner *types.Var) bool {
	if e.p.Info.Types[x].Value != nil {
		return true
	}
	switch x := ast.Unparen(x).(type) {
	case *ast.Ident:
		b, ok := e.p.Info.TypeOf(x).Underlying().(*types.Basic)
		return ok && b.Info()&types.IsInteger != 0
	case *ast.SelectorExpr:
		base, ok := ast.Unparen(x.X).(*ast.Ident)
		field := e.p.Info.Selections[x]
		b, scalar := e.p.Info.TypeOf(x).Underlying().(*types.Basic)
		return ok && e.p.Info.ObjectOf(base) == owner && field != nil &&
			field.Kind() == types.FieldVal && len(field.Index()) == 1 &&
			scalar && b.Info()&types.IsInteger != 0
	case *ast.UnaryExpr:
		return (x.Op == token.ADD || x.Op == token.SUB || x.Op == token.XOR) && e.arrayCompoundCounter(x.X, owner)
	case *ast.BinaryExpr:
		switch x.Op {
		case token.ADD, token.SUB, token.MUL, token.AND, token.OR, token.XOR, token.AND_NOT:
		case token.SHL, token.SHR:
			b, ok := e.p.Info.TypeOf(x.Y).Underlying().(*types.Basic)
			v := e.p.Info.Types[x.Y].Value
			if (v == nil || constant.Sign(v) < 0) && (!ok || b.Info()&types.IsUnsigned == 0) {
				return false
			}
		default:
			return false
		}
		return e.arrayCompoundCounter(x.X, owner) && e.arrayCompoundCounter(x.Y, owner)
	}
	return false
}
