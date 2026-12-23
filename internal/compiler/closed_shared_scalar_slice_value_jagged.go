package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

type preparedSharedValueJagged struct {
	fn                    *types.Func
	row                   *concreteSharedScalarSliceValue
	outer, inner, element int
	symbol, source        string
}

func sharedValueTildeSlice(t *types.TypeParam) *types.Slice {
	if t == nil {
		return nil
	}
	i, _ := t.Constraint().Underlying().(*types.Interface)
	if i == nil || i.NumMethods() != 0 || i.NumEmbeddeds() != 1 {
		return nil
	}
	u, _ := i.EmbeddedType(0).(*types.Union)
	if u == nil || u.Len() != 1 || !u.Term(0).Tilde() {
		return nil
	}
	s, _ := u.Term(0).Type().(*types.Slice)
	return s
}

func sharedValueGenericFunction(p *Package, n ast.Expr, argc int) (*types.Func, types.Instance) {
	n = ast.Unparen(n)
	switch x := n.(type) {
	case *ast.IndexExpr:
		n = ast.Unparen(x.X)
	case *ast.IndexListExpr:
		n = ast.Unparen(x.X)
	}
	var id *ast.Ident
	switch x := n.(type) {
	case *ast.Ident:
		id = x
	case *ast.SelectorExpr:
		pkg, _ := p.Info.Uses[sharedValueIdent(x.X)].(*types.PkgName)
		f, _ := p.Info.Uses[x.Sel].(*types.Func)
		if pkg == nil || f == nil || pkg.Imported() != f.Pkg() {
			return nil, types.Instance{}
		}
		id = x.Sel
	}
	f, _ := p.Info.Uses[id].(*types.Func)
	i, ok := p.Info.Instances[id]
	if f == nil || !ok || i.TypeArgs.Len() != argc {
		return nil, types.Instance{}
	}
	return f.Origin(), i
}

func sharedValueIdent(n ast.Expr) *ast.Ident {
	id, _ := ast.Unparen(n).(*ast.Ident)
	return id
}

