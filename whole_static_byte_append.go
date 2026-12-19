package main

import (
	"go/ast"
	"go/types"
)

// Whole slices of a non-pointer fixed array have no dynamic bounds. Limit
// this sibling-order proof to the whole-array append path that already
// stages an immutable, bounded package-byte array into a fresh nil
// destination (also selecting the existing typed-nil graph fences), not ordinary slices,
// bound expressions, addressable local backing, fields or dereferences.
func (c *Compiler) collectWholeStaticByteAppends() {
	if !c.bytesLexCompareOrder || c.heapClasses == "" {
		return
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{p: p, c: c}
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				if x, ok := n.(ast.Expr); ok && e.unevaluatedOrderExpr(x) {
					return false
				}
				call, ok := n.(*ast.CallExpr)
				if !ok || !typedNilByteAppend(p, call) || !exactFixtureBytes(p.Info.TypeOf(call)) {
					return true
				}
				view, ok := ast.Unparen(call.Args[1]).(*ast.SliceExpr)
				if !ok || view.Slice3 || view.Low != nil || view.High != nil || view.Max != nil {
					return true
				}
				id, ok := ast.Unparen(view.X).(*ast.Ident)
				if !ok {
					return true
				}
				v := e.globalVar(id)
				if v == nil || v.Pkg() != p.Type || v.Exported() {
					return true
				}
				arr, ok := v.Type().(*types.Array)
				if !ok || arr.Len() > 64 || !types.Identical(arr.Elem(), types.Typ[types.Byte]) {
					return true
				}
				if c.wholeStaticByteAppends == nil {
					c.wholeStaticByteAppends = map[*ast.SliceExpr]bool{}
				}
				c.wholeStaticByteAppends[view] = true
				return true
			})
		}
	}
}
