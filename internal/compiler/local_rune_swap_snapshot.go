package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// An independent admission proof for fresh rune storage whose only mutation
// is a checked indexed exchange. Leave the general local-rune proof alone
// and use the existing decoder, two-phase slice stores, and string snapshot.
func (c *Compiler) collectLocalRuneSwapSnapshots() {
	for _, key := range c.keys() {
		p := c.pkgs[key]
		for _, f := range p.Files {
			for _, raw := range f.Decls {
				d, ok := raw.(*ast.FuncDecl)
				if !ok || d.Body == nil || d.Type.TypeParams != nil {
					continue
				}
				conv, input := localRuneSwapSnapshot(p, d.Body)
				if conv != nil {
					if c.localRuneSlices == nil {
						c.localRuneSlices = map[*ast.CallExpr]ast.Expr{}
					}
					c.localRuneSlices[conv] = input
				}
			}
		}
	}
}

func localRuneSwapSnapshot(p *Package, body *ast.BlockStmt) (*ast.CallExpr, ast.Expr) {
	if len(body.List) < 3 {
		return nil, nil
	}
	info := p.Info
	varOf := func(x ast.Expr) *types.Var {
		id, ok := ast.Unparen(x).(*ast.Ident)
		if !ok || id.Name == "_" {
			return nil
		}
		v, _ := info.ObjectOf(id).(*types.Var)
		return v
	}
	local := func(v *types.Var) bool {
		return v != nil && v.Pkg() == p.Type && v.Parent() != nil && v.Parent() != p.Type.Scope()
	}

	seed, ok := body.List[0].(*ast.AssignStmt)
	if !ok || seed.Tok != token.DEFINE || len(seed.Lhs) != 1 || len(seed.Rhs) != 1 {
		return nil, nil
	}
	owner := varOf(seed.Lhs[0])
	conv, ok := ast.Unparen(seed.Rhs[0]).(*ast.CallExpr)
	if !ok || !local(owner) || !testRuneSlice(owner.Type()) {
		return nil, nil
	}
	input := localRuneSliceInput(p, conv)
	if input == nil || !local(varOf(input)) {
		return nil, nil
	}
	ret, ok := body.List[len(body.List)-1].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return nil, nil
	}
	snapshot, ok := ast.Unparen(ret.Results[0]).(*ast.CallExpr)
	if !ok || varOf(runeSnapshotInput(p, snapshot)) != owner {
		return nil, nil
	}

	index := func(x ast.Expr) *types.Var {
		ix, ok := ast.Unparen(x).(*ast.IndexExpr)
		if !ok || varOf(ix.X) != owner {
			return nil
		}
		v := varOf(ix.Index)
		if !local(v) || !types.Identical(v.Type(), types.Typ[types.Int]) {
			return nil
		}
		return v
	}
	swap := func(a *ast.AssignStmt) bool {
		if a.Tok != token.ASSIGN || len(a.Lhs) != 2 || len(a.Rhs) != 2 {
			return false
		}
		i, j := index(a.Lhs[0]), index(a.Lhs[1])
		return i != nil && j != nil && i != j && index(a.Rhs[0]) == j && index(a.Rhs[1]) == i
	}

	// The fresh header must not be copied, resized, addressed, captured,
	// returned, or supplied to another function. The real Go capacity is
	// therefore unobservable. Indexed exchanges still use ordinary checked
	// get/set and stage both right-hand values before writes.
	up := parentNodes(body)
	valid, hasSwap := true, false
	ast.Inspect(body, func(n ast.Node) bool {
		if !valid {
			return false
		}
		switch x := n.(type) {
		case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
			valid = false
		case *ast.BranchStmt:
			valid = x.Tok != token.GOTO
		case *ast.Ident:
			if info.Uses[x] != owner {
				return true
			}
			value := fixtureOuter(x, up)
			switch use := up[value].(type) {
			case *ast.CallExpr:
				b, _ := ast.Unparen(use.Fun).(*ast.Ident)
				valid = use == snapshot || (info.Uses[b] == types.Universe.Lookup("len") &&
					len(use.Args) == 1 && use.Args[0] == value && !use.Ellipsis.IsValid())
			case *ast.IndexExpr:
				a, won := up[fixtureOuter(use, up)].(*ast.AssignStmt)
				valid = use.X == value && won && swap(a)
				hasSwap = hasSwap || valid
			default:
				valid = false
			}
		}
		return valid
	})
	if !valid || !hasSwap {
		return nil, nil
	}
	return conv, input
}
