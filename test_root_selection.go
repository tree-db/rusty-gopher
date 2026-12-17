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
					row.Reason = "benchmark workload excluded by --tests unit-examples"
					if r.Kind == "fuzz" {
						row.Reason = "fuzz target and its seed runs excluded by --tests unit-examples"
					}
					omittedDecls[r.decl] = true
					fn := p.Info.Defs[r.decl.Name].(*types.Func)
					omittedFuncs[fn] = true
					omittedLinkTargets[testLinknameSymbol(fn.Pkg().Path(), fn.Name())] = fn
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
