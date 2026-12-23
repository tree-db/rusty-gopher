package compiler

import (
	"encoding/json"
	"go/ast"
	"go/types"
	"path/filepath"
	"sort"
	"strings"
)

const (
	unitExamplesMode   = "unit-examples"
	stdoutExamplesMode = "examples"
)

func rootSelectionMode(mode string) bool {
	return mode == unitExamplesMode || mode == stdoutExamplesMode || mode == namedStockUnitMode
}

type testRootSelection struct {
	testFileRoot
	Go       string `json:"go"`
	Package  string `json:"package"`
	Selected bool   `json:"selected"`
	Reason   string `json:"reason,omitempty"`
}

// Check the complete original test build first. A skipped test root is
// removable only as a harness entry, never as a function retained code can
// call. Keep files, imports, types and initializers in this build: a package
// imported only by a skipped body still initializes in Go. Explicit Example
// omission uses only these root removals; existing non-root pruning remains
// available to existing commands without --omit-example-root.
func (c *Compiler) selectTestRoots(primary, external *Package, mode string, exampleNames, omitUnitNames, omitExampleNames []string, listed map[string]GoPackage) {
	c.unitExamplesSelection = mode == unitExamplesMode
	externalName := c.externalOriginalUnitRequest
	if externalName != "" && (mode != unitExamplesMode || primary == nil || external == nil ||
		len(exampleNames)+len(omitUnitNames)+len(omitExampleNames) != 0) {
		fail("test-selection", "exact external unit needs the complete original module test graph")
	}
	rootOnly := len(omitExampleNames) != 0 || externalName != ""
	var chosen *ast.FuncDecl
	requested := make(map[string]bool, len(exampleNames))
	selected := map[string]bool{}
	for _, name := range exampleNames {
		if name == "" || requested[name] {
			fail("test-selection", "invalid or duplicate requested Example: "+name)
		}
		requested[name] = true
	}
	omitUnits, foundUnits := map[string]bool{}, map[string]bool{}
	for _, name := range omitUnitNames {
		if name == "" || omitUnits[name] {
			fail("test-selection", "invalid or duplicate requested omitted Go unit: "+name)
		}
		omitUnits[name] = true
	}
	if len(omitUnits) != 0 || externalName != "" {
		c.omittedUnitHarness = nativeGoTestHarnessPackages(listed)
		if rootOnly {
			// Combined selection preserves only the exact aliases originally
			// used by an explicitly omitted unit, not an Example-only alias.
			c.omittedUnitHarnessBindings = map[*types.PkgName]bool{}
		}
	}
	omitExamples, foundExamples := map[string]bool{}, map[string]bool{}
	for _, name := range omitExampleNames {
		if name == "" || omitExamples[name] {
			fail("test-selection", "invalid or duplicate requested omitted Example: "+name)
		}
		omitExamples[name] = true
	}
	roots := []testRootSelection{}
	omittedDecls := map[*ast.FuncDecl]bool{}
	benchmarkDecls := map[*ast.FuncDecl]bool{}
	omittedFuncs := map[*types.Func]bool{}
	omittedLinkTargets := map[string]*types.Func{}
	retained := 0
	for _, p := range []*Package{primary, external} {
		if p == nil {
			continue
		}
		for _, f := range p.Files {
			abs := c.fs.File(f.Pos()).Name()
			if !strings.HasSuffix(abs, "_test.go") {
				continue
			}
			rel, err := filepath.Rel(c.root, abs)
			if err != nil || !in(c.root, abs) {
				c.bad(f.Pos(), "test-selection", "test file outside selected source")
			}
			for _, r := range c.testFileRoots(p, f) {
				row := testRootSelection{testFileRoot: r, Go: filepath.ToSlash(rel), Package: p.ImportPath, Selected: true}
				switch r.Kind {
				case "harness":
					c.bad(r.decl.Pos(), "test-harness", "TestMain(*testing.M) is not modeled; root selection cannot omit its effects")
				case "benchmark", "fuzz":
					arg := "B"
					if r.Kind == "fuzz" {
						arg = "F"
					}
					if !goTestSyntax(r.decl, arg) || r.decl.Body == nil {
						c.bad(r.decl.Pos(), "test-selection", "cannot omit a nonstandard Go "+r.Kind+" declaration")
					}
					row.Selected = false
					row.Reason = "benchmark workload excluded by --tests " + mode
					if r.Kind == "fuzz" {
						row.Reason = "fuzz target and its seed runs excluded by --tests " + mode
					}
				case "unit":
					if externalName != "" {
						if !goTestSyntax(r.decl, "T") || r.decl.Body == nil {
							c.bad(r.decl.Pos(), "test-selection", "cannot select or omit a nonstandard Go unit declaration")
						}
						if p == external && r.Name == externalName {
							if chosen != nil {
								c.bad(r.decl.Pos(), "test-selection", "ambiguous external original unit: "+externalName)
							}
							chosen = r.decl
						} else {
							row.Selected = false
							row.Reason = "original unit not selected by --external-unit"
						}
						break
					}
					if mode == stdoutExamplesMode || omitUnits[r.Name] {
						if !goTestSyntax(r.decl, "T") || r.decl.Body == nil {
							c.bad(r.decl.Pos(), "test-selection", "cannot omit a nonstandard Go unit declaration")
						}
						row.Selected = false
						row.Reason = "unit test excluded by --tests examples"
						if omitUnits[r.Name] {
							if foundUnits[r.Name] {
								c.bad(r.decl.Pos(), "test-selection", "ambiguous requested omitted Go unit: "+r.Name)
							}
							foundUnits[r.Name] = true
							row.Reason = "original unit explicitly omitted by --omit-unit-root"
							if c.omittedUnitHarnessBindings != nil {
								ast.Inspect(r.decl, func(n ast.Node) bool {
									if id, ok := n.(*ast.Ident); ok {
										if pkg, ok := p.Info.Uses[id].(*types.PkgName); ok {
											c.omittedUnitHarnessBindings[pkg] = true
										}
									}
									return true
								})
							}
						}
					}
				case "example":
					if externalName != "" {
						row.Selected = false
						row.Reason = "original stdout Example is outside --external-unit"
						break
					}
					if mode == namedStockUnitMode {
						c.bad(r.decl.Pos(), "named-test-build", "named-unit selects original units, not runnable stdout examples")
					}
					if omitExamples[r.Name] {
						if foundExamples[r.Name] {
							c.bad(r.decl.Pos(), "test-selection", "ambiguous requested omitted Example: "+r.Name)
						}
						foundExamples[r.Name] = true
						row.Selected = false
						row.Reason = "original stdout Example explicitly omitted by --omit-example-root"
					} else if mode == stdoutExamplesMode && len(requested) != 0 {
						if !requested[r.Name] {
							row.Selected = false
							row.Reason = "stdout example not selected by --example-root"
						} else {
							if selected[r.Name] {
								c.bad(r.decl.Pos(), "test-selection", "ambiguous requested Example: "+r.Name)
							}
							selected[r.Name] = true
						}
					}
				default:
					c.bad(r.decl.Pos(), "test-selection", "unknown test root kind "+r.Kind)
				}
				if row.Selected {
					retained++
				} else {
					omittedDecls[r.decl] = true
					if externalName != "" {
						ast.Inspect(r.decl, func(n ast.Node) bool {
							if id, _ := n.(*ast.Ident); id != nil {
								if alias, _ := p.Info.Uses[id].(*types.PkgName); alias != nil {
									c.omittedUnitHarnessBindings[alias] = true
								}
							}
							return true
						})
					}
					if r.Kind == "benchmark" {
						benchmarkDecls[r.decl] = true
					}
					fn := p.Info.Defs[r.decl.Name].(*types.Func)
					omittedFuncs[fn] = true
					omittedLinkTargets[testLinknameSymbol(fn.Pkg().Path(), fn.Name())] = fn
				}
				roots = append(roots, row)
			}
		}
	}
	for _, name := range exampleNames {
		if !selected[name] {
			fail("test-selection", "not a runnable stdout Example in selected package: "+name)
		}
	}
	for _, name := range omitUnitNames {
		if !foundUnits[name] {
			fail("test-selection", "not a registered Go unit in selected package: "+name)
		}
	}
	for _, name := range omitExampleNames {
		if !foundExamples[name] {
			fail("test-selection", "not a runnable stdout Example in selected package: "+name)
		}
	}
	if externalName != "" {
		if chosen == nil || retained != 1 {
			fail("test-selection", "not exactly one registered original external Go unit: "+externalName)
		}
		c.externalOriginalUnit = &externalOriginalUnitSelection{
			name: externalName, decl: chosen, primary: primary, external: external,
			typedGraphs: map[*Package]externalOriginalTestGraph{}, originalListed: listed,
		}
	}
	if retained == 0 {
		if mode == stdoutExamplesMode {
			fail("test-selection", "no runnable stdout examples in selected package")
		}
		fail("test-selection", "no registered Go unit tests or runnable stdout examples in selected package")
	}
	packages := []*Package{primary, external}
	var droppedHelpers []testRootSelection
	var droppedExampleHelpers []testRootSelection
	var droppedUnitHelpers []testRootSelection
	var droppedGraph map[ast.Decl]bool
	var graphReceipt []benchmarkFixtureDecl
	if !rootOnly && (mode == unitExamplesMode || mode == namedStockUnitMode) {
		droppedHelpers = c.omitPrivateBenchmarkHelpers(packages, benchmarkDecls, omittedDecls, omittedFuncs, omittedLinkTargets)
		for _, x := range droppedHelpers {
			benchmarkDecls[x.decl] = true
		}
		droppedGraph, graphReceipt = c.omittedBenchmarkFixtureGraph(packages, benchmarkDecls, omittedDecls)
		c.benchmarkFixtureSelection = len(droppedGraph) != 0
		for _, p := range packages {
			if p == nil {
				continue
			}
			for _, f := range p.Files {
				for _, d := range f.Decls {
					if fn, ok := d.(*ast.FuncDecl); ok && droppedGraph[d] {
						omittedDecls[fn] = true
						obj := p.Info.Defs[fn.Name].(*types.Func)
						omittedFuncs[obj] = true
					}
				}
			}
		}
	}
	if mode == stdoutExamplesMode {
		droppedExampleHelpers = c.omitUnreachableExampleHelpers(packages, omittedDecls, omittedFuncs, omittedLinkTargets, len(exampleNames) != 0)
	} else if !rootOnly && (mode == unitExamplesMode || mode == namedStockUnitMode && len(omitUnits) != 0) {
		droppedUnitHelpers = c.omitUnreachableExampleHelpers(packages, omittedDecls, omittedFuncs, omittedLinkTargets, false)
		for i := range droppedUnitHelpers {
			droppedUnitHelpers[i].Kind = "unit-helper"
			if mode == unitExamplesMode {
				droppedUnitHelpers[i].Reason = "unreachable from retained declarations after unit-examples selection"
			} else {
				droppedUnitHelpers[i].Reason = "unreachable from retained declarations after named unit selection"
			}
		}
	}
	var exampleFixtures []benchmarkFixtureDecl
	if mode == stdoutExamplesMode && len(exampleNames) != 0 {
		if plan := c.closedSelectedExampleFixtures(primary, external, omittedDecls, listed); plan != nil {
			exampleFixtures = plan.rows
			droppedGraph = plan.decls
			c.applyClosedExampleImports(external, plan)
		}
	}
	var droppedImports []omittedBenchmarkImport
	var dormantExampleImports []dormantExampleImport
	if len(omittedDecls) != 0 {
		for _, k := range c.keys() {
			p := c.pkgs[k]
			for _, f := range p.Files {
				for _, group := range f.Comments {
					for _, comment := range group.List {
						if !strings.HasPrefix(comment.Text, "//go:linkname ") {
							continue
						}
						fields := strings.Fields(comment.Text)
						if len(fields) != 2 && len(fields) != 3 {
							continue // The ordinary Go build validates pragma syntax.
						}
						// The local name always belongs to the declaring
						// package. Only an explicit target names a linker
						// symbol independently of the Go package scope.
						local, _ := p.Type.Scope().Lookup(fields[1]).(*types.Func)
						if omittedFuncs[local] {
							c.bad(comment.Pos(), "test-selection", "Go linkname may reference skipped test root "+local.Name())
						}
						if len(fields) == 3 {
							if fn := omittedLinkTargets[fields[2]]; fn != nil {
								c.bad(comment.Pos(), "test-selection", "Go linkname may reference skipped test root "+fn.Name())
							}
						}
					}
				}
				for _, d := range f.Decls {
					if fn, ok := d.(*ast.FuncDecl); droppedGraph[d] || ok && omittedDecls[fn] {
						continue
					}
					ast.Inspect(d, func(n ast.Node) bool {
						if id, ok := n.(*ast.Ident); ok {
							if fn, ok := p.Info.Uses[id].(*types.Func); ok && omittedFuncs[fn] {
								c.bad(id.Pos(), "test-selection", "retained code references skipped test root "+fn.Name())
							}
						}
						return true
					})
				}
			}
		}
		if mode == stdoutExamplesMode && len(exampleNames) != 0 {
			dormantExampleImports = c.planDormantExampleBase64(primary, external, listed, omittedDecls)
		}
		if !rootOnly && (mode == unitExamplesMode || mode == namedStockUnitMode) {
			droppedImports = c.planOmittedBenchmarkImports(packages, listed, benchmarkDecls)
			droppedImports = append(droppedImports, c.planOmittedBenchmarkHarnessImports(packages, listed, benchmarkDecls, droppedGraph)...)
		}
		if !rootOnly && mode == unitExamplesMode {
			c.planDormantSamePackageBenchmarkRepeats(primary, benchmarkDecls, omittedDecls)
		}
		for _, p := range []*Package{primary, external} {
			if p == nil {
				continue
			}
			if externalName != "" {
				c.preserveExternalOriginalTypeGraph(p)
			}
			for _, f := range p.Files {
				if externalName != "" && !c.externalOriginalTestFile(f) {
					continue
				}
				kept := f.Decls[:0]
				for _, d := range f.Decls {
					if fn, ok := d.(*ast.FuncDecl); droppedGraph[d] || ok && omittedDecls[fn] {
						dropTestRootFacts(p.Info, d)
					} else {
						kept = append(kept, d)
					}
				}
				f.Decls = kept
			}
		}
	}
	sort.Slice(roots, func(i, j int) bool {
		a, b := roots[i], roots[j]
		if a.Go != b.Go {
			return a.Go < b.Go
		}
		return a.Line < b.Line
	})
	if externalName != "" {
		mode = "external-unit"
	}
	data, err := json.MarshalIndent(struct {
		Schema                string                   `json:"schema"`
		Mode                  string                   `json:"mode"`
		RootOnly              bool                     `json:"root_only,omitempty"`
		Package               string                   `json:"package"`
		Roots                 []testRootSelection      `json:"roots"`
		OmittedHelpers        []testRootSelection      `json:"omitted_benchmark_helpers,omitempty"`
		OmittedExampleHelpers []testRootSelection      `json:"omitted_example_helpers,omitempty"`
		OmittedUnitHelpers    []testRootSelection      `json:"omitted_unit_helpers,omitempty"`
		OmittedImports        []omittedBenchmarkImport `json:"omitted_benchmark_imports,omitempty"`
		DormantExampleImports []dormantExampleImport   `json:"dormant_example_imports,omitempty"`
		OmittedFixtureGraph   []benchmarkFixtureDecl   `json:"omitted_benchmark_fixture_graph,omitempty"`
		ClosedExampleFixtures []benchmarkFixtureDecl   `json:"omitted_closed_example_fixtures,omitempty"`
		ExternalUnit          string                   `json:"external_unit,omitempty"`
	}{"go2rust-test-selection/v1", mode, rootOnly, primary.ImportPath, roots, droppedHelpers, droppedExampleHelpers, droppedUnitHelpers, droppedImports, dormantExampleImports, graphReceipt, exampleFixtures, externalName}, "", "  ")
	if err != nil {
		fail("test-selection", err.Error())
	}
	c.files["go2rust-test-selection.json"] = append(data, '\n')
}

