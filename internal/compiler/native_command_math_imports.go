package compiler

import (
	"go/ast"
	"go/types"
	"slices"
	"strconv"
)

// Each physical import must have a complete production consumer roster.
// A type checker result, prospective numeric preview, or sibling file's
// provider does not substitute a stock package's initialization.
type preparedNativeCommandMathImports struct {
	compiler *Compiler
	eager    *preparedNativeCommandMathEager
	numeric  *ordinaryRetainedNumericReady
	scalars  *preparedNativeCommandMathScalarOwners
	supplemental *preparedNativeCommandMathSupplemental
	copysign *preparedNativeRetainedCopysign
	specs    map[*ast.ImportSpec]nativeCommandMathImport
}

type nativeCommandMathImport struct {
	pkg     *Package
	file    *ast.File
	binding *types.PkgName
}

func (c *Compiler) prepareNativeCommandMathImports(order []*Package, eager *preparedNativeCommandMathEager,
	numeric *ordinaryRetainedNumericReady,
	ownsDirect func(*Package, *ast.CallExpr, *types.Func) bool,
) *preparedNativeCommandMathImports {
	if !eager.beforeInit(c, order) || numeric == nil || numeric.source == nil ||
		numeric.source.stock != eager.exp.stock || !slices.Contains(order, numeric.source.pkg) ||
		ownsDirect == nil {
		return nil
	}
	r := &preparedNativeCommandMathImports{compiler: c, eager: eager, numeric: numeric,
		specs: map[*ast.ImportSpec]nativeCommandMathImport{}}
	for _, p := range order {
		for _, f := range p.Files {
			for _, spec := range f.Imports {
				path, err := strconv.Unquote(spec.Path.Value)
				if err != nil {
					return nil
				}
				if path != "math" {
					continue
				}
				alias := checkedInitImport(p, spec)
				if alias == nil || r.specs[spec].binding != nil || alias.Imported() != eager.exp.stock ||
					!inspectNativeCommandMathImport(p, f, spec, alias, numeric, ownsDirect) {
					return nil
				}
				r.specs[spec] = nativeCommandMathImport{pkg: p, file: f, binding: alias}
			}
		}
	}
	if len(r.specs) == 0 {
		return nil
	}
	return r
}

func inspectNativeCommandMathImport(p *Package, file *ast.File, spec *ast.ImportSpec, alias *types.PkgName,
	numeric *ordinaryRetainedNumericReady, ownsDirect func(*Package, *ast.CallExpr, *types.Func) bool,
) bool {
	if p == nil || p.Info == nil || file == nil || spec == nil || alias == nil || alias.Imported() == nil ||
		alias.Imported().Path() != "math" || checkedInitImport(p, spec) != alias || ownsDirect == nil ||
		!slices.Contains(p.Files, file) || !slices.Contains(file.Imports, spec) ||
		spec.Name != nil && (spec.Name.Name == "." || spec.Name.Name == "_") {
		return false
	}
	stock := alias.Imported()
	direct := map[*ast.SelectorExpr]*ast.CallExpr{}
	owned := map[*ast.Ident]bool{}
	seen := map[*ast.Ident]bool{}
	for n := range ast.Preorder(file) {
		switch x := n.(type) {
		case *ast.CallExpr:
			if selected, ok := ast.Unparen(x.Fun).(*ast.SelectorExpr); ok {
				direct[selected] = x
			}
		case *ast.Ident:
			if p.Info.Uses[x] == alias {
				seen[x] = true
			}
		}
	}
	if len(seen) == 0 {
		return false
	}
	for n := range ast.Preorder(file) {
		sel, _ := n.(*ast.SelectorExpr)
		if sel == nil {
			continue
		}
		id, _ := ast.Unparen(sel.X).(*ast.Ident)
		if id == nil || !seen[id] {
			continue
		}
		if owned[id] {
			return false
		}
		owned[id] = true
		if checkedStartupScalarMathConstant(p, sel, stock) {
			continue
		}
		fn, _ := p.Info.Uses[sel.Sel].(*types.Func)
		if fn == nil || fn.Pkg() != stock || stock.Scope().Lookup(fn.Name()) != fn {
			return false
		}
		if call := direct[sel]; call != nil {
			s, _ := fn.Type().(*types.Signature)
			if s == nil || s.Recv() != nil || s.TypeParams().Len() != 0 || s.Variadic() ||
				call.Ellipsis.IsValid() || len(call.Args) != s.Params().Len() || !ownsDirect(p, call, fn) {
				return false
			}
			continue
		}
		if numeric == nil || !numeric.ownsStockValue(p, sel, fn) || numeric.native[fn] == nil {
			return false
		}
	}
	return len(owned) == len(seen)
}

func (q *preparedNativeCommandMathImports) ownsImport(c *Compiler, p *Package, file *ast.File, spec *ast.ImportSpec) bool {
	if q == nil || c == nil || q.compiler != c || p == nil || c.closedPackageInit != nil {
		return false
	}
	r := q.specs[spec]
	return q.eager != nil && q.numeric != nil && q.numeric.source != nil &&
		q.supplemental.matches(c, q.numeric.source.pkg, q.scalars) &&
		q.scalars.matchesSource(c, q.eager.exp) && q.scalars.canInstall(c) &&
		r.pkg == p && r.file == file && r.binding != nil && q.eager.exp.compatible(c) &&
		checkedInitImport(p, spec) == r.binding
}

func (q *preparedNativeCommandMathImports) matchesStartup(c *Compiler, init *closedPackageInitPlan,
	exp *preparedNativeCommandExp, retained *ordinaryRetainedOptionGraph,
) bool {
	return q != nil && q.compiler == c && retained != nil && retained.numeric == q.numeric &&
		q.eager != nil && q.eager.matchesPlan(c, init, exp) &&
		q.numeric != nil && q.numeric.source != nil && q.copysign != nil &&
		q.copysign.family == q.numeric.source && q.scalars != nil && q.copysign.provider == q.scalars.ieee &&
		q.supplemental.matches(c, q.numeric.source.pkg, q.scalars) &&
		q.scalars.matchesSource(c, q.eager.exp) && q.scalars.canInstall(c)
}
