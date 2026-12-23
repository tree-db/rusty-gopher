package compiler

import (
	"fmt"
	"go/ast"
	"go/types"
	"slices"
)

type ordinaryRetainedStockSite struct {
	call     *ast.CallExpr
	wrapper  *ordinaryRetainedNumericWrapper
	provider *ordinaryRetainedNativeFloat
}

// A file site receipt is partial by design. Owning one already-verified
// function value does not admit the file's import, certify all siblings
// or install any runtime. The closed registry still needs the full
// withVerifiedNumericalProviders check before producing Rust.
type ordinaryRetainedStockFileSites struct {
	compiler *Compiler
	source   *ordinaryRetainedNumeric
	file     *ast.File
	spec     *ast.ImportSpec
	binding  *types.PkgName
	native   map[*ast.SelectorExpr]ordinaryRetainedStockSite
}

func (q *ordinaryRetainedNumeric) prepareRetainedStockFileSites(c *Compiler, p *Package,
	file *ast.File, spec *ast.ImportSpec, choose func(*types.Func, int) *ordinaryRetainedNativeFloat,
) *ordinaryRetainedStockFileSites {
	if q == nil || c == nil || q.pkg != p || p == nil || p.Info == nil || choose == nil ||
		file == nil || !slices.Contains(p.Files, file) || spec == nil || !slices.Contains(file.Imports, spec) ||
		spec.Name != nil && (spec.Name.Name == "_" || spec.Name.Name == ".") {
		return nil
	}
	binding := checkedInitImport(p, spec)
	if binding == nil || binding.Imported() != q.stock || c.pkgs[q.stock.Path()] != nil {
		return nil
	}
	r := &ordinaryRetainedStockFileSites{c, q, file, spec, binding, map[*ast.SelectorExpr]ordinaryRetainedStockSite{}}
	for raw := range ast.Preorder(file) {
		call, _ := raw.(*ast.CallExpr)
		if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 2 {
			continue
		}
		sel, _ := ast.Unparen(call.Args[1]).(*ast.SelectorExpr)
		local, _ := ast.Unparen(call.Fun).(*ast.Ident)
		if sel == nil || local == nil {
			continue
		}
		arg := q.arguments[sel]
		base, _ := ast.Unparen(sel.X).(*ast.Ident)
		if base == nil || p.Info.Uses[base] != binding || p.Info.Uses[sel.Sel] != arg.fn ||
			!q.observesStockValue(p, sel, arg.fn) {
			continue
		}
		fn, _ := p.Info.Uses[local].(*types.Func)
		w := q.wrappers[fn]
		if w == nil || w.arity != arg.arity || !types.Identical(p.Info.TypeOf(sel), w.raw) {
			continue
		}
		provider := choose(arg.fn, w.arity)
		if provider == nil || provider.compiler != c {
			continue
		}
		args := make([]string, w.arity)
		for i := range args {
			args[i] = fmt.Sprintf("_rg_retained_site_arg_%d", i)
		}
		if provider.preview(arg.fn, args) != "" {
			r.native[sel] = ordinaryRetainedStockSite{call, w, provider}
		}
	}
	if len(r.native) == 0 {
		return nil
	}
	return r
}

func (r *ordinaryRetainedStockFileSites) owns(c *Compiler, p *Package,
	file *ast.File, spec *ast.ImportSpec, sel *ast.SelectorExpr, fn *types.Func,
) bool {
	if r == nil || r.compiler != c || r.source.pkg != p || r.file != file || r.spec != spec ||
		checkedInitImport(p, spec) != r.binding || !r.source.observesStockValue(p, sel, fn) {
		return false
	}
	row, present := r.native[sel]
	if !present || row.provider.compiler != c || row.provider.fn != fn || row.provider.arity != row.wrapper.arity ||
		ast.Unparen(row.call.Args[1]) != sel {
		return false
	}
	base, _ := ast.Unparen(sel.X).(*ast.Ident)
	return base != nil && p.Info.Uses[base] == r.binding && p.Info.Uses[sel.Sel] == fn
}
