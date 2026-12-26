package compiler

import (
    "go/ast"
    "go/constant"
    "go/types"
)

// A checked conversion to a type parameter is nonconstant in Go even
// when its operand is constant. The operand's reported default type is
// not an intermediate precision: Go represents the value directly as
// the instantiated type. Keep go/types' constant (including any
// rounding already imposed by a typed constant declaration) and use
// the actual target type for materialization.
func (l *irASTLower) checkedGenericFloatConstant(n *ast.CallExpr, t types.Type) (constant.Value, bool) {
    if l.binding == nil || t == nil || len(n.Args) != 1 || n.Ellipsis.IsValid() {
        return nil, false
    }
    tv, ok := l.p.Info.Types[ast.Unparen(n.Fun)]
    if !ok || !tv.IsType() || tv.Type == nil {
        return nil, false
    }
    parameter, ok := types.Unalias(tv.Type).(*types.TypeParam)
    if !ok || !types.Identical(l.actual(parameter, n), t) {
        return nil, false
    }
    target, ok := types.Unalias(t).Underlying().(*types.Basic)
    if !ok || (target.Kind() != types.Float32 && target.Kind() != types.Float64) {
        return nil, false
    }
    result, ok := l.p.Info.Types[n]
    if !ok || result.Type == nil || result.Value != nil || !types.Identical(l.actual(result.Type, n), t) {
        return nil, false
    }
    input, ok := l.p.Info.Types[ast.Unparen(n.Args[0])]
    if !ok || input.Type == nil || input.Value == nil {
        return nil, false
    }
    switch input.Value.Kind() {
    case constant.Int, constant.Float:
        return input.Value, true
    }
    return nil, false
}
