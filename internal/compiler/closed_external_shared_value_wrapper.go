package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// A value wrapper owned by another ordinary source package may retain a
// single concrete shared-slice record by value. This is layout identity,
// not authority to construct the provider or call an arbitrary method.
type externalSharedValueWrapper struct {
	named  *types.Named
	field  *types.Var
	inner  *concreteSharedScalarSliceValue
	symbol string
}

func checkedExternalSharedValueWrapper(t types.Type, inner *concreteSharedScalarSliceValue, symbol string) *externalSharedValueWrapper {
	n, _ := t.(*types.Named)
	if n == nil || n.Obj() == nil || n.Obj().Pkg() == nil || n.Obj().IsAlias() ||
		n != n.Origin() || n.TypeParams().Len() != 0 || n.Obj().Parent() != n.Obj().Pkg().Scope() ||
		inner == nil || inner.named == nil || inner.named.Obj().Pkg() == n.Obj().Pkg() || symbol == "" {
		return nil
	}
	row, _ := n.Underlying().(*types.Struct)
	if row == nil || row.NumFields() != 1 || row.Tag(0) != "" {
		return nil
	}
	field := row.Field(0)
	if field.Embedded() || field.Exported() || field.Name() == "_" || field.Pkg() != n.Obj().Pkg() ||
		!types.Identical(field.Type(), inner.named) {
		return nil
	}
	return &externalSharedValueWrapper{named: n, field: field, inner: inner, symbol: symbol}
}

func (q *externalSharedValueWrapper) directSelection(p *Package, raw ast.Expr, holder *types.Var) bool {
	s, _ := ast.Unparen(raw).(*ast.SelectorExpr)
	if q == nil || s == nil || listIdent(p.Info, s.X) != holder {
		return false
	}
	pick := p.Info.Selections[s]
	return pick != nil && pick.Kind() == types.FieldVal && !pick.Indirect() &&
		len(pick.Index()) == 1 && pick.Index()[0] == 0 && pick.Obj() == q.field &&
		types.Identical(pick.Recv(), q.named) && types.Identical(pick.Type(), q.inner.named)
}

func (q *externalSharedValueWrapper) rustDecl(qualifiedProvider string) string {
	if q == nil || qualifiedProvider == "" {
		return ""
	}
	return fmt.Sprintf("#[derive(Clone, Debug, Default)]\npub struct %s { pub(crate) %s: %s }\n",
		q.symbol, name(q.field.Name()), qualifiedProvider)
}

type preparedExternalSharedValueExample struct {
	p      *Package
	root   *ast.FuncDecl
	layout *externalSharedValueWrapper
	holder *types.Var
	constructor *ast.CallExpr
	update *ast.CallExpr
	print  *ast.CallExpr
}

// Verify a finite literal nested byte argument. Its elements remain actual
// Go source constants and rows are independent source allocations, not a
// host matrix or a predefined board. This does not authorize dynamic shapes.
func smallExternalByteRows(p *Package, raw ast.Expr, width, height int64) bool {
	outer, _ := ast.Unparen(raw).(*ast.CompositeLit)
	rowType := types.NewSlice(types.Typ[types.Uint8])
	if outer == nil || !types.Identical(p.Info.TypeOf(outer), types.NewSlice(rowType)) ||
		int64(len(outer.Elts)) > height {
		return false
	}
	for _, raw := range outer.Elts {
		row, _ := ast.Unparen(raw).(*ast.CompositeLit)
		if row == nil || !types.Identical(p.Info.TypeOf(row), rowType) || int64(len(row.Elts)) > width {
			return false
		}
		for _, raw := range row.Elts {
			tv := p.Info.Types[ast.Unparen(raw)]
			if tv.Value == nil || tv.Value.Kind() != constant.Int || !types.Identical(tv.Type, types.Typ[types.Uint8]) {
				return false
			}
		}
	}
	return true
}

