package compiler

import (
	"go/ast"
	"go/types"
	"strings"
)

// These exact stock selectors do not lower function values or same-spelling
// local package functions. IsSortedFunc uses a scoped synchronous literal.
func (c *Compiler) standardOrderedSliceRead(p *Package, call *ast.CallExpr) *ast.Ident {
	if !c.standardOrderedSlices || c.pkgs["slices"] != nil {
		return nil
	}
	fun := ast.Unparen(call.Fun)
	switch x := fun.(type) {
	case *ast.IndexExpr:
		fun = ast.Unparen(x.X)
	case *ast.IndexListExpr:
		fun = ast.Unparen(x.X)
	}
	sel, ok := fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "IsSorted" && sel.Sel.Name != "BinarySearch" &&
		sel.Sel.Name != "IsSortedFunc" && sel.Sel.Name != "Compare" && sel.Sel.Name != "Contains" &&
		!orderedRecordComparatorName(sel.Sel.Name) {
		return nil
	}
	pkgID, ok := ast.Unparen(sel.X).(*ast.Ident)
	if !ok {
		return nil
	}
	pkg, ok := p.Info.ObjectOf(pkgID).(*types.PkgName)
	if !ok || pkg.Imported().Path() != "slices" {
		return nil
	}
	fn, ok := p.Info.ObjectOf(sel.Sel).(*types.Func)
	if !ok || fn.Pkg() != pkg.Imported() || fn != pkg.Imported().Scope().Lookup(sel.Sel.Name) {
		return nil
	}
	if sel.Sel.Name == "Compare" {
		if seq, _ := orderedSliceCompareTypes(p, call, sel.Sel); seq == nil {
			return nil
		}
	}
	if sel.Sel.Name == "Contains" {
		if seq, _ := orderedSliceContainsTypes(p, call, sel.Sel); seq == nil {
			return nil
		}
	}
	if orderedRecordComparatorName(sel.Sel.Name) {
		file := c.fs.File(call.Pos())
		// Keep the existing lexical flat test-record ABI; this does not
		// admit new production records, named slices, or function values.
		if file == nil || !strings.HasSuffix(file.Name(), "_test.go") {
			return nil
		}
		if seq, _, _ := orderedRecordComparatorTypes(p, call, sel.Sel); seq == nil {
			return nil
		}
	}
	return sel.Sel
}

// The existing unnamed slice runtime supports these exact ordered
// Rust scalar representations. No user method can run while borrowed.
func orderedSliceReadTypes(p *Package, call *ast.CallExpr, id *ast.Ident) (*types.Slice, *types.Basic) {
	switch id.Name {
	case "IsSortedFunc":
		return sortedSliceComparatorTypes(p, call, id)
	case "Compare":
		return orderedSliceCompareTypes(p, call, id)
	}
	binary := id.Name == "BinarySearch"
	arity := 1
	if binary {
		arity = 2
	}
	inst, ok := p.Info.Instances[id]
	if !ok || inst.TypeArgs.Len() != 2 || len(call.Args) != arity || call.Ellipsis.IsValid() {
		return nil, nil
	}
	seq, _ := types.Unalias(inst.TypeArgs.At(0)).(*types.Slice)
	elem, _ := types.Unalias(inst.TypeArgs.At(1)).(*types.Basic)
	if seq == nil || !genericScalar(elem) || elem.Info()&(types.IsInteger|types.IsString|types.IsFloat) == 0 ||
		!types.Identical(seq.Elem(), elem) {
		return nil, nil
	}
	// Explicit type arguments may make the formal slice unnamed even
	// when the Go argument itself has a defined slice type. Do not use
	// that assignment conversion to admit an unqualified representation.
	arg := p.Info.TypeOf(call.Args[0])
	if arg == nil || (!types.Identical(arg, types.Typ[types.UntypedNil]) &&
		!types.Identical(types.Unalias(arg), seq)) {
		return nil, nil
	}
	sig, _ := inst.Type.(*types.Signature)
	if sig == nil || sig.Recv() != nil || sig.Variadic() || sig.Params().Len() != arity ||
		!types.Identical(sig.Params().At(0).Type(), seq) || sig.Results().Len() != arity ||
		!types.Identical(sig.Results().At(arity-1).Type(), types.Typ[types.Bool]) {
		return nil, nil
	}
	if binary && (!types.Identical(sig.Params().At(1).Type(), elem) || !types.Identical(sig.Results().At(0).Type(), types.Typ[types.Int])) {
		return nil, nil
	}
	return seq, elem
}

