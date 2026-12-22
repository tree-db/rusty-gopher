package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// Prove that this private variable is used only inside function bodies
// already omitted by ordinary benchmark selection. Signatures, initializers,
// method receivers and every non-benchmark declaration remain observations.
func dormantSamePackageBenchmarkUses(p *Package, v *types.Var, benchmark, omitted map[*ast.FuncDecl]bool) bool {
	count := 0
	for _, f := range p.Files {
		for _, d := range f.Decls {
			fn, _ := d.(*ast.FuncDecl)
			body := fn != nil && fn.Recv == nil && fn.Body != nil && benchmark[fn] && omitted[fn]
			retained := false
			ast.Inspect(d, func(n ast.Node) bool {
				id, ok := n.(*ast.Ident)
				if ok && p.Info.Uses[id] == v {
					if !body || id.Pos() < fn.Body.Pos() || id.End() > fn.Body.End() {
						retained = true
					} else {
						count++
					}
				}
				return !retained
			})
			if retained {
				return false
			}
		}
	}
	if count == 0 {
		return false
	}
	for _, use := range p.Info.Uses {
		if use == v {
			count--
		}
	}
	return count == 0
}

func (c *Compiler) planDormantSamePackageBenchmarkRepeats(p *Package, benchmark, omitted map[*ast.FuncDecl]bool) {
	if p == nil || p.Info == nil || p.externalOwner != nil || len(benchmark) == 0 ||
		c.heapProfileName != heapMode || c.pkgs["strings"] != nil {
		return
	}
	// Do not assume typed uses are exhaustive across native/linkname edges.
	for _, key := range c.keys() {
		q := c.pkgs[key]
		if exampleNativeInputs(q.GoPackage) {
			return
		}
		for _, f := range q.Files {
			if !closedExampleDirectives(f) {
				return
			}
			for _, im := range f.Imports {
				if selectedTestImport(im) == "unsafe" || (im.Name != nil && (im.Name.Name == "_" || im.Name.Name == ".")) {
					return
				}
			}
		}
	}
	remaining := externalStringInitMax
	for _, f := range p.Files {
		physical := c.fs.File(f.Pos())
		if physical == nil || !in(c.root, physical.Name()) || !strings.HasSuffix(physical.Name(), "_test.go") {
			continue
		}
		for _, d := range f.Decls {
			g, ok := d.(*ast.GenDecl)
			if !ok || g.Tok != token.VAR || len(g.Specs) != 1 {
				continue
			}
			s := g.Specs[0].(*ast.ValueSpec)
			if len(s.Names) != 1 || len(s.Values) != 1 {
				continue
			}
			v, _ := p.Info.Defs[s.Names[0]].(*types.Var)
			if v == nil || v.Name() == "_" || v.Exported() || v.Pkg() != p.Type || v.Parent() != p.Type.Scope() ||
				!types.Identical(v.Type(), types.Typ[types.String]) {
				continue
			}
			n, _ := ast.Unparen(s.Values[0]).(*ast.CallExpr)
			if n == nil || !workerStockCall(c, p, n, "strings", "Repeat") ||
				!dormantSamePackageBenchmarkUses(p, v, benchmark, omitted) {
				continue
			}
			e := Emitter{c: c, p: p, test: true}
			data, ok := e.pinnedConstantStringRepeat(s)
			if !ok || len(data) > remaining {
				continue
			}
			remaining -= len(data)
			if c.dormantSamePackageRepeats == nil {
				c.dormantSamePackageRepeats = map[*types.Var][]byte{}
			}
			c.dormantSamePackageRepeats[v] = data
		}
	}
}
