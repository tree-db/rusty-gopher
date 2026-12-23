package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// A shape proposal is not the operations actually emitted for a package.
// Reachability, definite ownership and the original sibling/closed-init
// guards still have to accept each proposal before the startup ledger can
// use it as a native call proof.
type nativeBigIntShapes struct {
	calls       map[*ast.CallExpr]nativeBigIntCallProof
	scratch     map[*ast.CallExpr]*nativeBigIntSite
	consumers   map[*ast.CallExpr]*nativeBigIntScratchConsumer
	division    map[*ast.CallExpr]*nativeBigIntSite
	signedRange map[*ast.CallExpr]*types.Var
}

func proposeNativeBigIntShapes(order []*Package) *nativeBigIntShapes {
	q := &nativeBigIntShapes{
		calls: map[*ast.CallExpr]nativeBigIntCallProof{}, scratch: map[*ast.CallExpr]*nativeBigIntSite{},
		consumers: map[*ast.CallExpr]*nativeBigIntScratchConsumer{},
		division: map[*ast.CallExpr]*nativeBigIntSite{}, signedRange: map[*ast.CallExpr]*types.Var{},
	}
	for _, p := range order {
		if p == nil || p.Type == nil || p.Info == nil {
			continue
		}
		var big *types.Package
		for _, provider := range p.Type.Imports() {
			if stockBigIntPointer(provider) != nil {
				if big != nil {
					big = nil
					break
				}
				big = provider
			}
		}
		if big == nil {
			continue
		}
		ptr := stockBigIntPointer(big)
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.BlockStmt:
					for i := 1; i < len(x.List); i++ {
						if site := planNativeBigIntFreshDivision(p, big, x, i); site != nil {
							q.division[site.call] = site
						}
					}
				case *ast.IfStmt:
					if owner, call := stockBigIntInt64Guard(p, big, x); owner != nil && call != nil {
						q.signedRange[call] = owner
					}
				}
				return true
			})
			parents := parentNodes(f)
			ast.Inspect(f, func(n ast.Node) bool {
				call, _ := n.(*ast.CallExpr)
				if call == nil || call.Ellipsis.IsValid() {
					return true
				}
				if stockBigIntNewExpr(p, call, big) {
					q.calls[call] = nativeBigIntCallProof{p, big, nil}
					return true
				}
				sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
				if sel == nil {
					return true
				}
				fn, _ := p.Info.Uses[sel.Sel].(*types.Func)
				if fn == nil || fn.Pkg() != big || fn.Origin() != fn {
					return true
				}
				if p.Info.Selections[sel] == nil {
					id, _ := ast.Unparen(sel.X).(*ast.Ident)
					var binding *types.PkgName
					if id != nil {
						binding, _ = p.Info.Uses[id].(*types.PkgName)
					}
					if binding != nil && binding.Imported() == big && fn == big.Scope().Lookup("NewInt") &&
						len(call.Args) == 1 && exactCallSignatureTypes(fn.Type().(*types.Signature),
						[]types.Type{types.Typ[types.Int64]}, []types.Type{ptr}) {
						q.calls[call] = nativeBigIntCallProof{p, big, fn}
					}
					return true
				}
				sig := stockBigIntSelected(p, call, big, fn.Name())
				if sig == nil {
					return true
				}
				var ok bool
				fresh, _ := ast.Unparen(sel.X).(*ast.CallExpr)
				local := nativeBigIntLocal(p, sel.X, ptr)
				switch fn.Name() {
				case "Abs", "Neg", "Add", "Sub", "Mul":
					n := 2
					if fn.Name() == "Abs" || fn.Name() == "Neg" {
						n = 1
					}
					params := []types.Type{ptr, ptr}[:n]
					ok = exactCallSignatureTypes(sig, params, []types.Type{ptr}) &&
						(local != nil || stockBigIntNewExpr(p, fresh, big))
					for _, arg := range call.Args {
						ok = ok && nativeBigIntLocal(p, arg, ptr) != nil
					}
				case "Append":
					if site := planNativeBigIntDecimalAppend(p, big, call); site != nil {
						q.scratch[call], ok = site, true
						if consumer := planNativeBigIntScratchConsumer(p, site, parents); consumer != nil {
							q.consumers[call] = consumer
						}
					}
				case "Cmp":
					ok = exactCallSignatureTypes(sig, []types.Type{ptr}, []types.Type{types.Typ[types.Int]}) &&
						local != nil && nativeBigIntLocal(p, call.Args[0], ptr) != nil
				case "DivMod", "Rem":
					ok = q.division[call] != nil
				case "Int64":
					ok = local != nil && q.signedRange[call] == local &&
						stockBigIntWordMethod(p, call, big) == stockBigIntReadSignedWord
				case "IsInt64", "Sign", "String":
					ok = local != nil && stockBigIntWordMethod(p, call, big) != 0
				case "SetUint64":
					ok = stockBigIntNewExpr(p, fresh, big) && stockBigIntWordMethod(p, call, big) == stockBigIntSetUnsignedWord
				case "SetString":
					outer := fixtureOuter(call, parents)
					bind, _ := parents[outer].(*ast.AssignStmt)
					ok = bind != nil && bind.Tok == token.DEFINE && len(bind.Lhs) == 2 &&
						len(bind.Rhs) == 1 && bind.Rhs[0] == outer && stockBigIntFreshDecimalInput(p, big, call) != nil
				}
				if ok {
					q.calls[call] = nativeBigIntCallProof{p, big, fn}
				}
				return true
			})
		}
	}
	return q
}