func (c *Compiler) collectOrderedSliceReadOrder() {
	if !c.standardOrderedSlices || c.pkgs["slices"] != nil {
		return
	}
	// A caller can hide the newly admitted call in a later-file or
	// cross-package helper. Apply the existing sibling proof before output.
scan:
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			ast.Inspect(file, func(n ast.Node) bool {
				if c.orderedSliceCompareOrder && c.orderedSliceContainsOrder {
					return false
				}
				if x, ok := n.(ast.Expr); ok && e.unevaluatedOrderExpr(x) {
					return false
				}
				if call, ok := n.(*ast.CallExpr); ok {
					if id := c.standardOrderedSliceRead(p, call); id != nil {
						if id.Name == "Compare" {
							// Do not stop at an earlier IsSorted, BinarySearch,
							// or Compact: Compare has its own early fences.
							c.orderedSliceReadOrder, c.orderedSliceCompareOrder = true, true
							return true
						}
						if id.Name == "Contains" {
							// Contains has its own fallback/capacity guard.
							c.orderedSliceReadOrder, c.orderedSliceContainsOrder = true, true
							return true
						}
						if !c.orderedSliceReadOrder {
							if seq, _ := orderedSliceReadTypes(p, call, id); seq != nil || orderedRecordComparatorName(id.Name) {
								c.orderedSliceReadOrder = true
							}
						}
					}
					// Compact's stock callee is opaque to the same
					// backwards reachability and operand-order proof.
					if !c.orderedSliceReadOrder && c.stockSlicesCompactSeq(p, call) != nil {
						c.orderedSliceReadOrder = true
					}
				}
				return true
			})
			if c.orderedSliceCompareOrder && c.orderedSliceContainsOrder {
				break scan
			}
		}
	}
	if c.orderedSliceReadOrder {
		c.collectOrderedSliceCallees()
	}
}

// Visit evaluated calls while excluding conversions and non-calling builtins.
// A function literal's body is scanned conservatively; an unresolved
// callable, including a function variable, cannot prove absence of a read.
func (e Emitter) walkCheckedOrderCalls(root ast.Node, visit func(*ast.CallExpr, *types.Func) bool) bool {
	if root == nil {
		return false
	}
	hit := false
	ast.Inspect(root, func(n ast.Node) bool {
		if hit {
			return false
		}
		if x, ok := n.(ast.Expr); ok && e.unevaluatedOrderExpr(x) {
			return false
		}
		call, ok := n.(*ast.CallExpr)
		if !ok || e.p.Info.Types[call.Fun].IsType() {
			return true
		}
		fun := ast.Unparen(call.Fun)
		switch x := fun.(type) {
		case *ast.IndexExpr:
			fun = ast.Unparen(x.X)
		case *ast.IndexListExpr:
			fun = ast.Unparen(x.X)
		}
		var obj types.Object
		switch x := fun.(type) {
		case *ast.Ident:
			obj = e.p.Info.ObjectOf(x)
		case *ast.SelectorExpr:
			obj = e.p.Info.ObjectOf(x.Sel)
		case *ast.FuncLit:
			return true // visit the literal body
		}
		if _, builtin := obj.(*types.Builtin); builtin {
			return true
		}
		f, _ := obj.(*types.Func)
		hit = visit(call, f)
		return !hit
	})
	return hit
}

// Close over direct typed functions once before emission. Opaque calls,
// function values and interface dispatch keep the conservative guard.
// A disjoint ordinary helper, including a recursive component with no edge
// to an unknown or affected call, does not enable it for an unrelated group.
func (c *Compiler) collectOrderedSliceCallees() {
	c.orderedSliceCallees = c.checkedOrderCallees(unknownMayReachOrderedSlice)
}

func unknownMayReachOrderedSlice(Emitter, *ast.CallExpr, *types.Func) bool {
	return true
}

// Only absent bodies use the mode-specific policy. Checked direct edges,
// SCC closure and conservative traversal of evaluated operands are shared.
func (c *Compiler) checkedOrderCallees(unknown func(Emitter, *ast.CallExpr, *types.Func) bool) map[*types.Func]bool {
	return c.checkedOrderCalleesWithSeeds(nil, unknown)
}

// A seed is a checked local function with a feature-specific evaluated site
// in its body. It reaches the feature regardless of its outgoing call edges.
func (c *Compiler) checkedOrderCalleesWithSeeds(seeds map[*types.Func]bool, unknown func(Emitter, *ast.CallExpr, *types.Func) bool) map[*types.Func]bool {
	type body struct {
		p *Package
		n *ast.BlockStmt
	}
	bodies := map[*types.Func]body{}
	for _, p := range c.pkgs {
		for _, f := range p.Files {
			for _, raw := range f.Decls {
				if decl, ok := raw.(*ast.FuncDecl); ok && decl.Body != nil {
					if fn, ok := p.Info.Defs[decl.Name].(*types.Func); ok {
						bodies[fn] = body{p, decl.Body}
					}
				}
			}
		}
	}
	reaches := map[*types.Func]bool{}
	callers := map[*types.Func][]*types.Func{}
	var queue []*types.Func
	for fn, body := range bodies {
		e := Emitter{c: c, p: body.p}
		maybe := seeds[fn] || e.walkCheckedOrderCalls(body.n, func(call *ast.CallExpr, target *types.Func) bool {
			if _, known := bodies[target]; !known {
				return unknown(e, call, target)
			}
			callers[target] = append(callers[target], fn)
			return false
		})
		reaches[fn] = maybe
		if maybe {
			queue = append(queue, fn)
		}
	}
	for i := 0; i < len(queue); i++ {
		for _, caller := range callers[queue[i]] {
			if !reaches[caller] {
				reaches[caller] = true
				queue = append(queue, caller)
			}
		}
	}
	return reaches
}

