package main

import (
	"encoding/json"
	"go/ast"
	"go/types"
	"path/filepath"
	"sort"
	"strings"
)

const unitExamplesMode = "unit-examples"

type testRootSelection struct {
	testFileRoot
	Go       string `json:"go"`
	Package  string `json:"package"`
	Selected bool   `json:"selected"`
	Reason   string `json:"reason,omitempty"`
}

// Check the complete original test build first. A benchmark/fuzz root is
// removable only as a harness entry, never as a function retained code can
// call. Keep every file, import, helper, type and initializer in this build:
// a package imported only by a skipped body still initializes in Go.
func (c *Compiler) selectUnitExamples(primary, external *Package) {
	roots := []testRootSelection{}
	omittedDecls := map[*ast.FuncDecl]bool{}
	omittedFuncs := map[*types.Func]bool{}
	omittedNames := map[string]bool{}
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
					row.Reason = "benchmark workload excluded by --tests unit-examples"
					if r.Kind == "fuzz" {
						row.Reason = "fuzz target and its seed runs excluded by --tests unit-examples"
					}
					omittedDecls[r.decl] = true
					omittedNames[r.Name] = true
					omittedFuncs[p.Info.Defs[r.decl.Name].(*types.Func)] = true
				case "unit", "example":
					retained++
				default:
					c.bad(r.decl.Pos(), "test-selection", "unknown test root kind "+r.Kind)
				}
				roots = append(roots, row)
			}
		}
	}
	if retained == 0 {
		fail("test-selection", "no registered Go unit tests or runnable stdout examples in selected package")
	}
	if len(omittedDecls) != 0 {
		for _, k := range c.keys() {
			p := c.pkgs[k]
			for _, f := range p.Files {
				for _, group := range f.Comments {
					for _, comment := range group.List {
						if !strings.HasPrefix(comment.Text, "//go:linkname") {
							continue
						}
						fields := strings.Fields(comment.Text)
						if fields[0] != "//go:linkname" {
							continue
						}
						// An alias can refer to a root without a go/types use.
						// Refuse matching names, not unrelated library aliases.
						for _, symbol := range fields[1:] {
							name := symbol[strings.LastIndexByte(symbol, '.')+1:]
							if omittedNames[name] {
								c.bad(comment.Pos(), "test-selection", "Go linkname may reference skipped test root "+name)
							}
						}
					}
				}
				for _, d := range f.Decls {
					if fn, ok := d.(*ast.FuncDecl); ok && omittedDecls[fn] {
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
		for _, p := range []*Package{primary, external} {
			if p == nil {
				continue
			}
			for _, f := range p.Files {
				kept := f.Decls[:0]
				for _, d := range f.Decls {
					if fn, ok := d.(*ast.FuncDecl); ok && omittedDecls[fn] {
						dropTestRootFacts(p.Info, fn)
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
	data, err := json.MarshalIndent(struct {
		Schema  string              `json:"schema"`
		Mode    string              `json:"mode"`
		Package string              `json:"package"`
		Roots   []testRootSelection `json:"roots"`
	}{"go2rust-test-selection/v1", unitExamplesMode, primary.ImportPath, roots}, "", "  ")
	if err != nil {
		fail("test-selection", err.Error())
	}
	c.files["go2rust-test-selection.json"] = append(data, '\n')
}

// Some later semantic checks iterate typed facts directly, not just the AST
// (e.g. ordinary references to an Example). Prune facts for the omitted body
// so those unexecuted references do not affect the retained translation.
func dropTestRootFacts(info *types.Info, decl *ast.FuncDecl) {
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
