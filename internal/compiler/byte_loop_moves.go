package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// A byte range copies its input header on entry. A simple assignment back to
// the same private destination can consume its Rust header instead of cloning
// it each trip. Neither the range binding nor byte constants can inspect the
// moved header, call out, or panic. Backing storage and growth are unchanged.
func (e Emitter) planByteLoopMoves(f *ast.FuncDecl, sig *types.Signature) map[*ast.CallExpr]*types.Var {
	if e.test || e.genericName != "" || sig.Recv() != nil || sig.Params().Len() != 2 || sig.Results().Len() != 1 || sig.Results().At(0).Name() != "" {
		return nil
	}
	bytes := types.NewSlice(types.Typ[types.Byte])
	dst, src := sig.Params().At(0), sig.Params().At(1)
	if !types.Identical(sig.Results().At(0).Type(), bytes) || !types.Identical(dst.Type(), bytes) || !types.Identical(src.Type(), bytes) || e.slots[dst] {
		return nil
	}
	info := e.p.Info
	var calls map[*ast.CallExpr]*types.Var
	unsafe := false
	ast.Inspect(f.Body, func(n ast.Node) bool {
		switch a := n.(type) {
		case *ast.DeferStmt, *ast.GoStmt, *ast.FuncLit:
			unsafe = true
		case *ast.UnaryExpr:
			unsafe = unsafe || a.Op == token.AND
		case *ast.RangeStmt:
			i, ok := ast.Unparen(a.X).(*ast.Ident)
			b, bok := a.Value.(*ast.Ident)
			if !ok || !bok || b.Name == "_" || a.Tok != token.DEFINE || info.ObjectOf(i) != src {
				break
			}
			// Only direct block/if arms, not nested loops or closures.
			var block func(*ast.BlockStmt)
			block = func(body *ast.BlockStmt) {
				for _, statement := range body.List {
					switch s := statement.(type) {
					case *ast.IfStmt:
						block(s.Body)
						if other, ok := s.Else.(*ast.BlockStmt); ok {
							block(other)
						}
					case *ast.AssignStmt:
						if s.Tok != token.ASSIGN || len(s.Lhs) != 1 || len(s.Rhs) != 1 {
							continue
						}
						lhs, ok := ast.Unparen(s.Lhs[0]).(*ast.Ident)
						call, cok := ast.Unparen(s.Rhs[0]).(*ast.CallExpr)
						if !ok || info.ObjectOf(lhs) != dst || !cok || call.Ellipsis.IsValid() || len(call.Args) < 2 || len(call.Args) > 3 {
							continue
						}
						fn, ok := ast.Unparen(call.Fun).(*ast.Ident)
						h, hok := ast.Unparen(call.Args[0]).(*ast.Ident)
						if !ok || info.ObjectOf(fn) != types.Universe.Lookup("append") || !hok || info.ObjectOf(h) != dst {
							continue
						}
						plain := true
						for _, x := range call.Args[1:] {
							v, ok := ast.Unparen(x).(*ast.Ident)
							if info.Types[x].Value == nil && !(ok && info.ObjectOf(v) == info.Defs[b]) {
								plain = false
							}
						}
						if plain {
							if calls == nil {
								calls = make(map[*ast.CallExpr]*types.Var)
							}
							calls[call] = dst
						}
					}
				}
			}
			block(a.Body)
		}
		return !unsafe
	})
	if unsafe {
		return nil
	}
	return calls
}
