package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"strings"
)

// The parsed original files and all their checked facts remain on this
// side of the qualification boundary. Only the emission view drops
// unselected harness roots; no production declaration or import is copied
// into a synthetic program to obtain a narrower answer.
type externalOriginalTestGraph struct {
	files []*ast.File
	info  *types.Info
}

type externalOriginalUnitSelection struct {
	name                  string
	decl                  *ast.FuncDecl
	primary               *Package
	external              *Package
	typedGraphs           map[*Package]externalOriginalTestGraph
	coveredDormantImports map[*ast.ImportSpec]*types.PkgName
	originalListed        map[string]GoPackage
}

func (c *Compiler) preserveExternalOriginalTypeGraph(p *Package) {
	if c.externalOriginalUnit == nil || p == nil {
		return
	}
	ticket := c.externalOriginalUnit
	original := externalOriginalTestGraph{files: p.Files, info: p.Info}
	ticket.typedGraphs[p] = original
	// Drop-test-root bookkeeping mutates its fact maps. Do not destroy the
	// original type graph needed for later startup/import qualification.
	checked := *p.Info
	checked.Types = maps.Clone(checked.Types)
	checked.Defs = maps.Clone(checked.Defs)
	checked.Uses = maps.Clone(checked.Uses)
	checked.Implicits = maps.Clone(checked.Implicits)
	checked.Selections = maps.Clone(checked.Selections)
	checked.Scopes = maps.Clone(checked.Scopes)
	checked.Instances = maps.Clone(checked.Instances)
	checked.FileVersions = maps.Clone(checked.FileVersions)
	p.Info = &checked
	p.Files = append([]*ast.File(nil), original.files...)
	for i, old := range p.Files {
		if !c.externalOriginalTestFile(old) {
			continue
		}
		file := *old
		file.Decls = append([]ast.Decl(nil), old.Decls...)
		p.Files[i] = &file
		if x, ok := checked.Scopes[old]; ok {
			checked.Scopes[&file] = x
		}
		if x, ok := checked.FileVersions[old]; ok {
			checked.FileVersions[&file] = x
		}
	}
}

func (c *Compiler) externalOriginalTestFile(f *ast.File) bool {
	return f != nil && c.fs.File(f.Pos()) != nil && strings.HasSuffix(c.fs.File(f.Pos()).Name(), "_test.go")
}

