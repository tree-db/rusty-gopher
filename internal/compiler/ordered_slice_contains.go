package compiler

import (
	"go/ast"
	"go/constant"
	"go/types"
)

const orderedSliceContainsFeature = "slices.Contains over exact []int or []string"

// The stock Contains delegates to a read-only linear index search. For these
// two scalar ABIs it has no user-code equality methods and retains no header.
// Admit a lexical header or nil and a lexical scalar or exact constant.
// String calls also admit two direct record-field reads: a string from a
// lexical value record, or a slice header from a lexical record pointer.
func orderedSliceContainsTypes(p *Package, call *ast.CallExpr, id *ast.Ident) (*types.Slice, *types.Basic) {
	if len(call.Args) != 2 || call.Ellipsis.IsValid() {
		return nil, nil
	}
	ins, ok := p.Info.Instances[id]
	if !ok || ins.TypeArgs.Len() != 2 {
		return nil, nil
	}
	seq, _ := types.Unalias(ins.TypeArgs.At(0)).(*types.Slice)
	elem, _ := types.Unalias(ins.TypeArgs.At(1)).(*types.Basic)
	if seq == nil || elem == nil || (elem.Kind() != types.Int && elem.Kind() != types.String) ||
		!types.Identical(seq.Elem(), elem) {
		return nil, nil
	}
	sig, _ := ins.Type.(*types.Signature)
	if sig == nil || sig.Recv() != nil || sig.Variadic() || sig.Params().Len() != 2 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Params().At(0).Type(), seq) || !types.Identical(sig.Params().At(1).Type(), elem) ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.Bool]) {
		return nil, nil
	}
	window := ast.Unparen(call.Args[0])
	isNil := false
	if id, ok := window.(*ast.Ident); ok {
		isNil = p.Info.ObjectOf(id) == types.Universe.Lookup("nil")
	}
	if !isNil && !orderedContainsLocalType(p, window, seq) &&
		(elem.Kind() != types.String || !orderedContainsField(p, window, seq, true)) {
		return nil, nil
	}
	target := ast.Unparen(call.Args[1])
	if orderedContainsLocalType(p, target, elem) ||
		elem.Kind() == types.String && orderedContainsField(p, target, elem, false) {
		return seq, elem
	}
	info := p.Info.Types[target]
	if info.Type == nil || info.Value == nil {
		return nil, nil
	}
	basic, _ := types.Unalias(info.Type).(*types.Basic)
	if basic != nil && (types.Identical(basic, elem) || basic.Info()&types.IsUntyped != 0) &&
		((elem.Kind() == types.Int && info.Value.Kind() == constant.Int) ||
			(elem.Kind() == types.String && info.Value.Kind() == constant.String)) {
		return seq, elem
	}
	return nil, nil
}

func orderedContainsLocal(p *Package, x ast.Expr) *types.Var {
	id, ok := ast.Unparen(x).(*ast.Ident)
	if !ok {
		return nil
	}
	v, _ := p.Info.ObjectOf(id).(*types.Var)
	if v == nil || v.Pkg() != p.Type || v.Parent() == nil || v.Parent() == p.Type.Scope() {
		return nil
	}
	return v
}

func orderedContainsLocalType(p *Package, x ast.Expr, want types.Type) bool {
	v := orderedContainsLocal(p, x)
	return v != nil && types.Identical(types.Unalias(v.Type()), want)
}

func orderedContainsField(p *Package, x ast.Expr, want types.Type, indirect bool) bool {
	field, ok := ast.Unparen(x).(*ast.SelectorExpr)
	if !ok {
		return false
	}
	sel := p.Info.Selections[field]
	v := orderedContainsLocal(p, field.X)
	if sel == nil || sel.Kind() != types.FieldVal || sel.Indirect() != indirect ||
		len(sel.Index()) != 1 || v == nil || !types.Identical(sel.Recv(), v.Type()) ||
		!types.Identical(p.Info.TypeOf(field), want) {
		return false
	}
	base := types.Unalias(v.Type())
	if indirect {
		ptr, ok := base.(*types.Pointer)
		if !ok {
			return false
		}
		base = types.Unalias(ptr.Elem())
	}
	record, ok := base.(*types.Named)
	if !ok || record.TypeParams().Len() != 0 || record.Obj().Pkg() != p.Type ||
		record.Obj().Parent() != p.Type.Scope() {
		return false
	}
	st, ok := record.Underlying().(*types.Struct)
	if !ok {
		return false
	}
	f := st.Field(sel.Index()[0])
	return sel.Obj() == f && !f.Embedded() && f.Pkg() == p.Type && types.Identical(f.Type(), want)
}

func (e Emitter) emitOrderedSliceContains(call *ast.CallExpr, id *ast.Ident) string {
	seq, elem := orderedSliceContainsTypes(e.p, call, id)
	if seq == nil || !e.c.orderedSliceContainsOrder || e.genericName != "" || e.sliceType(seq, call) == nil {
		e.reject(call, orderedSliceContainsFeature+" requires a checked ordinary call")
	}
	e.checkSiblingTrapOrder(call.Args, orderedSliceContainsFeature+" arguments mix calls with potentially trapping operands")
	window := e.eval(call.Args[0], seq)
	target := e.eval(call.Args[1], elem)
	e.c.usesOrderedSliceContains = true
	// Copy the header first, obtain the value second, and borrow only the
	// visible current window after both reads. Str equality is raw bytes.
	return "{ let _g_slice_contains_window = " + window +
		"; let _g_slice_contains_target: " + e.basic(elem, call) + " = " + target +
		"; _g_slice_contains_window.with_values(|items| items.contains(&_g_slice_contains_target)) }"
}
