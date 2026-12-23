package compiler

import (
	"go/ast"
	"go/doc"
	"go/types"
	"path/filepath"
	"sort"
	"strings"
)

type privateExampleHelper struct {
	p       *Package
	decl    *ast.FuncDecl
	file    string
	docOnly      bool
	generic      bool
}

func plainExampleHelper(n *ast.FuncDecl, docOnly bool) bool {
	return n.Type.TypeParams == nil && exampleHelperShape(n, docOnly)
}

func exampleHelperShape(n *ast.FuncDecl, docOnly bool) bool {
	if n.Recv != nil || n.Body == nil || (ast.IsExported(n.Name.Name) && !docOnly) ||
		n.Name.Name == "init" || n.Name.Name == "_" {
		return false
	}
	if n.Doc != nil {
		for _, comment := range n.Doc.List {
			if strings.HasPrefix(comment.Text, "//go:") || strings.HasPrefix(comment.Text, "//line ") ||
				strings.HasPrefix(comment.Text, "/*line ") {
				return false
			}
		}
	}
	return true
}

// The original Go compiler has already built and typechecked all test files.
// For selected stdout examples or explicitly narrowed named units, omit
// unreachable private test-only functions. Only an explicit --example-root
// can also omit unreachable documented examples without runnable output.
// Use objects, not text names or only direct calls: references through a
// value, closure, or initializer retain the function. Every retained
// noncandidate declaration is a root. Imports, initializers, methods,
// ordinary .go files and other exported functions stay intact. The caller
// rechecks linker directives and retained references before AST pruning.
func (c *Compiler) omitUnreachableExampleHelpers(packages []*Package, omittedDecls map[*ast.FuncDecl]bool,
	omittedFuncs map[*types.Func]bool, linkTargets map[string]*types.Func, explicitExampleRoot bool) []testRootSelection {
	// Native object files can refer to a Go symbol without a types.Info
	// use. They are normally outside this compiler's package surface;
	// conservatively skip this pruning if any such input is present.
	for _, k := range c.keys() {
		p := c.pkgs[k]
		if len(p.CgoFiles)+len(p.SFiles)+len(p.SysoFiles)+len(p.CFiles)+len(p.CXXFiles)+
			len(p.MFiles)+len(p.FFiles)+len(p.SwigFiles)+len(p.SwigCXXFiles) != 0 {
			return nil
		}
	}
	candidates := map[*types.Func]*privateExampleHelper{}
	candidateDecls := map[*ast.FuncDecl]bool{}
	for _, p := range packages {
		if p == nil {
			continue
		}
		for _, file := range p.Files {
			path := c.fs.File(file.Pos()).Name()
			if !strings.HasSuffix(path, "_test.go") {
				continue
			}
			rel, err := filepath.Rel(c.root, path)
			if err != nil || !in(c.root, path) {
				continue
			}
			var docOnly map[string]bool
			if explicitExampleRoot {
				docOnly = map[string]bool{}
				for _, ex := range doc.Examples(file) {
					if ex.Output == "" && !ex.EmptyOutput {
						docOnly["Example"+ex.Name] = true
					}
				}
			}
			for _, d := range file.Decls {
				n, ok := d.(*ast.FuncDecl)
				if !ok || omittedDecls[n] {
					continue
				}
				docExample := docOnly[n.Name.Name]
				// The opt-in materialized marker-map profile still type
				// checks this original generic helper in full. It must
				// not get a synthetic specialization when only omitted
				// test roots refer to it under either explicit stdout
				// selection or the narrowed marker unit-examples mode. Test files remain in the graph.
				generic := c.markerSource != nil && (explicitExampleRoot || c.unitExamplesSelection && len(omittedFuncs)!=0) && p.externalOwner != nil &&
					n.Type.TypeParams != nil && !docExample && exampleHelperShape(n, false)
				if !plainExampleHelper(n, docExample) && !generic {
					continue
				}
				fn, ok := p.Info.Defs[n.Name].(*types.Func)
				if !ok || fn.Pkg() != p.Type || fn.Parent() != p.Type.Scope() {
					continue
				}
				if docExample {
					sig := fn.Type().(*types.Signature)
					if sig.Params().Len() != 0 || sig.Results().Len() != 0 || sig.Variadic() {
						continue
					}
				}
				candidates[fn] = &privateExampleHelper{p: p, decl: n, file: filepath.ToSlash(rel), docOnly: docExample, generic: generic}
				candidateDecls[n] = true
			}
		}
	}
	if len(candidates) == 0 {
		return nil
	}
	live := map[*types.Func]bool{}
	var queue []*privateExampleHelper
	visit := func(p *Package, d ast.Decl) {
		ast.Inspect(d, func(node ast.Node) bool {
			id, ok := node.(*ast.Ident)
			if !ok {
				return true
			}
			fn, ok := p.Info.Uses[id].(*types.Func)
			if ok && c.markerSource != nil {
				fn = fn.Origin()
			}
			if ok && candidates[fn] != nil && !live[fn] {
				live[fn] = true
				queue = append(queue, candidates[fn])
			}
			return true
		})
	}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		for _, f := range p.Files {
			for _, d := range f.Decls {
				if n, ok := d.(*ast.FuncDecl); ok && (omittedDecls[n] || candidateDecls[n]) {
					continue
				}
				visit(p, d)
			}
		}
	}
	for i := 0; i < len(queue); i++ {
		visit(queue[i].p, queue[i].decl)
	}

	var receipts []testRootSelection
	for fn, x := range candidates {
		if live[fn] {
			continue
		}
		omittedDecls[x.decl], omittedFuncs[fn] = true, true
		linkTargets[testLinknameSymbol(fn.Pkg().Path(), fn.Name())] = fn
		kind, why := "example-helper", "unreachable from retained declarations after stdout example selection"
		if x.docOnly {
			kind, why = "example-doc-only", "no runnable output and unreachable from retained declarations after explicit example-root selection"
		} else if x.generic {
			kind, why = "example-generic-helper", "fully Go-type-checked private generic helper has no reachable specialization in this explicit source profile"
		}
		receipts = append(receipts, testRootSelection{
			testFileRoot: testFileRoot{Kind: kind, Name: fn.Name(), Line: c.fs.PositionFor(x.decl.Pos(), false).Line, decl: x.decl},
			Go:           x.file, Package: x.p.ImportPath, Reason: why,
		})
	}
	sort.Slice(receipts, func(i, j int) bool {
		if receipts[i].Go != receipts[j].Go {
			return receipts[i].Go < receipts[j].Go
		}
		return receipts[i].decl.Pos() < receipts[j].decl.Pos()
	})
	return receipts
}
