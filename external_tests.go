package main

import (
	"go/ast"
	"path/filepath"
	"slices"
	"strings"
)

// Admit the external-test graph as Go built it. In particular, importing the
// tested package must not silently see a different (test-augmented) API.
func (c *Compiler) addExternalTests(p *Package, variants map[string][]GoPackage, ordinary map[string]bool, stock bool) *Package {
	if p == nil || len(p.XTestGoFiles) == 0 {
		return nil
	}
	stem := p.ImportPath + "_test"
	id := stem + " [" + p.ImportPath + ".test]"
	batch := variants[p.ImportPath]
	if len(batch) != 1 || batch[0].ImportPath != id {
		fail("external-test-graph", "expected only the ordinary library and its one external test variant")
	}
	x := batch[0]
	validOrigin := x.Module != nil && x.Module.Main && x.Module.Dir == c.root
	if stock {
		// The real GOROOT listing marks the original package Standard,
		// and its separately compiled external test Goroot but not
		// Standard. No modules or test-augmented remaps belong here.
		validOrigin = p.Goroot && p.Standard && x.Goroot && !x.Standard && x.Module == nil
	}
	if x.Dir != p.Dir || x.Name != p.Name+"_test" || !validOrigin ||
		!slices.Equal(x.GoFiles, p.XTestGoFiles) || len(x.CgoFiles)+len(x.SFiles)+len(x.TestGoFiles)+len(x.XTestGoFiles) != 0 || len(x.ImportMap) != 0 {
		fail("external-test-graph", "external test package metadata or import map differs from the supported graph")
	}
	if ordinary[stem] || c.pkgs[id] != nil {
		fail("external-test-collision", "external test name collides with a real package: "+stem)
	}
	q := &Package{GoPackage: x}
	seen := map[string]bool{}
	for _, n := range p.GoFiles {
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

func (c *Compiler) checkExternalTests(q *Package, benchmarkReplay bool) {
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
			case "unit":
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
				c.bad(fn.Pos(), "external-test-root", "external test init is not lowered")
			}
		}
	}
	if count == 0 {
		fail("external-test-root", "expected at least one supported external Go unit test or benchmark workload")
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
		for _, imp := range p.Type.Imports() {
			visit(c.pkgs[imp.Path()])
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
