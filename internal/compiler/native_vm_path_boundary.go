package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

type nativeVMPathBoundary struct {
	result *nativeVMAppendPathResult
	stack  *nativeVMWireStorage
	begin  *ast.CaseClause
	depth  *types.Var
	marker *ast.CompositeLit
	prior  *ast.CallExpr
	put    *ast.CallExpr
	top    *ast.CallExpr
	out    *ast.AssignStmt
	cast   *ast.TypeAssertExpr
}

// The path collection proof owns only the middle, from frame pop to
// data-array result. This identifies the original saved-depth and
// marker writes before collection, and the depth restore after its
// normal returned path is pushed. The error/label branch stays source.
func prepareNativeVMPathBoundary(result *nativeVMAppendPathResult, storage *nativeVMWireStorage) *nativeVMPathBoundary {
	if result == nil || result.producer == nil || storage == nil || storage.stack == nil ||
		storage.wire != result.producer.values.wire || result.paths == nil || result.exec == nil {
		return nil
	}
	p, w := storage.wire.pkg, storage.wire
	q := &nativeVMPathBoundary{result: result, stack: storage}
	want, _ := p.Type.Scope().Lookup("oppathbegin").(*types.Const)
	if want == nil {
		return nil
	}
	var end *ast.CaseClause
	for _, f := range p.Files {
		par := parentNodes(f)
		arm, _ := par[w.dup].(*ast.BlockStmt)
		if arm == nil {
			continue
		}
		for _, raw := range arm.List {
			a, _ := raw.(*ast.CaseClause)
			if a == nil {
				return nil
			}
			if len(a.List) == 1 && nativeVMWireStackObject(p.Info, a.List[0], want) {
				if q.begin != nil {
					return nil
				}
				q.begin = a
			}
			if len(a.Body) == 5 {
				if s, _ := a.Body[3].(*ast.ExprStmt); s != nil {
					if call, fn := w.method(s.X, 1); call != nil && fn == w.push &&
						ast.Unparen(call.Args[0]) == result.exec {
						if end != nil {
							return nil
						}
						end = a
					}
				}
			}
		}
	}
	if q.begin == nil || end == nil || len(q.begin.Body) != 3 || !q.beginPhase() || !q.endPhase(end.Body[4]) {
		return nil
	}
	return q
}

func (q *nativeVMPathBoundary) stackCall(e ast.Expr, field *types.Var, name string, args int) *ast.CallExpr {
	w, p := q.stack.wire, q.stack.wire.pkg
	c, _ := ast.Unparen(e).(*ast.CallExpr)
	if c == nil || c.Ellipsis.IsValid() || len(c.Args) != args {
		return nil
	}
	s, _ := ast.Unparen(c.Fun).(*ast.SelectorExpr)
	fn := ordinaryVMCallDirectMethod(p.Info, c)
	if s == nil || fn == nil || fn.Name() != name || fn.Pkg() != p.Type {
		return nil
	}
	f, pick := logicalSelector(p.Info, s.X, types.FieldVal, w.env)
	if f == nil || pick == nil || pick.Obj() != field || len(pick.Index()) != 1 {
		return nil
	}
	return c
}

func (q *nativeVMPathBoundary) beginPhase() bool {
	p, w := q.stack.wire.pkg, q.stack.wire
	b := q.begin.Body
	d, _ := b[0].(*ast.ExprStmt)
	m, _ := b[1].(*ast.ExprStmt)
	a := nativeVMF64Assignment(b[2], token.ASSIGN, 1, 1)
	if d == nil || m == nil || a == nil || !q.result.int(a.Rhs[0], 0) {
		return false
	}
	q.prior = q.stackCall(d.X, q.result.paths, "push", 1)
	q.put = q.stackCall(m.X, q.result.paths, "push", 1)
	if q.prior == nil || q.put == nil {
		return false
	}
	_, lhs := logicalSelector(p.Info, a.Lhs[0], types.FieldVal, w.env)
	_, rhs := logicalSelector(p.Info, q.prior.Args[0], types.FieldVal, w.env)
	if lhs == nil || rhs == nil || len(lhs.Index()) != 1 || len(rhs.Index()) != 1 ||
		lhs.Obj() != rhs.Obj() || !types.Identical(lhs.Obj().Type(), types.Typ[types.Int]) {
		return false
	}
	q.depth, _ = lhs.Obj().(*types.Var)
	shape, _ := q.result.frame.Underlying().(*types.Struct)
	lit, _ := ast.Unparen(q.put.Args[0]).(*ast.CompositeLit)
	if q.depth == nil || shape == nil || shape.NumFields() != 2 || lit == nil || len(lit.Elts) != 1 ||
		!types.Identical(p.Info.TypeOf(lit), q.result.frame) {
		return false
	}
	kv, _ := lit.Elts[0].(*ast.KeyValueExpr)
	if kv == nil {
		return false
	}
	key, _ := ast.Unparen(kv.Key).(*ast.Ident)
	value, _ := p.Info.Uses[key].(*types.Var)
	if value == nil || value == q.result.key || !exactRecursiveEmptyInterface(value.Type()) {
		return false
	}
	q.top = q.stackCall(kv.Value, q.stack.stackField, "top", 0)
	if q.top == nil || q.stack.stack.methods[q.stack.stackCalls[q.top]] != "top" {
		return false
	}
	q.marker = lit
	return true
}