// An external original unit is not a published library startup ABI. The
// translated test crate stays cfg(test), and its one admitted harness runs
// the same closed production initializer before observing package state.
func (c *Compiler) planClosedExternalOriginalUnit(tests string, profileOK func() bool) {
	q := c.externalOriginalUnit
	if q == nil || tests != unitExamplesMode || q.primary == nil || q.external == nil ||
		q.external.externalOwner != q.primary || len(q.primary.TestGoFiles) != 0 {
		fail(closedPackageInitFeature, "external-unit startup requires the complete library and its exact external Go test build")
	}
	full := q.typedGraphs[q.external]
	if full.info == nil || len(full.files) == 0 || len(full.info.InitOrder) != 0 {
		fail(closedPackageInitFeature, "external test package initializer effects are not qualified")
	}
	for _, f := range full.files {
		for _, d := range f.Decls {
			if fn, _ := d.(*ast.FuncDecl); fn != nil && fn.Recv == nil && fn.Name.Name == "init" {
				c.bad(fn.Pos(), closedPackageInitFeature, "external test init effects are not qualified")
			}
		}
	}
	order := c.closedInitPackageOrder(q.external)
	if len(order) < 2 || order[len(order)-1] != q.external {
		fail(closedPackageInitFeature, "unable to prove the original external test dependency order")
	}
	production := order[:len(order)-1]
	covered := externalUnitProductionImports(production)
	shared := map[*ast.ImportSpec]*types.PkgName{}
	dormantLog := c.prepareExternalUnitDormantLog(q)
	knownHarness := c.omittedUnitHarness
	retained := 0
	for _, f := range q.external.Files {
		e := Emitter{c: c, p: q.external, test: true}
		for _, im := range f.Imports {
			if c.closedInitLocalImport(q.external, im) {
				continue
			}
			binding := checkedInitImport(q.external, im)
			if binding != nil && e.omittedUnitHarnessImport(im, binding.Imported().Path()) {
				continue
			}
			if stock := dormantLog[im]; stock != nil && stock == binding {
				shared[im] = stock
				continue
			}
			if inherited := externalUnitDormantImport(q.external, im, covered); inherited != nil {
				shared[im] = inherited
				continue
			}
			if binding == nil || !knownHarness[binding.Imported().Path()] ||
				binding.Imported().Path() != "testing" && binding.Imported().Path() != "fmt" ||
				im.Name != nil && (im.Name.Name == "_" || im.Name.Name == ".") {
				c.bad(im.Pos(), closedPackageInitFeature, "external test import lacks an authenticated startup and runtime role")
			}
		}
		for _, row := range c.testFileRoots(q.external, f) {
			if row.decl != q.decl || row.Kind != "unit" {
				c.bad(row.decl.Pos(), closedPackageInitFeature, "expected exactly the selected external test entry")
			}
			retained++
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.GoStmt, *ast.SendStmt, *ast.SelectStmt, *ast.ChanType, *ast.DeferStmt:
				c.bad(n.Pos(), closedPackageInitFeature, "external test can only use one synchronous owned startup thread")
			case *ast.UnaryExpr:
				if x.Op == token.ARROW {
					c.bad(x.Pos(), closedPackageInitFeature, "external test cannot receive on channels in this startup profile")
				}
			case *ast.CallExpr:
				if id, _ := ast.Unparen(x.Fun).(*ast.Ident); id != nil &&
					q.external.Info.Uses[id] == types.Universe.Lookup("recover") {
					c.bad(id.Pos(), closedPackageInitFeature, "external test recovery is not modeled in the startup profile")
				}
			case *ast.SelectorExpr:
				if fn, _ := q.external.Info.Uses[x.Sel].(*types.Func); fn != nil &&
					fn.Pkg() != nil && fn.Pkg().Path() == "testing" {
					switch fn.Name() {
					case "Fatal", "Fatalf", "Error", "Errorf", "Helper":
					default:
						c.bad(x.Pos(), closedPackageInitFeature, "test method can leave the synchronous closed startup profile")
					}
				}
			}
			return true
		})
	}
	if retained != 1 {
		fail(closedPackageInitFeature, "exactly one original external test root must own this startup")
	}
	// The imports above reserve no runtime permission. A repeated exact
	// package load contributes its original initializer through production,
	// and only that independently admitted complete plan can authorize it.
	p := c.planExplicitScalarInit(production, "omit", profileOK)
	if p == nil {
		c.bad(q.decl.Pos(), closedPackageInitFeature, "full library initializer graph is not admitted for the selected external unit")
	}
	p.externalTestOnly = true
	c.closedPackageInit = p
	q.coveredDormantImports = shared
	for _, item := range p.units {
		e := Emitter{c: c, p: item.pkg}
		for _, f := range item.pkg.Files {
			e.checkClosedInitSiblingOrder(f)
		}
	}
	for _, f := range q.external.Files {
		(Emitter{c: c, p: q.external, test: true}).checkClosedInitSiblingOrder(f)
	}
}

// Use physical production import bindings, not path text or a transitive
// importer assumption. The production startup checker still validates each
// actual declaration before any of these external aliases can reach emission.
func externalUnitProductionImports(production []*Package) map[*types.Package]bool {
	covered := map[*types.Package]bool{}
	for _, p := range production {
		imported := map[*types.Package]bool{}
		for _, dep := range p.Type.Imports() {
			imported[dep] = true
		}
		for _, f := range p.Files {
			for _, im := range f.Imports {
				if binding := checkedInitImport(p, im); binding != nil && binding.Pkg() == p.Type &&
					imported[binding.Imported()] {
					covered[binding.Imported()] = true
				}
			}
		}
	}
	return covered
}

func externalUnitDormantImport(p *Package, im *ast.ImportSpec, covered map[*types.Package]bool) *types.PkgName {
	binding := checkedInitImport(p, im)
	if binding == nil || im.Name != nil && (im.Name.Name == "_" || im.Name.Name == ".") ||
		binding.Pkg() != p.Type || !covered[binding.Imported()] {
		return nil
	}
	for _, o := range p.Info.Uses {
		if o == binding {
			return nil
		}
	}
	return binding
}

// The source import and the full Go type graph remain intact. This is a
// no-Rust-use edge only for the selected external test, after a real startup
// plan covered the same package load exactly once.
func (e Emitter) coveredExternalUnitImport(im *ast.ImportSpec, path string) bool {
	q, init := e.c.externalOriginalUnit, e.c.closedPackageInit
	if q == nil || init == nil || !init.externalTestOnly || !e.test || e.p != q.external {
		return false
	}
	binding := q.coveredDormantImports[im]
	return binding != nil && binding == checkedInitImport(e.p, im) &&
		binding.Imported().Path() == path
}
