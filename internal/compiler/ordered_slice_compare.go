package compiler

import (
	"go/ast"
	"go/types"
)

const orderedSliceCompareFeature = "slices.Compare"
const orderedSliceCompareAdapter = "slices.Compare (borrowed builtin []int or raw-byte []string)"

func orderedSliceCompareTypes(p *Package, call *ast.CallExpr, id *ast.Ident) (*types.Slice, *types.Basic) {
	instance, ok := p.Info.Instances[id]
	if !ok || instance.TypeArgs.Len() != 2 || len(call.Args) != 2 || call.Ellipsis.IsValid() {
		return nil, nil
	}
	seq, _ := types.Unalias(instance.TypeArgs.At(0)).(*types.Slice)
	elem, _ := types.Unalias(instance.TypeArgs.At(1)).(*types.Basic)
	if seq == nil || elem == nil || (elem.Kind() != types.Int && elem.Kind() != types.String) ||
		!types.Identical(seq.Elem(), elem) {
		return nil, nil
	}
	sig, _ := instance.Type.(*types.Signature)
	if sig == nil || sig.Recv() != nil || sig.Variadic() || sig.Params().Len() != 2 ||
		sig.Results().Len() != 1 || !types.Identical(sig.Results().At(0).Type(), types.Typ[types.Int]) {
		return nil, nil
	}
	for i, arg := range call.Args {
		actual := p.Info.TypeOf(arg)
		if !types.Identical(sig.Params().At(i).Type(), seq) || actual == nil ||
			(!types.Identical(actual, types.Typ[types.UntypedNil]) && !types.Identical(types.Unalias(actual), seq)) {
			return nil, nil
		}
	}
	return seq, elem
}

// A call's result is sequenced, but a free read of a mutable slice header
// or a field inside a sibling operand is not. When either operand may call,
// accept only stable lexical snapshots or direct compiled local functions
// with stable inputs. A function can mutate shared backing, which is why
// the emitted comparison does not borrow until both arguments have run.
func (e Emitter) orderedSliceCompareUnstableInput(call *ast.CallExpr) ast.Expr {
	if !e.goOperandOrder(call.Args[0]).call && !e.goOperandOrder(call.Args[1]).call {
		return nil
	}
	stable := func(x ast.Expr) bool {
		x = ast.Unparen(x)
		if e.p.Info.Types[x].Value != nil || e.nilLiteral(x) {
			return true
		}
		id, ok := x.(*ast.Ident)
		if !ok {
			return false
		}
		v, ok := e.p.Info.ObjectOf(id).(*types.Var)
		return ok && v.Pkg() == e.p.Type && v.Parent() != nil &&
			v.Parent() != e.p.Type.Scope() && !e.openScalarUnstableVar(v)
	}
	for _, arg := range call.Args {
		if stable(arg) {
			continue
		}
		invoke, ok := ast.Unparen(arg).(*ast.CallExpr)
		if !ok || invoke.Ellipsis.IsValid() {
			return arg
		}
		id, ok := ast.Unparen(invoke.Fun).(*ast.Ident)
		if !ok {
			return arg
		}
		fn, _ := e.p.Info.ObjectOf(id).(*types.Func)
		if fn == nil || fn.Pkg() != e.p.Type || fn.Parent() != e.p.Type.Scope() {
			return arg
		}
		sig := fn.Type().(*types.Signature)
		if sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 0 {
			return arg
		}
		for _, input := range invoke.Args {
			if !stable(input) {
				return input
			}
		}
	}
	return nil
}

func (e Emitter) checkOrderedSliceCompareSnapshots(call *ast.CallExpr) {
	if input := e.orderedSliceCompareUnstableInput(call); input != nil {
		e.reject(input, orderedSliceCompareFeature+" effectful arguments require direct local calls with stable lexical inputs")
	}
}

func (e Emitter) emitOrderedSliceCompare(call *ast.CallExpr, id *ast.Ident) string {
	seq, _ := orderedSliceCompareTypes(e.p, call, id)
	if seq == nil || !e.c.orderedSliceReadOrder || !e.c.orderedSliceCompareOrder || e.sliceType(seq, call) == nil {
		e.reject(call, orderedSliceCompareFeature+" requires checked unnamed []int or []string arguments")
	}
	e.checkSiblingTrapOrder(call.Args, orderedSliceCompareFeature+" arguments mix calls with potentially trapping operands")
	e.checkOrderedSliceCompareSnapshots(call)
	e.c.usesOrderedSliceCompare = true
	return "{ let _g_compare_left = " + e.eval(call.Args[0], seq) +
		"; let _g_compare_right = " + e.eval(call.Args[1], seq) +
		"; crate::go_slices::compare_ordered(_g_compare_left, _g_compare_right) }"
}

// Legacy Str's Ord is over its raw Vec<u8>, not a decoded or lossy string.
// Immutable window borrows compose even if the two headers share backing.
const orderedSliceCompareRuntime = `
pub fn compare_ordered<T: Ord + Clone + Default>(left: Slice<T>, right: Slice<T>) -> i64 {
    left.with_values(|l| right.with_values(|r| match l.cmp(r) {
        std::cmp::Ordering::Less => -1,
        std::cmp::Ordering::Equal => 0,
        std::cmp::Ordering::Greater => 1,
    }))
}
`