// Bind a completed original row-copy constructor, without enabling an open
// nested-slice ABI or pretending the original ignores excess row count.
// Each initial input index is visited, reading its actual live row before
// invoking the same checked Row method that can reject an excess index.
func (e Emitter) prepareSharedValueJagged(row *concreteSharedScalarSliceValue, d *ast.FuncDecl, symbol string,
	ctors map[*types.Func]preparedSharedValueConstructor, methods map[*ast.FuncDecl]preparedSharedValueSliceBody,
) *preparedSharedValueJagged {
	if e.p == nil || e.p.Info == nil || row == nil || d == nil || d.Recv != nil || d.Body == nil ||
		len(d.Body.List) != 3 || symbol == "" {
		return nil
	}
	p := e.p
	f, ok := p.Info.Defs[d.Name].(*types.Func)
	if !ok || f.Pkg() != p.Type {
		return nil
	}
	sig := f.Type().(*types.Signature)
	if sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 3 || sig.Params().Len() != 3 ||
		sig.Results().Len() != 1 || sig.Results().At(0).Name() != "" ||
		!types.Identical(sig.Params().At(0).Type(), types.Typ[types.Int]) ||
		!types.Identical(sig.Params().At(1).Type(), types.Typ[types.Int]) {
		return nil
	}
	outer, _ := sig.Params().At(2).Type().(*types.TypeParam)
	seq := sharedValueTildeSlice(outer)
	if seq == nil {
		return nil
	}
	inner, _ := seq.Elem().(*types.TypeParam)
	elementSlice := sharedValueTildeSlice(inner)
	if elementSlice == nil {
		return nil
	}
	elem, _ := elementSlice.Elem().(*types.TypeParam)
	// Require the three original dependent formals, not an unrelated
	// receiver type variable nor an additional capability bound.
	if outer == inner || inner == elem || outer == elem || !unconstrainedParam(elem) {
		return nil
	}
	for _, formal := range []*types.TypeParam{outer, inner, elem} {
		at := formal.Index()
		if at < 0 || at >= sig.TypeParams().Len() || sig.TypeParams().At(at) != formal {
			return nil
		}
	}
	owner, _ := sig.Results().At(0).Type().(*types.Named)
	if owner == nil || owner.Origin() != row.named.Origin() || owner.TypeArgs().Len() != 1 ||
		!types.Identical(owner.TypeArgs().At(0), elem) {
		return nil
	}
	decl, _ := d.Body.List[0].(*ast.AssignStmt)
	loop, _ := d.Body.List[1].(*ast.RangeStmt)
	ret, _ := d.Body.List[2].(*ast.ReturnStmt)
	if decl == nil || decl.Tok != token.DEFINE || len(decl.Lhs) != 1 || len(decl.Rhs) != 1 ||
		loop == nil || loop.Tok != token.DEFINE || loop.Body == nil || len(loop.Body.List) != 1 ||
		ret == nil || len(ret.Results) != 1 || listIdent(p.Info, loop.X) != sig.Params().At(2) {
		return nil
	}
	dst, _ := p.Info.Defs[sharedValueIdent(decl.Lhs[0])].(*types.Var)
	factory := sharedValueSliceConstructorCall(decl.Rhs[0])
	if dst == nil || !types.Identical(dst.Type(), owner) || listIdent(p.Info, ret.Results[0]) != dst || factory == nil ||
		factory.Ellipsis.IsValid() || len(factory.Args) != 2 ||
		listIdent(p.Info, factory.Args[0]) != sig.Params().At(0) || listIdent(p.Info, factory.Args[1]) != sig.Params().At(1) {
		return nil
	}
	factoryFn, call := sharedValueGenericFunction(p, factory.Fun, 1)
	if factoryFn == nil || !types.Identical(call.TypeArgs.At(0), elem) ||
		!types.Identical(p.Info.TypeOf(factory), owner) {
		return nil
	}
	factoryPlan := ctors[factoryFn]
	if factoryPlan.source == "" || factoryPlan.usesHelper || factoryPlan.row != row {
		return nil
	}
	index, _ := p.Info.Defs[sharedValueIdent(loop.Key)].(*types.Var)
	element, _ := p.Info.Defs[sharedValueIdent(loop.Value)].(*types.Var)
	stmt, _ := loop.Body.List[0].(*ast.ExprStmt)
	if stmt == nil {
		return nil
	}
	cp := sharedValueSliceConstructorCall(stmt.X)
	if index == nil || !types.Identical(index.Type(), types.Typ[types.Int]) || element == nil ||
		!types.Identical(element.Type(), inner) || cp == nil || cp.Ellipsis.IsValid() ||
		len(cp.Args) != 2 || listIdent(p.Info, cp.Fun) != types.Universe.Lookup("copy") ||
		listIdent(p.Info, cp.Args[1]) != element {
		return nil
	}
	view := sharedValueSliceConstructorCall(cp.Args[0])
	if view == nil || view.Ellipsis.IsValid() || len(view.Args) != 1 || listIdent(p.Info, view.Args[0]) != index ||
		!types.Identical(p.Info.TypeOf(view), types.NewSlice(elem)) {
		return nil
	}
	sel, _ := ast.Unparen(view.Fun).(*ast.SelectorExpr)
	if sel == nil || listIdent(p.Info, sel.X) != dst {
		return nil
	}
	m := p.Info.Selections[sel]
	if m == nil || m.Kind() != types.MethodVal || m.Indirect() || len(m.Index()) != 1 ||
		!types.Identical(m.Recv(), owner) {
		return nil
	}
	viewFn, _ := m.Obj().(*types.Func)
	if viewFn == nil {
		return nil
	}
	proved := false
	for d, body := range methods {
		v, _ := p.Info.Defs[d.Name].(*types.Func)
		if v != nil && v.Origin() == viewFn.Origin() && body.code != "" {
			proved = true
			break
		}
	}
	if !proved || !e.preparedSharedSliceOrder(d.Body) {
		return nil
	}
	rustElement := "i64"
	if row.element.Kind() == types.Uint8 {
		rustElement = "u8"
	}
	target := "__rg_shared_jagged_" + name(f.Name()) + "_" + symbol
	code := fmt.Sprintf("#[allow(non_snake_case)]\npub(crate) fn %s(width: i64, height: i64, jagged: crate::go_slice::Slice<crate::go_slice::Slice<%s>>) -> %s {\n",
		target, rustElement, symbol)
	code += "let _g_result = " + factoryPlan.symbol + "(width, height);\n"
	code += "let _g_range_end = jagged.len();\nfor _g_row in 0.._g_range_end {\n"
	code += "let _g_source_row = jagged.get(_g_row as usize);\n"
	code += "let _g_dest_row = " + symbol + "::" + name(viewFn.Name()) + "(_g_result.clone(), _g_row);\n"
	code += "let _ = _g_dest_row.copy_from(_g_source_row);\n}\n_g_result\n}\n"
	return &preparedSharedValueJagged{fn: f.Origin(), row: row, outer: outer.Index(), inner: inner.Index(),
		element: elem.Index(), symbol: target, source: code}
}

func (q *preparedSharedValueJagged) boundedUse(p *Package, call *ast.CallExpr) bool {
	if q == nil || q.fn == nil || q.row == nil || p == nil || p.Info == nil || call == nil || call.Ellipsis.IsValid() || len(call.Args) != 3 {
		return false
	}
	f, i := sharedValueGenericFunction(p, call.Fun, 3)
	if f != q.fn || !types.Identical(p.Info.TypeOf(call), q.row.named) ||
		!sharedValueSmallDimensions(p.Info, call.Args[0], call.Args[1]) ||
		!types.Identical(i.TypeArgs.At(q.element), q.row.element) {
		return false
	}
	// The first scope is an actual plain [] [] scalar. Named/aliased
	// slice variants need a separate ABI ticket, not a blanket waiver.
	outer, ok := i.TypeArgs.At(q.outer).(*types.Slice)
	inner, ready := i.TypeArgs.At(q.inner).(*types.Slice)
	return ok && ready && types.Identical(outer.Elem(), inner) &&
		types.Identical(inner.Elem(), q.row.element) && types.Identical(p.Info.TypeOf(call.Args[2]), outer)
}
