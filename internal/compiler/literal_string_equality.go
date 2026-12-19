package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// Find exactly one compiler-proved immutable string operand of a byte-
// equality operation. The caller evaluates the other expression once
// with its established Str ABI. An untyped or ordinary string constant
// has no runtime effects; constant-vs-constant, dynamic-vs-dynamic,
// ordering, defined types, and any implicit boxing stay on the old path.
func literalStringEquality(info *types.Info, n *ast.BinaryExpr) (ast.Expr, string, bool) {
	if n.Op != token.EQL && n.Op != token.NEQ {
		return nil, "", false
	}
	x, y := info.Types[n.X], info.Types[n.Y]
	operand, value, typ := n.X, y, x
	if x.Value != nil {
		operand, value, typ = n.Y, x, y
	}
	if typ.Value != nil || typ.Type == nil || !types.Identical(typ.Type, types.Typ[types.String]) {
		return nil, "", false
	}
	if value.Value == nil || value.Value.Kind() != constant.String || value.Type == nil ||
		(!types.Identical(value.Type, types.Typ[types.String]) && !types.Identical(value.Type, types.Typ[types.UntypedString])) {
		return nil, "", false
	}
	return operand, constant.StringVal(value.Value), true
}
