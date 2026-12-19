package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// A direct typed m[k] = append(m[k], v) need not be refused as an ambiguous
// load alongside a call. The receiver and both key occurrences are stable
// here, and the only appended operand is a plain local or a Go constant.
// Keep the ordinary two-phase map store and the existing heap append lowering.
func (e Emitter) mapSliceSelfAppend(s *ast.AssignStmt) []ast.Expr {
	if !e.c.sliceMapValueOrder || e.c.heapClasses == "" || e.genericName != "" || s.Tok != token.ASSIGN || len(s.Lhs) != 1 || len(s.Rhs) != 1 {
		return nil
	}
	lhs, ok := ast.Unparen(s.Lhs[0]).(*ast.IndexExpr)
	if !ok {
		return nil
	}
	m := e.loweredMapShape(e.p.Info.TypeOf(lhs.X))
	if e.sliceMapValue(m) == nil {
		return nil
	}
	call, ok := ast.Unparen(s.Rhs[0]).(*ast.CallExpr)
	if !ok || len(call.Args) != 2 || call.Ellipsis.IsValid() {
		return nil
	}
	id, ok := call.Fun.(*ast.Ident)
	if !ok || e.p.Info.Uses[id] != types.Universe.Lookup("append") {
		return nil
	}
	rhs, ok := ast.Unparen(call.Args[0]).(*ast.IndexExpr)
	if !ok || !e.sameMapAppendHost(lhs.X, rhs.X) {
		return nil
	}
	key, again := e.p.Info.Types[lhs.Index].Value, e.p.Info.Types[rhs.Index].Value
	if key != nil && again != nil {
		if !constant.Compare(key, token.EQL, again) {
			return nil
		}
	} else if v := e.mapAppendLocal(lhs.Index); v == nil || v != e.mapAppendLocal(rhs.Index) {
		return nil
	}
	value := call.Args[1]
	if e.p.Info.Types[value].Value == nil && e.mapAppendLocal(value) == nil {
		return nil
	}
	return []ast.Expr{lhs.X, lhs.Index, value}
}

func (e Emitter) mapAppendLocal(x ast.Expr) *types.Var {
	id, ok := ast.Unparen(x).(*ast.Ident)
	if !ok || e.slotVar(id) != nil {
		return nil
	}
	v, ok := e.p.Info.ObjectOf(id).(*types.Var)
	if !ok || v.Pkg() != e.p.Type || v.Parent() == e.p.Type.Scope() {
		return nil
	}
	return v
}

func (e Emitter) sameMapAppendHost(a, b ast.Expr) bool {
	if v := e.mapAppendLocal(a); v != nil {
		return v == e.mapAppendLocal(b)
	}
	lhs, l := ast.Unparen(a).(*ast.SelectorExpr)
	rhs, r := ast.Unparen(b).(*ast.SelectorExpr)
	if !l || !r {
		return false
	}
	dst, src := e.p.Info.Selections[lhs], e.p.Info.Selections[rhs]
	if dst == nil || src == nil || dst.Kind() != types.FieldVal || src.Kind() != types.FieldVal || len(dst.Index()) != 1 || len(src.Index()) != 1 || src.Obj() != dst.Obj() {
		return false
	}
	v := e.mapAppendLocal(lhs.X)
	return v != nil && v == e.mapAppendLocal(rhs.X)
}
