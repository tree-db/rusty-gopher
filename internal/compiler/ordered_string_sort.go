package compiler

import (
	"go/ast"
	"go/types"
)

// Reuse Rust's byte-slice order; a Go string does not have to be UTF-8.
func (e Emitter) exactStringsCompare(call *ast.CallExpr) bool {
	if len(call.Args) != 2 || call.Ellipsis.IsValid() {
		return false
	}
	f := e.c.standardImportedFunc(e.p, call)
	if f == nil || f.Pkg().Path() != "strings" || f.Name() != "Compare" || f.Pkg().Scope().Lookup("Compare") != f {
		return false
	}
	sig := f.Type().(*types.Signature)
	str := types.Typ[types.String]
	return sig.Recv() == nil && sig.TypeParams().Len() == 0 && !sig.Variadic() &&
		sig.Params().Len() == 2 && types.Identical(sig.Params().At(0).Type(), str) && types.Identical(sig.Params().At(1).Type(), str) &&
		sig.Results().Len() == 1 && types.Identical(sig.Results().At(0).Type(), types.Typ[types.Int])
}

func (e Emitter) emitStringsCompare(call *ast.CallExpr) string {
	if !e.skipPanicOrder {
		e.checkSiblingTrapOrder(call.Args, "strings.Compare mixes calls with potentially trapping operands")
		a, b := e.goOperandOrder(call.Args[0]), e.goOperandOrder(call.Args[1])
		if a.freeTrap != nil && b.freeTrap != nil {
			e.reject(call, "sequence the two potentially trapping strings.Compare operands")
		}
	}
	s := types.Typ[types.String]
	return orderedComparisonRust("", "_g_cmp_a.bytes().cmp(_g_cmp_b.bytes())", e.eval(call.Args[0], s), e.eval(call.Args[1], s))
}

// Only a direct, closed, already compiled package function is a new callback
// form. In particular a function slot/parameter, method value or arbitrary
// generic specialization is not an equivalent Rust function-item binding.
func (e Emitter) exactNamedSortComparator(call *ast.CallExpr) *types.Func {
	id := standardExactSlices(e.p, call)
	if id == nil || id.Name != "SortFunc" || e.c.pkgs["slices"] != nil || len(call.Args) != 2 || call.Ellipsis.IsValid() {
		return nil
	}
	i, ok := e.p.Info.Instances[id]
	if !ok || i.TypeArgs.Len() != 2 {
		return nil
	}
	elem := i.TypeArgs.At(1)
	if !types.Identical(elem, types.Typ[types.String]) && !types.Identical(elem, types.Typ[types.Int]) {
		return nil
	}
	var f *types.Func
	switch x := ast.Unparen(call.Args[1]).(type) {
	case *ast.Ident:
		f, _ = e.p.Info.ObjectOf(x).(*types.Func)
	case *ast.SelectorExpr:
		if e.p.Info.Selections[x] == nil {
			if host, ok := ast.Unparen(x.X).(*ast.Ident); ok {
				if pn, ok := e.p.Info.ObjectOf(host).(*types.PkgName); ok {
					f, _ = e.p.Info.ObjectOf(x.Sel).(*types.Func)
					if f != nil && f.Pkg() != pn.Imported() {
						return nil
					}
				}
			}
		}
	}
	if f == nil || f.Pkg() == nil || f.Pkg().Scope().Lookup(f.Name()) != f {
		return nil
	}
	compiled := e.c.pkgs[f.Pkg().Path()]
	if compiled == nil || compiled.Type != f.Pkg() {
		return nil
	}
	s := f.Type().(*types.Signature)
	if s.Recv() != nil || s.TypeParams().Len() != 0 || s.Variadic() || s.Params().Len() != 2 || s.Results().Len() != 1 ||
		!types.Identical(s.Params().At(0).Type(), elem) || !types.Identical(s.Params().At(1).Type(), elem) ||
		!types.Identical(s.Results().At(0).Type(), types.Typ[types.Int]) {
		return nil
	}
	return f
}

func (c *Compiler) collectNewStringOrdering() {
	for _, key := range c.keys() {
		p := c.pkgs[key]
		cmp, sort := false, false
		for _, imp := range p.Type.Imports() {
			cmp = cmp || imp.Path() == "strings" && !c.stringsCompareOrder
			sort = sort || imp.Path() == "slices" && !c.namedSortFuncOrder
		}
		if !cmp && !sort {
			continue
		}
		e := Emitter{c: c, p: p}
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				if !cmp && !sort {
					return false
				}
				if x, ok := n.(ast.Expr); ok {
					// Constant values never emit their children, but the
					// emitter can still lower a short-circuited arm.
					if tv := p.Info.Types[x]; tv.IsType() || tv.Value != nil {
						return false
					}
				}
				if call, ok := n.(*ast.CallExpr); ok {
					if cmp && e.exactStringsCompare(call) {
						cmp, c.stringsCompareOrder = false, true
					}
					if sort && e.exactNamedSortComparator(call) != nil {
						sort, c.namedSortFuncOrder = false, true
					}
				}
				return true
			})
		}
	}
}