// Prune only an exact, ordinary, unexported test function whose first
// formal is *testing.B, with at least one reference and every reference in
// one of the omitted benchmark roots. Go still typechecks each file/import.
// The existing linkname and retained-source checks run after this decision.
func (c *Compiler) omitPrivateBenchmarkHelpers(packages []*Package, benchmarks, omittedDecls map[*ast.FuncDecl]bool,
	omittedFuncs map[*types.Func]bool, linkTargets map[string]*types.Func) []testRootSelection {
	if len(benchmarks) == 0 {
		return nil
	}
	type candidate struct {
		p              *Package
		decl           *ast.FuncDecl
		file           string
		seen, retained bool
	}
	candidates := make(map[*types.Func]*candidate)
	for _, p := range packages {
		if p == nil {
			continue
		}
		for _, file := range p.Files {
			path := c.fs.File(file.Pos()).Name()
			if !strings.HasSuffix(path, "_test.go") {
				continue
			}
			for _, raw := range file.Decls {
				n, ok := raw.(*ast.FuncDecl)
				if !ok || n.Recv != nil || n.Body == nil || ast.IsExported(n.Name.Name) ||
					n.Type.TypeParams != nil || omittedDecls[n] || n.Name.Name == "init" {
					continue
				}
				fn, _ := p.Info.Defs[n.Name].(*types.Func)
				if fn == nil {
					continue
				}
				sig := fn.Type().(*types.Signature)
				if sig.Params().Len() == 0 {
					continue
				}
				ptr, ok := types.Unalias(sig.Params().At(0).Type()).(*types.Pointer)
				if !ok {
					continue
				}
				named, ok := types.Unalias(ptr.Elem()).(*types.Named)
				if !ok || named.Obj().Name() != "B" || named.Obj().Pkg() == nil || named.Obj().Pkg().Path() != "testing" || c.pkgs["testing"] != nil {
					continue
				}
				rel, err := filepath.Rel(c.root, path)
				if err == nil && in(c.root, path) {
					candidates[fn] = &candidate{p: p, decl: n, file: filepath.ToSlash(rel)}
				}
			}
		}
	}
	if len(candidates) == 0 {
		return nil
	}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		for _, file := range p.Files {
			for _, d := range file.Decls {
				from, _ := d.(*ast.FuncDecl)
				ast.Inspect(d, func(n ast.Node) bool {
					if id, ok := n.(*ast.Ident); ok {
						if fn, ok := p.Info.Uses[id].(*types.Func); ok && candidates[fn] != nil {
							x := candidates[fn]
							x.seen = true
							x.retained = x.retained || !benchmarks[from]
						}
					}
					return true
				})
			}
		}
	}
	var receipts []testRootSelection
	for fn, x := range candidates {
		if !x.seen || x.retained {
			continue
		}
		omittedDecls[x.decl], omittedFuncs[fn] = true, true
		linkTargets[testLinknameSymbol(fn.Pkg().Path(), fn.Name())] = fn
		receipts = append(receipts, testRootSelection{
			testFileRoot: testFileRoot{Kind: "benchmark-helper", Name: fn.Name(), Line: c.fs.Position(x.decl.Pos()).Line, decl: x.decl},
			Go:           x.file, Package: x.p.ImportPath, Reason: "referenced only by omitted benchmark workloads",
		})
	}
	sort.Slice(receipts, func(i, j int) bool {
		if receipts[i].Go != receipts[j].Go {
			return receipts[i].Go < receipts[j].Go
		}
		if receipts[i].Line != receipts[j].Line {
			return receipts[i].Line < receipts[j].Line
		}
		// Distinct original Go declarations can share a source line.
		// Break ties by their physical positions, not map order.
		return receipts[i].decl.Pos() < receipts[j].decl.Pos()
	})
	return receipts
}

