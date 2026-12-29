package compiler

import (
	"go/ast"
	"go/types"
	"maps"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// Admit the external-test graph as Go built it. If Go selected an augmented
// library, only its authentic direct external self-edge may use the library's
// ordinary source import path to address that combined package.
func (c *Compiler) addExternalTests(p *Package, variants map[string][]GoPackage, ordinary map[string]bool, listed map[string]GoPackage, stock bool) *Package {
	if p == nil || len(p.XTestGoFiles) == 0 {
		return nil
	}
	stem := p.ImportPath + "_test"
	id := stem + " [" + p.ImportPath + ".test]"
	batch := variants[p.ImportPath]
	mixed := len(p.TestGoFiles) != 0
	x, ok := listed[id]
	if !ok || x.ForTest != p.ImportPath || !mixed && (len(batch) != 1 || batch[0].ImportPath != id) {
		fail("external-test-graph", "expected the selected library's external test variant")
	}
	validOrigin := x.Module != nil && x.Module.Main && x.Module.Dir == c.root
	if stock {
		// The real GOROOT listing marks the original package Standard
		// and its separately compiled external test Goroot but not Standard.
		validOrigin = p.Goroot && p.Standard && x.Goroot && !x.Standard && x.Module == nil
	}
	if x.Dir != p.Dir || x.Name != p.Name+"_test" || !validOrigin ||
		!slices.Equal(x.GoFiles, p.XTestGoFiles) || len(x.CgoFiles)+len(x.SFiles)+len(x.TestGoFiles)+len(x.XTestGoFiles) != 0 || !mixed && len(x.ImportMap) != 0 {
		fail("external-test-graph", "external test package metadata or import map differs from the supported graph")
	}
	var rebuiltFmt *rebuiltFmtEdge
	var rebuiltRuntimeTesting map[string]rebuiltTestExport
	if mixed {
		rebuiltFmt, rebuiltRuntimeTesting = c.checkMixedTestGraph(p, x, listed)
	}
	if ordinary[stem] || c.pkgs[id] != nil {
		fail("external-test-collision", "external test name collides with a real package: "+stem)
	}
	q := &Package{GoPackage: x, rebuiltFmt: rebuiltFmt, rebuiltRuntimeTesting: rebuiltRuntimeTesting, externalOwner: p}
	seen := map[string]bool{}
	for _, n := range append(slices.Clone(p.GoFiles), p.TestGoFiles...) {
		seen[n] = true
	}
	for _, n := range x.GoFiles {
		if filepath.Base(n) != n || strings.ContainsAny(n, "/\\") || !strings.HasSuffix(n, "_test.go") || seen[n] {
			fail("external-test-graph", "invalid or duplicate external test filename")
		}
		seen[n] = true
		f, err := c.parseGoFile(filepath.Join(x.Dir, n))
		if err != nil {
			fail("go-source", err.Error())
		}
		if f.Name.Name != x.Name {
			c.bad(f.Pos(), "external-test-graph", "external test file has wrong package declaration")
		}
		q.Files = append(q.Files, f)
	}
	c.pkgs[id] = q
	return q
}

// A self dot-import in an authenticated external test package is already
// resolved file by file by go/types. Require that exact typed package object;
// identifier lowering then uses the normal fully qualified Rust crate path.
func (q *Package) externalSelfDotImport(im *ast.ImportSpec) bool {
	owner := q.externalOwner
	if owner == nil || owner.Type == nil || q.Info == nil || im.Name == nil || im.Name.Name != "." {
		return false
	}
	path, err := strconv.Unquote(im.Path.Value)
	if err != nil || path != owner.ImportPath || q.ForTest != owner.ImportPath {
		return false
	}
	imported, ok := q.Info.Defs[im.Name].(*types.PkgName)
	return ok && imported.Name() == "." && imported.Pkg() == q.Type && imported.Imported() == owner.Type
}

// A test run can also list rebuilt dependencies reached only by the generated
// launcher. They are not compiler inputs. Do not collapse a variant reached
// by an actual source package to its ordinary export data.
func (c *Compiler) checkMixedTestGraph(p *Package, x GoPackage, listed map[string]GoPackage) (*rebuiltFmtEdge, map[string]rebuiltTestExport) {
	ordinary := p.ImportPath
	launcher := ordinary + ".test"
	augmented := ordinary + " [" + launcher + "]"
	a, ok := listed[augmented]
	plain, ordinaryOK := listed[ordinary]
	sameModule := func(v GoPackage) bool {
		if p.Module == nil || v.Module == nil {
			return p.Module == nil && v.Module == nil
		}
		return *p.Module == *v.Module
	}
	if !ordinaryOK || plain.ForTest != "" || plain.Export == "" || p.DepOnly || len(p.Match) != 1 ||
		!ok || a.ForTest != ordinary || a.DepOnly || a.Export == "" || a.Dir != p.Dir || a.Name != p.Name ||
		a.Goroot != p.Goroot || a.Standard != p.Standard || !sameModule(a) || !slices.Equal(a.Match, p.Match) ||
		!slices.Equal(a.GoFiles, append(slices.Clone(p.GoFiles), p.TestGoFiles...)) ||
		!slices.Equal(a.TestGoFiles, p.TestGoFiles) || !slices.Equal(a.XTestGoFiles, p.XTestGoFiles) ||
		len(a.CgoFiles)+len(a.SFiles) != 0 || len(a.ImportMap)+len(p.ImportMap) != 0 ||
		x.DepOnly || x.Export == "" || len(x.Match) != 0 || !sameModule(x) {
		fail("external-test-graph", "mixed tests require the exact ordinary, augmented, and external compiled packages")
	}
	seenFiles := map[string]bool{}
	for group, files := range [][]string{p.GoFiles, p.TestGoFiles, x.GoFiles} {
		for _, n := range files {
			if filepath.Base(n) != n || strings.ContainsAny(n, "/\\") || !strings.HasSuffix(n, ".go") ||
				strings.HasSuffix(n, "_test.go") != (group != 0) || seenFiles[n] {
				fail("external-test-graph", "mixed test files do not partition into exact ordinary, internal, and external Go files")
			}
			seenFiles[n] = true
		}
	}
	rebuiltFmt := c.certifyRebuiltFmt(p, x, listed)
	rebuiltRuntimeTesting := c.certifyRebuiltRuntimeTesting(p, x, listed, rebuiltFmt)
	// The selected recompiled exports apply only at this source owner's
	// direct import edges. Launcher-only and other rebuilt rows stay opaque.
	rebuiltImports := make(map[string]string, len(rebuiltRuntimeTesting)+1)
	if rebuiltFmt != nil {
		rebuiltImports["fmt"] = rebuiltFmt.id
	}
	for path, edge := range rebuiltRuntimeTesting {
		rebuiltImports[path] = edge.id
	}
	rebuiltIDs := slices.Collect(maps.Values(rebuiltImports))
	checkEdges := func(root, allowedAugmented, allowedExternal string) {
		seen := map[string]bool{}
		var visit func(string)
		visit = func(id string) {
			if seen[id] {
				return
			}
			seen[id] = true
			v, exists := listed[id]
			if !exists {
				fail("external-test-graph", "missing Go dependency metadata: "+id)
			}
			if id == launcher || v.ForTest != "" && id != allowedAugmented && id != allowedExternal {
				fail("external-test-graph", "unsupported rebuilt Go test dependency: "+id)
			}
			if c.pkgs[id] != nil && len(v.ImportMap) != 0 {
				fail("external-test-graph", "import remap in translated Go source dependency: "+id)
			}
			for _, dep := range v.Imports {
				if id == x.ImportPath && slices.Contains(rebuiltIDs, dep) {
					continue // opaque edge, exact transitive metadata already checked
				}
				visit(dep)
			}
		}
		visit(root)
	}
	checkEdges(ordinary, "", "")
	checkEdges(augmented, augmented, "")
	checkEdges(x.ImportPath, augmented, x.ImportPath)

	// Source-case import literals remain ordinary names. Prove their
	// exact self/opaque resolutions before installing an owner importer.
	want := slices.Clone(p.XTestImports)
	wantRemaps := map[string]string{}
	for i, id := range want {
		switch {
		case id == ordinary:
			wantRemaps[id] = augmented
			want[i] = augmented
		case rebuiltImports[id] != "":
			wantRemaps[id] = rebuiltImports[id]
			want[i] = rebuiltImports[id]
		}
	}
	if !maps.Equal(x.ImportMap, wantRemaps) ||
		!sameTestImportMultiset(x.Imports, want) ||
		!sameTestImportMultiset(a.Imports, append(slices.Clone(p.Imports), p.TestImports...)) ||
		!slices.Equal(a.TestImports, p.TestImports) || !slices.Equal(a.XTestImports, p.XTestImports) {
		fail("external-test-graph", "mixed test imports differ from the exact augmented-library edge")
	}
	return rebuiltFmt, rebuiltRuntimeTesting
}

// Go's augmented listing appends internal-test imports to the normal
// imports, including repeats where both file sets import the same package.
func sameTestImportMultiset(a, b []string) bool {
	a, b = slices.Clone(a), slices.Clone(b)
	slices.Sort(a)
	slices.Sort(b)
	return slices.Equal(a, b)
}

func (c *Compiler) checkExternalTests(q *Package, benchmarkReplay, allowNoRoots bool) {
	count := 0
	for _, f := range q.Files {
		for _, group := range f.Comments {
			for _, comment := range group.List {
				if strings.HasPrefix(comment.Text, "//go:") && !strings.HasPrefix(comment.Text, "//go:build ") {
					c.bad(comment.Pos(), "external-test-root", "external Go compiler directive is not lowered")
				}
			}
		}

		for _, r := range c.testFileRoots(q, f) {
			switch r.Kind {
			case "unit", "example":
			case "benchmark":
				if !benchmarkReplay {
					c.bad(f.Pos(), "external-test-root", "external benchmark requires explicit --bench-replay: "+r.Name)
				}
			default:
				c.bad(f.Pos(), "external-test-root", "external tests cannot include "+r.Kind+" "+r.Name)
			}
			count++
		}
		for _, d := range f.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == "init" {
				table, plan, reason := c.planExternalTableInit(q, f, fn)
				if q.externalInitDecls == nil {
					q.externalInitDecls = map[*ast.FuncDecl]bool{}
				}
				if plan != nil {
					if q.externalTables == nil { q.externalTables = map[*types.Var]*externalTableInit{} }
					q.externalTables[table], q.externalInitDecls[fn] = plan, true
					continue
				}
				if data := c.planExternalStringInit(q, f, fn); data != nil {
					if !c.externalStringInitStock() {
						c.bad(fn.Pos(), "external-test-root", "closed external string init requires the pinned heap profile and stock strings implementation")
					}
					c.externalStringsFolded = true
					if q.externalStringInits == nil { q.externalStringInits = map[*types.Var]externalStringInit{} }
					for v, payload := range data {
						q.externalStringInits[v] = externalStringInit{decl: fn, payload: payload}
					}
					q.externalInitDecls[fn] = true
					continue
				}
				c.bad(fn.Pos(), "external-test-root", "external test init is not lowered: "+reason)
			}
		}
	}
	if count == 0 && !allowNoRoots {
		fail("external-test-root", "expected at least one supported external Go unit test, example, or benchmark workload")
	}
}

func (c *Compiler) markTestOnly(primary *Package) {
	prod := map[string]bool{}
	var visit func(*Package)
	visit = func(p *Package) {
		if p == nil || prod[p.ImportPath] {
			return
		}
		prod[p.ImportPath] = true
		// p.Type may already contain the internal tests and their imports.
		// The ordinary go list row supplies the production edges instead.
		for _, imp := range p.Imports {
			visit(c.pkgs[imp])
		}
	}
	visit(primary)
	c.testOnly = map[string]bool{}
	for k := range c.pkgs {
		if !prod[k] {
			c.testOnly[k] = true
		}
	}
}