// This certifies only the external Example's local wrapper creation,
// actual concrete provider store and direct eventual printer call. The
// external printer body and its stock builder lender still must be
// independently prepared before this ticket can be installed.
func prepareExternalSharedValueExample(p, provider *Package, root *ast.FuncDecl, jagged *preparedSharedValueJagged,
	methods map[*ast.FuncDecl]preparedSharedValueSliceBody, setter, printer *types.Func) *preparedExternalSharedValueExample {
	if p == nil || p.Info == nil || p.Type == nil || provider == nil || provider.Info == nil || provider.Type == nil || root == nil || root.Body == nil ||
		len(root.Body.List) != 3 || root.Recv != nil || jagged == nil || jagged.row == nil ||
		!types.Identical(jagged.row.element, types.Typ[types.Uint8]) || setter == nil || printer == nil {
		return nil
	}
	if jagged.row.named.Obj().Pkg() != provider.Type {
		return nil
	}
	rootObj, _ := p.Info.Defs[root.Name].(*types.Func)
	if rootObj == nil || rootObj.Pkg() != p.Type {
		return nil
	}
	sig := rootObj.Type().(*types.Signature)
	if sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 0 || sig.Params().Len() != 0 || sig.Results().Len() != 0 {
		return nil
	}
	var validSetter bool
	for fn, body := range methods {
		// The supplied method object belongs to the actual provider;
		// prepared bodies were checked in that provider's source package.
		obj, _ := provider.Info.Defs[fn.Name].(*types.Func)
		if obj != nil && obj.Origin() == setter.Origin() && body.code != "" {
			validSetter = true
		}
	}
	if !validSetter || setter.Pkg() != jagged.row.named.Obj().Pkg() || printer.Pkg() != p.Type {
		return nil
	}
	local, rhs := listAssign(root.Body.List[0], token.DEFINE)
	holder, _ := p.Info.Defs[sharedValueIdent(local)].(*types.Var)
	lit, _ := ast.Unparen(rhs).(*ast.CompositeLit)
	if holder == nil || holder.Name() == "_" || lit == nil || len(lit.Elts) != 1 ||
		!types.Identical(holder.Type(), p.Info.TypeOf(lit)) {
		return nil
	}
	named, _ := holder.Type().(*types.Named)
	if named == nil {
		return nil
	}
	layout := checkedExternalSharedValueWrapper(named, jagged.row, name(named.Obj().Name()))
	if layout == nil {
		return nil
	}
	slot, _ := lit.Elts[0].(*ast.KeyValueExpr)
	if slot == nil || listIdent(p.Info, slot.Key) != layout.field {
		return nil
	}
	ctor := sharedValueSliceConstructorCall(slot.Value)
	if !jagged.boundedUse(p, ctor) {
		return nil
	}
	w, wok := constant.Int64Val(p.Info.Types[ast.Unparen(ctor.Args[0])].Value)
	h, hok := constant.Int64Val(p.Info.Types[ast.Unparen(ctor.Args[1])].Value)
	if !wok || !hok || w < 0 || h < 0 || !smallExternalByteRows(p, ctor.Args[2], w, h) {
		return nil
	}
	update := externalSharedValueExprCall(root.Body.List[1])
	if update == nil || update.Ellipsis.IsValid() || len(update.Args) != 3 {
		return nil
	}
	sel, _ := ast.Unparen(update.Fun).(*ast.SelectorExpr)
	if sel == nil || !layout.directSelection(p, sel.X, holder) {
		return nil
	}
	pick := p.Info.Selections[sel]
	if pick == nil || pick.Kind() != types.MethodVal || pick.Indirect() || len(pick.Index()) != 1 ||
		!types.Identical(pick.Recv(), jagged.row.named) {
		return nil
	}
	fn, _ := pick.Obj().(*types.Func)
	if fn == nil || fn.Origin() != setter.Origin() {
		return nil
	}
	for i, want := range []types.Type{types.Typ[types.Int], types.Typ[types.Int], types.Typ[types.Uint8]} {
		tv := p.Info.Types[ast.Unparen(update.Args[i])]
		if tv.Value == nil || !types.Identical(tv.Type, want) {
			return nil
		}
	}
	print := externalSharedValueExprCall(root.Body.List[2])
	id := externalSharedValuePrinterCall(p, print, holder, printer)
	if id == nil || len(print.Args) != 0 {
		return nil
	}
	field := ast.Unparen(sel.X).(*ast.SelectorExpr)
	used := map[*ast.Ident]bool{sharedValueIdent(field.X): true, id: true}
	for ref, obj := range p.Info.Uses {
		if obj == holder && !used[ref] {
			return nil
		}
	}
	return &preparedExternalSharedValueExample{p: p, root: root, layout: layout,
		holder: holder, constructor: ctor, update: update, print: print}
}

func externalSharedValueExprCall(stmt ast.Stmt) *ast.CallExpr {
	x, _ := stmt.(*ast.ExprStmt)
	if x == nil {
		return nil
	}
	return sharedValueSliceConstructorCall(x.X)
}

func externalSharedValuePrinterCall(p *Package, call *ast.CallExpr, holder *types.Var, printer *types.Func) *ast.Ident {
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 0 {
		return nil
	}
	sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if sel == nil || listIdent(p.Info, sel.X) != holder {
		return nil
	}
	pick := p.Info.Selections[sel]
	if pick == nil || pick.Kind() != types.MethodVal || pick.Indirect() || len(pick.Index()) != 1 ||
		!types.Identical(pick.Recv(), holder.Type()) {
		return nil
	}
	f, _ := pick.Obj().(*types.Func)
	if f == nil || f.Origin() != printer.Origin() {
		return nil
	}
	sig, _ := pick.Type().(*types.Signature)
	if sig == nil || sig.Variadic() || sig.Params().Len() != 0 || sig.Results().Len() != 0 {
		return nil
	}
	return sharedValueIdent(sel.X)
}