// An explicit Go linkname target is an object-file symbol, not a Go
// expression. Match the package prefix used by Go's objabi.PathToPrefix:
// notably, dots in the final path component are encoded, but a domain's
// dots before the final slash stay literal.
func testLinknameSymbol(path, name string) string {
	const hex = "0123456789abcdef"
	var symbol strings.Builder
	slash := strings.LastIndexByte(path, '/')
	for i := 0; i < len(path); i++ {
		b := path[i]
		if b <= ' ' || b == '.' && i > slash || b == '%' || b == '"' || b >= 0x7f {
			symbol.WriteByte('%')
			symbol.WriteByte(hex[b>>4])
			symbol.WriteByte(hex[b&15])
		} else {
			symbol.WriteByte(b)
		}
	}
	symbol.WriteByte('.')
	symbol.WriteString(name)
	return symbol.String()
}

// Some later semantic checks iterate typed facts directly, not just the AST
// (e.g. ordinary references to an Example). Prune facts for the omitted body
// so those unexecuted references do not affect the retained translation.
func dropTestRootFacts(info *types.Info, decl ast.Decl) {
	ast.Inspect(decl, func(n ast.Node) bool {
		if x, ok := n.(ast.Expr); ok {
			delete(info.Types, x)
		}
		if x, ok := n.(*ast.Ident); ok {
			delete(info.Defs, x)
			delete(info.Uses, x)
			delete(info.Instances, x)
		}
		if x, ok := n.(*ast.SelectorExpr); ok {
			delete(info.Selections, x)
		}
		delete(info.Implicits, n)
		delete(info.Scopes, n)
		return true
	})
}

