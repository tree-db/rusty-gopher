package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// planLocalRuneHeaderMoves identifies only a plain local []int32 header
// immediately overwritten by its own one-rune append. The value is an
// already evaluated, unboxed local scalar: there is no read of the old
// header, conversion, indexing, or callback while transferring ownership.
// This does not prove exclusive backing ownership and does not need it:
// other Go slice values keep their independent headers and shared storage.
func planLocalRuneHeaderMoves(p *Package, f *ast.FuncDecl, sig *types.Signature, slots map[*types.Var]bool) map[*ast.CallExpr]*types.Var {
	if f.Body == nil || sig.Recv() != nil {
		return nil
	}
	for i := 0; i < sig.Results().Len(); i++ {
		if sig.Results().At(i).Name() != "" {
			return nil
		}
	}
	local := func(x ast.Expr) *types.Var {
		id, ok := ast.Unparen(x).(*ast.Ident)
		if !ok {
			return nil
		}
		v, ok := p.Info.Uses[id].(*types.Var)
		if !ok || v.Pkg() != p.Type || v.Parent() == nil || v.Parent() == p.Type.Scope() || slots[v] {
			return nil
		}
		return v
	}
	var calls map[*ast.CallExpr]*types.Var
	supported := true
	ast.Inspect(f.Body, func(n ast.Node) bool {
		if !supported {
			return false
		}
		switch a := n.(type) {
		case *ast.FuncLit, *ast.DeferStmt, *ast.GoStmt:
			// No captured local, escaped frame, or defer/recover can
			// observe this binding during the transfer or unwind.
			supported = false
		case *ast.UnaryExpr:
			// Exclude address-taking, even of unrelated locals, rather
			// than proving separate aliases to header slots.
			supported = a.Op != token.AND
		case *ast.BranchStmt:
			supported = a.Tok != token.GOTO
		case *ast.AssignStmt:
			if a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
				break
			}
			call, ok := ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
			if !ok || call.Ellipsis.IsValid() || len(call.Args) != 2 {
				break
			}
			// Match the bare builtin lowering, not an apparent alias
			// or a shadowed local function whose name happens to match.
			builtin, ok := call.Fun.(*ast.Ident)
			if !ok || p.Info.Uses[builtin] != types.Universe.Lookup("append") {
				break
			}
			dst, value := local(a.Lhs[0]), local(call.Args[1])
			if dst == nil || dst != local(call.Args[0]) || value == nil || value == dst ||
				!types.Identical(value.Type(), types.Typ[types.Int32]) {
				break
			}
			ctype, ok := types.Unalias(dst.Type()).(*types.Slice)
			if !ok || !types.Identical(ctype.Elem(), types.Typ[types.Int32]) {
				break
			}
			if calls == nil {
				calls = make(map[*ast.CallExpr]*types.Var)
			}
			calls[call] = dst
		}
		return supported
	})
	if !supported {
		return nil
	}
	return calls
}
