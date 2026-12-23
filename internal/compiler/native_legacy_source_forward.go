package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

const legacyRandOwnedSourceFeature = "direct forwarding of a fresh stock rand.Source"

type legacyRandSourceFormal struct {
	formal *types.Var
	decl   *ast.AssignStmt
	local  *types.Var
	index  int
}

type legacyRandSourceCall struct {
	index int
	seed  ast.Expr
}

func legacyRandSourceType(t types.Type) bool {
	n, _ := types.Unalias(t).(*types.Named)
	if n == nil {
		return false
	}
	o := n.Obj()
	p := o.Pkg()
	if p == nil || p.Path() != goLegacyRandPath || o.Name() != "Source" || p.Scope().Lookup("Source") != o {
		return false
	}
	it, _ := n.Underlying().(*types.Interface)
	if it == nil || it.NumEmbeddeds() != 0 || it.NumMethods() != 2 {
		return false
	}
	for i := 0; i < it.NumMethods(); i++ {
		m := it.Method(i)
		s := m.Type().(*types.Signature)
		if m.Pkg() != p || s.Variadic() {
			return false
		}
		switch m.Name() {
		case "Int63":
			if s.Params().Len() != 0 || s.Results().Len() != 1 ||
				!types.Identical(s.Results().At(0).Type(), types.Typ[types.Int64]) {
				return false
			}
		case "Seed":
			if s.Params().Len() != 1 || !types.Identical(s.Params().At(0).Type(), types.Typ[types.Int64]) ||
				s.Results().Len() != 0 {
				return false
			}
		default:
			return false
		}
	}
	return true
}

// A single ordinary straight-line rand.New(formal), with no other use of
// that Source binding, may own a fresh canonical source. Keep other Source
// implementations, interface escapes, aliases and repeated constructions out.
func (e Emitter) inspectLegacyRandSourceFormal(d *ast.FuncDecl, sig *types.Signature) *legacyRandSourceFormal {
	if d.Body == nil || sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 0 {
		return nil
	}
	var result legacyRandSourceFormal
	for i := 0; i < sig.Params().Len(); i++ {
		v := sig.Params().At(i)
		if legacyRandSourceType(v.Type()) {
			if result.formal != nil || v.Name() == "" || v.Name() == "_" {
				return nil
			}
			result.formal, result.index = v, i
		}
	}
	if result.formal == nil {
		return nil
	}

	var use *ast.Ident
	for _, s := range d.Body.List {
		a, _ := s.(*ast.AssignStmt)
		if a == nil || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
			continue
		}
		dest, _ := a.Lhs[0].(*ast.Ident)
		call, _ := ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
		if dest == nil || dest.Name == "_" || call == nil || len(call.Args) != 1 ||
			!e.nativeLegacyRandFunction(call, "New") {
			continue
		}
		id, _ := ast.Unparen(call.Args[0]).(*ast.Ident)
		if id == nil || e.p.Info.Uses[id] != result.formal {
			continue
		}
		v, _ := e.p.Info.Defs[dest].(*types.Var)
		if v == nil || use != nil {
			return nil
		}
		result.decl, result.local, use = a, v, id
	}
	if use == nil {
		return nil
	}

	stable := true
	for node := range ast.Preorder(d.Body) {
		switch n := node.(type) {
		case *ast.BranchStmt:
			// A function-level jump may run the top-level move twice.
			stable = stable && n.Tok != token.GOTO
		case *ast.Ident:
			stable = stable && (e.p.Info.Uses[n] != result.formal || n == use)
		case *ast.FuncLit:
			for child := range ast.Preorder(n.Body) {
				if id, ok := child.(*ast.Ident); ok && e.p.Info.Uses[id] == result.local {
					stable = false
				}
			}
		}
	}
	if !stable {
		return nil
	}
	return &result
}

func directTypedOwnedFunction(p *Package, x ast.Expr) (*types.Func, *ast.Ident) {
	var id *ast.Ident
	switch x := ast.Unparen(x).(type) {
	case *ast.Ident:
		id = x
	case *ast.SelectorExpr:
		if p.Info.Selections[x] != nil {
			return nil, nil
		}
		id = x.Sel
	}
	f, _ := p.Info.Uses[id].(*types.Func)
	return f, id
}

// Bind the ABI to complete loaded typed call sites, never a package or
// function spelling. The restricted Rust function is crate-private, so a
// natural external caller cannot mistake it for general Go rand.Source.
func (c *Compiler) collectLegacyRandSourceForwarding() {
	possible := map[*types.Func]*legacyRandSourceFormal{}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			for _, raw := range file.Decls {
				d, _ := raw.(*ast.FuncDecl)
				if d == nil {
					continue
				}
				f, _ := p.Info.Defs[d.Name].(*types.Func)
				if f != nil {
					if q := e.inspectLegacyRandSourceFormal(d, f.Type().(*types.Signature)); q != nil {
						possible[f] = q
					}
				}
			}
		}
	}
	if len(possible) == 0 {
		return
	}

	type callSite struct {
		target *types.Func
		proof  legacyRandSourceCall
	}
	calls := map[*ast.CallExpr]callSite{}
	ownedUses := map[*ast.Ident]bool{}
	hasCalls := map[*types.Func]bool{}
	denied := map[*types.Func]bool{}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			for node := range ast.Preorder(file) {
				call, ok := node.(*ast.CallExpr)
				if !ok {
					continue
				}
				f, id := directTypedOwnedFunction(p, call.Fun)
				q := possible[f]
				if q == nil || call.Ellipsis.IsValid() || len(call.Args) != f.Type().(*types.Signature).Params().Len() {
					continue
				}
				src, _ := ast.Unparen(call.Args[q.index]).(*ast.CallExpr)
				if src == nil || len(src.Args) != 1 || !e.nativeLegacyRandFunction(src, "NewSource") ||
					!types.Identical(p.Info.TypeOf(src), q.formal.Type()) {
					continue
				}
				calls[call] = callSite{f, legacyRandSourceCall{q.index, src.Args[0]}}
				ownedUses[id], hasCalls[f] = true, true
			}
			for node := range ast.Preorder(file) {
				if id, ok := node.(*ast.Ident); ok {
					if f, ok := p.Info.Uses[id].(*types.Func); ok && possible[f] != nil && !ownedUses[id] {
						denied[f] = true
					}
				}
			}
		}
	}
	for f, q := range possible {
		if denied[f] || !hasCalls[f] {
			continue
		}
		if c.legacyRandSourceFunctions == nil {
			c.legacyRandSourceFunctions = map[*types.Func]*legacyRandSourceFormal{}
			c.legacyRandSourceDecls = map[*ast.AssignStmt]*legacyRandSourceFormal{}
		}
		c.legacyRandSourceFunctions[f], c.legacyRandSourceDecls[q.decl] = q, q
	}
	for call, site := range calls {
		if c.legacyRandSourceFunctions[site.target] != nil {
			if c.legacyRandSourceCalls == nil {
				c.legacyRandSourceCalls = map[*ast.CallExpr]legacyRandSourceCall{}
			}
			c.legacyRandSourceCalls[call] = site.proof
		}
	}
}

func (e Emitter) emitLegacyRandSourceArgument(call *ast.CallExpr, i int) string {
	site, ok := e.c.legacyRandSourceCalls[call]
	if !ok || i != site.index {
		return ""
	}
	return "crate::go_legacy_rand::Seeded::new(" + e.eval(site.seed, types.Typ[types.Int64]) + ")"
}