// Find the exact ordinary standard-library initialization closure already
// present in every Go test binary, before any test root is omitted.
func nativeGoTestHarnessPackages(listed map[string]GoPackage) map[string]bool {
	harness := map[string]bool{}
	var walk func(string)
	walk = func(path string) {
		p := listed[path]
		if harness[path] || !p.Standard || !p.Goroot || p.ForTest != "" || p.ImportPath != path {
			return
		}
		harness[path] = true
		for _, dep := range p.Imports {
			walk(dep)
		}
	}
	walk("testing")
	return harness
}

// An alias left by an explicitly omitted Go unit needs no Rust API
// lowering when the verified opaque Go harness already initialized that
// exact standard dependency. In combined selection the exact import binding
// must previously have been used by an explicitly omitted unit. Retained
// identifiers and side-effect aliases are never covered by the rule.
func (e Emitter) omittedUnitHarnessImport(im *ast.ImportSpec, path string) bool {
	if !e.test || !e.c.omittedUnitHarness[path] || e.c.pkgs[path] != nil {
		return false
	}
	pkg := testImportObject(e.p, im)
	if pkg == nil || pkg.Imported().Path() != path ||
		(e.c.omittedUnitHarnessBindings != nil && !e.c.omittedUnitHarnessBindings[pkg]) {
		return false
	}
	for _, o := range e.p.Info.Uses {
		if o == pkg {
			return false
		}
	}
	return true
}
