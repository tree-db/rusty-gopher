package compiler

import (
	"go/ast"
	"go/types"
	"strings"
)

const orderedIntSliceExtremaFeature = "slices.Min/Max over exact []int"

func orderedIntSliceExtremaName(name string) bool {
	return name == "Min" || name == "Max"
}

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
		sel.Sel.Name != "IsSortedFunc" && !orderedRecordComparatorName(sel.Sel.Name) &&
		!orderedIntSliceExtremaName(sel.Sel.Name) {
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
	if id.Name == "IsSortedFunc" {
		return sortedSliceComparatorTypes(p, call, id)
	}
	binary := id.Name == "BinarySearch"
	intExtrema := orderedIntSliceExtremaName(id.Name)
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
		!types.Identical(seq.Elem(), elem) ||
		(intExtrema && !types.Identical(elem, types.Typ[types.Int])) {
		return nil, nil
	}
	// Explicit type arguments may make the formal slice unnamed even
	// when the Go argument itself has a defined slice type. Do not use
	// that assignment conversion to admit an unqualified representation.
	arg := p.Info.TypeOf(call.Args[0])
	if arg == nil || ((intExtrema || !types.Identical(arg, types.Typ[types.UntypedNil])) &&
		!types.Identical(types.Unalias(arg), seq)) {
		return nil, nil
	}
	sig, _ := inst.Type.(*types.Signature)
	want := types.Type(types.Typ[types.Bool])
	if intExtrema {
		want = types.Typ[types.Int]
	}
	if sig == nil || sig.Recv() != nil || sig.Variadic() || sig.Params().Len() != arity ||
		!types.Identical(sig.Params().At(0).Type(), seq) || sig.Results().Len() != arity ||
		!types.Identical(sig.Results().At(arity-1).Type(), want) {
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
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			ast.Inspect(file, func(n ast.Node) bool {
				if c.orderedSliceReadOrder {
					return false
				}
				if x, ok := n.(ast.Expr); ok && e.unevaluatedOrderExpr(x) {
					return false
				}
				if call, ok := n.(*ast.CallExpr); ok {
					// An in-place Compact can also be reached through a
					// compiled helper. Its stock callee is opaque to the
					// same backwards reachability/operand-order proof.
					if c.stockSlicesCompactSeq(p, call) != nil {
						c.orderedSliceReadOrder = true
						return false
					}
					if id := c.standardOrderedSliceRead(p, call); id != nil {
						if seq, _ := orderedSliceReadTypes(p, call, id); seq != nil || orderedRecordComparatorName(id.Name) {
							c.orderedSliceReadOrder = true
							return false
						}
					}
				}
				return true
			})
			if c.orderedSliceReadOrder {
				c.collectOrderedSliceCallees()
				return
			}
		}
	}
}

// Collect the exact ordinary call before any builtin or order fallback.
func (c *Compiler) collectOrderedIntSliceExtremaCalls() {
	if !c.standardOrderedSlices || c.pkgs["slices"] != nil {
		return
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			for _, decl := range file.Decls {
				f, ok := decl.(*ast.FuncDecl)
				if !ok || f.Body == nil {
					continue
				}
				fn, ok := p.Info.Defs[f.Name].(*types.Func)
				if !ok {
					continue
				}
				sig := fn.Type().(*types.Signature)
				if sig.TypeParams().Len() != 0 || sig.RecvTypeParams().Len() != 0 {
					continue
				}
				ast.Inspect(f.Body, func(n ast.Node) bool {
					if x, ok := n.(ast.Expr); ok && e.unevaluatedOrderExpr(x) {
						return false
					}
					call, ok := n.(*ast.CallExpr)
					if !ok {
						return true
					}
					id := c.standardOrderedSliceRead(p, call)
					if id == nil || !orderedIntSliceExtremaName(id.Name) {
						return true
					}
					if seq, _ := orderedSliceReadTypes(p, call, id); seq != nil {
						if c.orderedIntSliceExtremaCalls == nil {
							c.orderedIntSliceExtremaCalls = make(map[*ast.CallExpr]bool)
						}
						c.orderedIntSliceExtremaCalls[call] = true
					}
					return true
				})
			}
		}
	}
}

// Visit evaluated calls while excluding conversions and non-calling builtins.
// A function literal's body is scanned conservatively; an unresolved
// callable, including a function variable, cannot prove absence of a read.
func (e Emitter) orderedSliceCalls(root ast.Node, visit func(*types.Func) bool) bool {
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
		hit = visit(f)
		return !hit
	})
	return hit
}

// Close over direct typed functions once before emission. Opaque calls,
// function values and interface dispatch keep the conservative guard.
// A disjoint ordinary helper, including a recursive component with no edge
// to an unknown or affected call, does not enable it for an unrelated group.
func (c *Compiler) collectOrderedSliceCallees() {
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
	c.orderedSliceCallees = map[*types.Func]bool{}
	callers := map[*types.Func][]*types.Func{}
	var queue []*types.Func
	for fn, body := range bodies {
		e := Emitter{c: c, p: body.p}
		maybe := e.orderedSliceCalls(body.n, func(target *types.Func) bool {
			if _, known := bodies[target]; !known {
				return true
			}
			callers[target] = append(callers[target], fn)
			return false
		})
		c.orderedSliceCallees[fn] = maybe
		if maybe {
			queue = append(queue, fn)
		}
	}
	for i := 0; i < len(queue); i++ {
		for _, caller := range callers[queue[i]] {
			if !c.orderedSliceCallees[caller] {
				c.orderedSliceCallees[caller] = true
				queue = append(queue, caller)
			}
		}
	}
}

func (e Emitter) orderedSliceOrderOperands(group []ast.Expr) bool {
	for _, operand := range group {
		if e.orderedSliceCalls(operand, func(fn *types.Func) bool {
			maybe, known := e.c.orderedSliceCallees[fn]
			return !known || maybe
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
	}
	seq, elem := orderedSliceReadTypes(e.p, call, id)
	intExtrema := orderedIntSliceExtremaName(id.Name)
	if intExtrema && (seq == nil || e.genericName != "" || !e.c.orderedIntSliceExtremaCalls[call]) {
		e.reject(call, orderedIntSliceExtremaFeature+" requires an ordinary direct call")
	}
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
	if intExtrema {
		e.c.usesOrderedIntSliceExtrema = true
		maximum := "false"
		if id.Name == "Max" {
			maximum = "true"
		}
		return "crate::go_slices::int_extremum(" + value + ", " + maximum + ")"
	}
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

const orderedIntSliceExtremaRuntime = `
// Adapted from Go 1.26.3 slices.Min and slices.Max (src/slices/sort.go).
// Copyright 2022 The Go Authors. All rights reserved. See LICENSE-Go.
pub(crate) fn int_extremum(data: Slice<i64>, maximum: bool) -> i64 {
    data.with_values(|values| {
        if maximum {
            values.iter().copied().max().expect("slices.Max: empty list")
        } else {
            values.iter().copied().min().expect("slices.Min: empty list")
        }
    })
}
`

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
