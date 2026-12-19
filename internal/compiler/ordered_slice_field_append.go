package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

type orderedSliceAppend struct {
	base      *ast.Ident
	field     *ast.SelectorExpr
	operation *ast.CallExpr
	element   *types.Basic
}

func orderedSliceAppendTarget(p *Package, s *ast.AssignStmt) *orderedSliceAppend {
	if s.Tok != token.ASSIGN || len(s.Lhs) != 1 || len(s.Rhs) != 1 {
		return nil
	}
	dst, ok := ast.Unparen(s.Lhs[0]).(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	appendCall, ok := ast.Unparen(s.Rhs[0]).(*ast.CallExpr)
	if !ok || len(appendCall.Args) != 2 || appendCall.Ellipsis.IsValid() {
		return nil
	}
	id, ok := ast.Unparen(appendCall.Fun).(*ast.Ident)
	if !ok || p.Info.ObjectOf(id) != types.Universe.Lookup("append") {
		return nil
	}
	if _, ok := ast.Unparen(appendCall.Args[1]).(*ast.CallExpr); !ok {
		return nil
	}
	src, ok := ast.Unparen(appendCall.Args[0]).(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	selectDst, selectSrc := p.Info.Selections[dst], p.Info.Selections[src]
	if selectDst == nil || selectSrc == nil || selectDst.Kind() != types.FieldVal ||
		selectSrc.Kind() != types.FieldVal || !selectDst.Indirect() || !selectSrc.Indirect() ||
		len(selectDst.Index()) != 1 || len(selectSrc.Index()) != 1 || selectDst.Obj() != selectSrc.Obj() {
		return nil
	}
	base, ok := ast.Unparen(dst.X).(*ast.Ident)
	if !ok {
		return nil
	}
	sourceBase, ok := ast.Unparen(src.X).(*ast.Ident)
	if !ok {
		return nil
	}
	v, ok := p.Info.ObjectOf(base).(*types.Var)
	if !ok || v != p.Info.ObjectOf(sourceBase) || v.Pkg() != p.Type || v.Parent() == p.Type.Scope() {
		return nil
	}
	ptr, ok := v.Type().(*types.Pointer)
	if !ok {
		return nil
	}
	r, ok := ptr.Elem().(*types.Named)
	if !ok {
		return nil
	}
	if _, ok := r.Underlying().(*types.Struct); !ok {
		return nil
	}
	sl, ok := p.Info.TypeOf(dst).(*types.Slice)
	if !ok {
		return nil
	}
	el, ok := sl.Elem().(*types.Basic)
	if !ok || !genericScalar(el) || el.Kind() != types.Bool && el.Info()&types.IsInteger == 0 {
		return nil
	}
	return &orderedSliceAppend{base: base, field: dst, operation: appendCall, element: el}
}

func (e Emitter) orderedSliceAppendPlan(s *ast.AssignStmt) *orderedSliceAppend {
	p := orderedSliceAppendTarget(e.p, s)
	if p == nil || e.c.heapClasses == "" || e.genericName != "" || e.slotVar(p.base) != nil ||
		e.ptrElem(e.p.Info.TypeOf(p.base)) == nil || e.orderedFieldElementCall(p.operation.Args[1]) == nil {
		return nil
	}
	return p
}

func (e Emitter) emitOrderedSliceAppend(p *orderedSliceAppend) string {
	e.c.usesOrderedSliceFieldStore = true
	e.c.usesSlice = true
	// No field load or mutable borrow precedes the actual callback. Its
	// effects can change the live slice header and must precede a late nil
	// destination fault; append itself uses the pinned heap-profile policy.
	field := name(p.field.Sel.Name)
	width := types.SizesFor("gc", "amd64").Sizeof(p.element)
	return fmt.Sprintf("{ let _g_store_base = %s; let _g_store_elem = %s; let _g_store_hdr = _g_store_base.with(|row| row.%s.clone()); let _g_store_new = _g_store_hdr.append_values(vec![_g_store_elem], %d, false); _g_store_base.with_mut(|row| row.%s = _g_store_new); }\n",
		e.eval(p.base, nil), e.eval(p.operation.Args[1], p.element), field, width, field)
}
