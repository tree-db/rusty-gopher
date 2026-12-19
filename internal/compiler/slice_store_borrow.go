package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// Return an immutable reference to an unshared slice *header*, never a
// RefCell borrow of its backing. Both Go operands still run before set checks
// the index. Fields, package bindings, named/address-taken headers and any
// expression that can call or observe/rebind such state keep the snapshot.
func (e Emitter) borrowStoreHeader(x *ast.IndexExpr, rhs ast.Expr) string {
	id, ok := ast.Unparen(x.X).(*ast.Ident)
	if !ok {
		return ""
	}
	v, ok := e.p.Info.ObjectOf(id).(*types.Var)
	if !ok || v.Pkg() != e.p.Type || v.Parent() == e.p.Type.Scope() ||
		e.slotVar(id) != nil || e.arraySlotVar(id) != nil || e.globalVar(id) != nil {
		return ""
	}
	if _, ok := types.Unalias(v.Type()).(*types.Slice); !ok || !e.quietStoreScalar(x.Index) || !e.quietStoreScalar(rhs) {
		return ""
	}
	return "&" + e.object(v, id.Name)
}

// Only scalar locals, constants, ordinary operators and type conversions.
// Arithmetic may trap, which is fine: the caller changes neither operand
// evaluation order nor when the backing is touched. In particular, do not
// infer purity for a Go call based on its name or its return type.
func (e Emitter) quietStoreScalar(x ast.Expr) bool {
	info := e.p.Info
	t := info.TypeOf(x)
	if t == nil {
		return false
	}
	b, ok := t.Underlying().(*types.Basic)
	if !ok || b.Info()&(types.IsInteger|types.IsBoolean) == 0 {
		return false
	}
	switch v := ast.Unparen(x).(type) {
	case *ast.BasicLit:
		return true
	case *ast.Ident:
		switch obj := info.ObjectOf(v).(type) {
		case *types.Const:
			return true
		case *types.Var:
			return obj.Pkg() == e.p.Type && obj.Parent() != e.p.Type.Scope() &&
				e.slotVar(v) == nil && e.arraySlotVar(v) == nil && e.globalVar(v) == nil
		}
	case *ast.UnaryExpr:
		switch v.Op {
		case token.ADD, token.SUB, token.XOR, token.NOT:
			return e.quietStoreScalar(v.X)
		}
	case *ast.BinaryExpr:
		return e.quietStoreScalar(v.X) && e.quietStoreScalar(v.Y)
	case *ast.CallExpr:
		return len(v.Args) == 1 && !v.Ellipsis.IsValid() && info.Types[v.Fun].IsType() &&
			e.quietStoreScalar(v.Args[0])
	}
	return false
}
