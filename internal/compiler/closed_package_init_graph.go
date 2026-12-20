package compiler

import (
	"go/ast"
	"go/types"
)

// Only checked local packages are initialized by this command. Their opaque,
// allowlisted standard imports cannot depend on a local package.
func (c *Compiler) selectedInitPackage(t *types.Package) *Package {
	if t == nil {
		return nil
	}
	p := c.pkgs[t.Path()]
	if p == nil || p.Type != t {
		return nil
	}
	return p
}

func checkedInitImport(p *Package, spec *ast.ImportSpec) *types.PkgName {
	binding, _ := p.Info.Implicits[spec].(*types.PkgName)
	if spec.Name != nil {
		binding, _ = p.Info.Defs[spec.Name].(*types.PkgName)
	}
	return binding
}

func (c *Compiler) closedInitLocalImport(p *Package, spec *ast.ImportSpec) bool {
	binding := checkedInitImport(p, spec)
	return binding != nil && c.selectedInitPackage(binding.Imported()) != nil
}

// The pinned stock slices.Grow for []byte has no user call or recover.
// Certify every use of this typed import rather than treating arbitrary
// slices functions (or methods from other origins) as equivalent.
func (c *Compiler) closedInitByteGrowImport(p *Package, file *ast.File, spec *ast.ImportSpec) bool {
	binding := checkedInitImport(p, spec)
	if !c.standardOrderedSlices || binding == nil || binding.Imported().Path() != "slices" ||
		spec.Name != nil && (spec.Name.Name == "_" || spec.Name.Name == ".") {
		return false
	}
	allowed := map[*ast.Ident]bool{}
	bytes := types.NewSlice(types.Typ[types.Byte])
	ast.Inspect(file, func(node ast.Node) bool {
		call, _ := node.(*ast.CallExpr)
		if call == nil || len(call.Args) != 2 || call.Ellipsis.IsValid() {
			return true
		}
		sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if sel == nil {
			return true
		}
		origin, _ := ast.Unparen(sel.X).(*ast.Ident)
		fn, _ := p.Info.ObjectOf(sel.Sel).(*types.Func)
		if origin != nil && p.Info.ObjectOf(origin) == binding && fn != nil &&
			fn.Pkg() == binding.Imported() && fn.Name() == "Grow" &&
			types.Identical(p.Info.TypeOf(call.Args[0]), bytes) &&
			types.Identical(p.Info.TypeOf(call), bytes) {
			allowed[origin] = true
		}
		return true
	})
	for id, object := range p.Info.Uses {
		if object == binding && !allowed[id] {
			return false
		}
	}
	return len(allowed) != 0
}

// A checked original T root already loads the real standard testing package.
// When Go's selected testing metadata directly imports slices, a second
// ordinary slices import with no retained uses adds no initializer to the
// original Go dependency graph. Do not generalize this to arbitrary inactive,
// blank, or dot imports.
func (c *Compiler) closedInitUnusedSlicesImport(p *Package, spec *ast.ImportSpec) bool {
	binding := checkedInitImport(p, spec)
	if !c.stockTestingImportsSlices || !c.standardOrderedSlices || c.heapGoRoot == "" ||
		binding == nil || binding.Imported().Path() != "slices" ||
		spec.Name != nil && (spec.Name.Name == "_" || spec.Name.Name == ".") {
		return false
	}
	for _, obj := range p.Info.Uses {
		if obj == binding {
			return false
		}
	}
	return true
}

func (c *Compiler) closedInitPackageOrder(command *Package) []*Package {
	keys := c.keys()
	reachable := map[*Package]bool{}
	var visit func(*Package)
	visit = func(p *Package) {
		if reachable[p] {
			return
		}
		reachable[p] = true
		for _, imported := range p.Type.Imports() {
			if dep := c.selectedInitPackage(imported); dep != nil {
				visit(dep)
			}
		}
	}
	visit(command)
	if len(reachable) != len(keys) {
		fail(closedPackageInitFeature, "translated packages must be reachable from the selected command")
	}

	// Match Go's sorted ready rule, not DFS import order. When two packages
	// are ready, the lower import path goes first even if its importer was
	// listed later or a different branch led to the other ready package.
	done := map[*Package]bool{}
	order := make([]*Package, 0, len(keys))
	for len(order) < len(keys) {
		advanced := false
		for _, key := range keys {
			p := c.pkgs[key]
			if done[p] {
				continue
			}
			ready := true
			for _, imported := range p.Type.Imports() {
				if dep := c.selectedInitPackage(imported); dep != nil && !done[dep] {
					ready = false
					break
				}
			}
			if ready {
				done[p], advanced = true, true
				order = append(order, p)
				break
			}
		}
		if !advanced {
			fail(closedPackageInitFeature, "cannot establish a closed package dependency initialization order")
		}
	}
	return order
}
