package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// A Rust file module contains just one Go file. Its package constants may
// conflict with Rust pattern bindings, even though the Go objects are distinct.
// Move only the colliding leaf symbols; their package re-exports and the
// type-checked values of Go constant expressions stay unchanged.
func leafShadowedConstants(p *Package, f *ast.File) map[*types.Const]bool {
	constants := map[string]*types.Const{}
	for _, decl := range f.Decls {
		if g, ok := decl.(*ast.GenDecl); ok && g.Tok == token.CONST {
			for _, spec := range g.Specs {
				for _, id := range spec.(*ast.ValueSpec).Names {
					if c, ok := p.Info.Defs[id].(*types.Const); ok && c.Parent() == p.Type.Scope() {
						constants[c.Name()] = c
					}
				}
			}
		}
	}
	if len(constants) == 0 {
		return nil
	}

	shadowed := map[*types.Const]bool{}
	walkLeafLocalBindings(p, f, func(v *types.Var) {
		if c := constants[v.Name()]; c != nil {
			shadowed[c] = true
		}
	})
	return shadowed
}

func walkLeafLocalBindings(p *Package, f *ast.File, visit func(*types.Var)) {
	bind := func(obj types.Object) {
		v, ok := obj.(*types.Var)
		if ok && v.Pkg() == p.Type && !v.IsField() && v.Parent() != p.Type.Scope() && v.Name() != "_" {
			visit(v)
		}
	}
	ast.Inspect(f, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.Ident:
			bind(p.Info.Defs[n])
		case *ast.CaseClause:
			// Go's type-switch binding is distinct in each case. It is
			// recorded under Implicits, not at the assignment identifier.
			bind(p.Info.Implicits[n])
		}
		return true
	})
}
