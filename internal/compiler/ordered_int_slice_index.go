package compiler

import (
	"go/ast"
	"go/types"
	"strings"
)

const orderedIntSliceIndexFeature = "slices.Index over exact []int"

// Admit only a direct call to the stock generic function, not a function
// value, a named slice/element ABI, or an arbitrary argument expression.
func (c *Compiler) orderedIntSliceIndexType(p *Package, call *ast.CallExpr) *types.Slice {
	if !c.standardOrderedSlices || c.pkgs["slices"] != nil || len(call.Args) != 2 || call.Ellipsis.IsValid() {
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
	if !ok || sel.Sel.Name != "Index" {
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
	if !ok || fn.Pkg() != pkg.Imported() || fn != pkg.Imported().Scope().Lookup("Index") {
		return nil
	}
	ins, ok := p.Info.Instances[sel.Sel]
	if !ok || ins.TypeArgs.Len() != 2 {
		return nil
	}
	seq, _ := types.Unalias(ins.TypeArgs.At(0)).(*types.Slice)
	word := types.Typ[types.Int]
	if seq == nil || !types.Identical(seq.Elem(), word) || !types.Identical(ins.TypeArgs.At(1), word) {
		return nil
	}
	sig, _ := ins.Type.(*types.Signature)
	if sig == nil || sig.Recv() != nil || sig.Variadic() || sig.Params().Len() != 2 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Params().At(0).Type(), seq) || !types.Identical(sig.Params().At(1).Type(), word) ||
		!types.Identical(sig.Results().At(0).Type(), word) {
		return nil
	}
	id, ok := ast.Unparen(call.Args[0]).(*ast.Ident)
	if !ok {
		return nil
	}
	local := func(id *ast.Ident, want types.Type) bool {
		v, ok := p.Info.ObjectOf(id).(*types.Var)
		return ok && v.Pkg() == p.Type && v.Parent() != nil && v.Parent() != p.Type.Scope() &&
			types.Identical(types.Unalias(v.Type()), want)
	}
	if !local(id, seq) && p.Info.ObjectOf(id) != types.Universe.Lookup("nil") {
		return nil
	}
	target := ast.Unparen(call.Args[1])
	if p.Info.Types[target].Value != nil {
		return seq
	}
	if id, ok := target.(*ast.Ident); ok && local(id, word) {
		return seq
	}
	return nil
}

func (c *Compiler) collectOrderedIntSliceIndexCalls() {
	if !c.standardOrderedSlices || c.pkgs["slices"] != nil {
		return
	}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			physical := c.fs.File(file.Pos())
			if physical == nil {
				continue
			}
			for _, d := range file.Decls {
				f, ok := d.(*ast.FuncDecl)
				if !ok || f.Body == nil || f.Recv != nil || f.Type.TypeParams != nil {
					continue
				}
				fn, ok := p.Info.Defs[f.Name].(*types.Func)
				if !ok {
					continue
				}
				if strings.HasSuffix(physical.Name(), "_test.go") {
					if _, selected := c.testExamples[fn]; !selected {
						continue
					}
				}
				ast.Inspect(f.Body, func(n ast.Node) bool {
					if _, literal := n.(*ast.FuncLit); literal {
						return false
					}
					if x, ok := n.(ast.Expr); ok && e.unevaluatedOrderExpr(x) {
						return false
					}
					if call, ok := n.(*ast.CallExpr); ok {
						if t := c.orderedIntSliceIndexType(p, call); t != nil {
							if c.orderedIntSliceIndexCalls == nil {
								c.orderedIntSliceIndexCalls = make(map[*ast.CallExpr]*types.Slice)
							}
							c.orderedIntSliceIndexCalls[call] = t
						}
					}
					return true
				})
			}
		}
	}
	if len(c.orderedIntSliceIndexCalls) != 0 && !c.orderedSliceReadOrder {
		c.orderedSliceReadOrder = true
		c.collectOrderedSliceCallees()
	}
}

func (e Emitter) orderedIntSliceIndexCall(call *ast.CallExpr) string {
	seq := e.c.orderedIntSliceIndexCalls[call]
	if seq == nil {
		return ""
	}
	if !e.c.orderedSliceReadOrder || e.genericName != "" || e.sliceType(seq, call) == nil {
		e.reject(call, orderedIntSliceIndexFeature+" requires a checked ordinary call")
	}
	e.checkSiblingTrapOrder(call.Args, orderedIntSliceIndexFeature+" arguments mix calls with potentially trapping operands")
	window := e.eval(call.Args[0], seq)
	target := e.eval(call.Args[1], types.Typ[types.Int])
	e.c.usesOrderedIntSliceIndex = true
	return "{ let _g_slice_index_window = " + window +
		"; let _g_slice_index_target: i64 = " + target +
		"; _g_slice_index_window.with_values(|items| items.iter().position(|&value| value == _g_slice_index_target).map_or(-1i64, |i| i as i64)) }"
}
