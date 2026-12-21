package compiler

import (
	"go/ast"
	"go/constant"
	"go/types"
)

const orderedSliceContainsFeature = "slices.Contains over exact []int or []string"

// The stock Contains delegates to a read-only linear index search. For these
// two scalar ABIs it has no user-code equality methods and retains no header.
// Admit only a lexical header or nil, and a lexical scalar or exact constant.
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
	local := func(x ast.Expr, want types.Type) bool {
		name, ok := ast.Unparen(x).(*ast.Ident)
		if !ok {
			return false
		}
		v, ok := p.Info.ObjectOf(name).(*types.Var)
		return ok && v.Pkg() == p.Type && v.Parent() != nil && v.Parent() != p.Type.Scope() &&
			types.Identical(types.Unalias(v.Type()), want)
	}
	window, ok := ast.Unparen(call.Args[0]).(*ast.Ident)
	if !ok || (!local(window, seq) && p.Info.ObjectOf(window) != types.Universe.Lookup("nil")) {
		return nil, nil
	}
	target := ast.Unparen(call.Args[1])
	if local(target, elem) {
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