func (q *nativeVMPathBoundary) endPhase(stmt ast.Stmt) bool {
	p, w := q.stack.wire.pkg, q.stack.wire
	out := nativeVMF64Assignment(stmt, token.ASSIGN, 1, 1)
	if out == nil {
		return false
	}
	_, field := logicalSelector(p.Info, out.Lhs[0], types.FieldVal, w.env)
	cast, _ := ast.Unparen(out.Rhs[0]).(*ast.TypeAssertExpr)
	if field == nil || field.Obj() != q.depth || len(field.Index()) != 1 ||
		cast == nil || cast.Type == nil || !types.Identical(p.Info.TypeOf(cast.Type), types.Typ[types.Int]) ||
		q.stackCall(cast.X, q.result.paths, "pop", 0) == nil {
		return false
	}
	q.out, q.cast = out, cast
	return true
}

type nativeVMPathBoundaryReady struct {
	source     *nativeVMPathBoundary
	frameRust  string
	valueField string
}

// A real frame owner matches the pushed Depth, record marker, and
// restored read. A separate data route verifies the actual initial top;
// mutable backtrack/fork and path identity roles are not granted here.
func (q *nativeVMPathBoundary) finish(frameRust string,
	ownsPathBoundary func(*Package, *types.Var, *types.Named, *ast.CallExpr, *ast.CallExpr, *ast.TypeAssertExpr) bool,
	ownsMarkerData func(*Package, *ast.CallExpr, *ast.CompositeLit) bool,
) *nativeVMPathBoundaryReady {
	if q == nil || frameRust == "" || ownsPathBoundary == nil || ownsMarkerData == nil {
		return nil
	}
	p := q.stack.wire.pkg
	if !ownsPathBoundary(p, q.result.paths, q.result.frame, q.prior, q.put, q.cast) ||
		!ownsMarkerData(p, q.top, q.marker) {
		return nil
	}
	kv, _ := q.marker.Elts[0].(*ast.KeyValueExpr)
	id, _ := ast.Unparen(kv.Key).(*ast.Ident)
	if id == nil {
		return nil
	}
	return &nativeVMPathBoundaryReady{q, frameRust, name(id.Name)}
}

func (q *nativeVMPathBoundaryReady) beginRust(p *Package, arm *ast.CaseClause, recv string) string {
	if q == nil || q.source == nil || p != q.source.stack.wire.pkg || arm != q.source.begin || recv == "" {
		return ""
	}
	b := q.source
	d, paths, stack := name(b.depth.Name()), name(b.result.paths.Name()), name(b.stack.stackField.Name())
	const path = nativeVMWireStackRustModule + "::PathSlot"
	return fmt.Sprintf("{ let _g_env = %s; let _g_depth = _g_env.with(|e| e.%s); "+
		"_g_env.with(|e| e.%s.clone()).with_mut(|s| s.push(%s::Depth(_g_depth))); "+
		"let _g_mark = _g_env.with(|e| e.%s.clone()).with(|s| s.top()); "+
		"let Ok(_g_data) = _g_mark.take_data() else { unreachable!(\"checked path start receives Go data\") }; "+
		"let _g_record = %s { %s: %s::Nil, %s: _g_data }; "+
		"_g_env.with(|e| e.%s.clone()).with_mut(|s| s.push(%s::Frame(_g_record))); "+
		"_g_env.with_mut(|e| e.%s = 0); }",
		recv, d, paths, path, stack, q.frameRust, name(b.result.key.Name()), ordinaryAnyRustType, q.valueField, paths, path, d)
}

func (q *nativeVMPathBoundaryReady) restoreRust(p *Package, node *ast.AssignStmt, recv string) string {
	if q == nil || q.source == nil || p != q.source.stack.wire.pkg || node != q.source.out || recv == "" {
		return ""
	}
	b := q.source
	return fmt.Sprintf("{ let _g_env = %s; "+
		"let _g_depth = _g_env.with(|e| e.%s.clone()).with_mut(|s| s.pop()); "+
		"let %s::PathSlot::Depth(_g_depth) = _g_depth else { "+
		"unreachable!(\"checked path collector leaves the saved depth\") }; "+
		"_g_env.with_mut(|e| e.%s = _g_depth); }",
		recv, name(b.result.paths.Name()), nativeVMWireStackRustModule, name(b.depth.Name()))
}