func (e Emitter) orderedSliceOrderOperands(group []ast.Expr) bool {
	return e.checkedOrderOperands(group, e.c.orderedSliceCallees, unknownMayReachOrderedSlice)
}

func (e Emitter) checkedOrderOperands(group []ast.Expr, reaches map[*types.Func]bool, unknown func(Emitter, *ast.CallExpr, *types.Func) bool) bool {
	for _, operand := range group {
		if e.walkCheckedOrderCalls(operand, func(call *ast.CallExpr, fn *types.Func) bool {
			if maybe, known := reaches[fn]; known {
				return maybe
			}
			return unknown(e, call, fn)
		}) {
			return true
		}
	}
	return false
}

func (e Emitter) emitOrderedSliceRead(call *ast.CallExpr, id *ast.Ident) string {
	switch id.Name {
	case "BinarySearchFunc":
		return e.emitRecordBinarySearch(call, id)
	case "MinFunc", "MaxFunc":
		return e.emitRecordSliceExtreme(call, id)
	case "Compare":
		return e.emitOrderedSliceCompare(call, id)
	case "Contains":
		return e.emitOrderedSliceContains(call, id)
	}
	seq, elem := orderedSliceReadTypes(e.p, call, id)
	if seq == nil || e.sliceType(seq, call) == nil {
		if id.Name == "IsSortedFunc" {
			e.reject(call, sortedSliceComparatorDiagnostic)
		}
		e.reject(call, "slices."+id.Name+" requires a direct builtin integer, byte-string or float64 slice")
	}
	if !e.c.orderedSliceReadOrder {
		e.reject(call, "ordered slice read requires prechecked operand order")
	}
	e.checkSiblingTrapOrder(call.Args, "ordered slice read arguments mix calls with potentially trapping operands")
	if id.Name == "IsSortedFunc" {
		return e.emitSortedSliceComparator(call, seq, elem)
	}
	if elem.Kind() == types.Uint8 {
		// Only this exact new, nonescaping conversion feeds the read.
		// A reslice or an alias can observe capacity before our call.
		if x, ok := ast.Unparen(call.Args[0]).(*ast.CallExpr); ok && dynamicStringBytes(e.p.Info, x) {
			e.c.noteByteContentsArgument(call.Args[0])
		}
	}
	// Capture the header, then obtain the search target, before opening
	// a borrow. An effectful target may mutate data sharing this header.
	value := e.eval(call.Args[0], seq)
	suffix := ""
	if elem.Kind() == types.Float64 {
		suffix = "_f64"
	}
	if id.Name == "IsSorted" {
		e.c.usesSortedSliceCheck = true
		return "crate::go_slices::is_sorted" + suffix + "(" + value + ")"
	}
	e.c.usesOrderedSliceSearch = true
	return "{ let _g_ordered_slice = " + value +
		"; let _g_ordered_target: " + e.basic(elem, call) + " = " + e.eval(call.Args[1], elem) +
		"; crate::go_slices::binary_search" + suffix + "(_g_ordered_slice, _g_ordered_target) }"
}

const orderedSliceSharedRuntime = `
fn ordered_f64_less(a: &f64, b: &f64) -> bool {
    a < b || (a.is_nan() && !b.is_nan())
}
`

const sortedSliceCheckRuntime = `
pub fn is_sorted<T: Ord + Clone + Default>(data: Slice<T>) -> bool {
    data.with_values(|values| values.windows(2).rev().all(|x| x[0] <= x[1]))
}
pub fn is_sorted_f64(data: Slice<f64>) -> bool {
    data.with_values(|values| values.windows(2).rev().all(|x| !ordered_f64_less(&x[1], &x[0])))
}
`

const orderedSliceSearchRuntime = `
fn lower_bound<T>(values: &[T], target: &T, less: impl Fn(&T, &T) -> bool) -> usize {
    let (mut left, mut right) = (0, values.len());
    while left < right {
        let mid = left + (right - left) / 2;
        if less(&values[mid], target) { left = mid + 1; } else { right = mid; }
    }
    left
}
pub fn binary_search<T: Ord + Clone + Default>(data: Slice<T>, target: T) -> (i64, bool) {
    data.with_values(|values| {
        let at = lower_bound(values, &target, |a, b| a < b);
        (at as i64, values.get(at) == Some(&target))
    })
}
pub fn binary_search_f64(data: Slice<f64>, target: f64) -> (i64, bool) {
    data.with_values(|values| {
        let at = lower_bound(values, &target, ordered_f64_less);
        (at as i64, values.get(at).is_some_and(|v| *v == target || (v.is_nan() && target.is_nan())))
    })
}
`
