package compiler

import (
	"go/ast"
	"go/constant"
	"go/types"
)

// In a proved local row literal, a nil-started append never writes any
// previously reachable backing. The ordinary runtime still does the append
// at its source position. Count allocation/length failure as a potential trap,
// and visit its operands normally: in particular this is not a bound proof for
// a neighboring dynamic subslice.
func (e Emitter) mixedTestFreshByteAppend(x ast.Expr, pending map[*ast.CallExpr]bool, depth int) bool {
	call, ok := ast.Unparen(x).(*ast.CallExpr)
	if !ok || depth > 4 || len(call.Args) < 2 || len(call.Args) > 17 || !fixtureBuiltin(e.p, call, "append") ||
		!exactFixtureBytes(e.p.Info.TypeOf(call)) {
		return false
	}
	if call.Ellipsis.IsValid() {
		if !typedNilByteAppend(e.p, call) || len(call.Args) != 2 {
			return false
		}
		source := ast.Unparen(call.Args[1])
		if id, ok := source.(*ast.Ident); ok {
			v, _ := e.p.Info.Uses[id].(*types.Var)
			if v == nil || v.Pkg() != e.p.Type || v.Parent() == e.p.Type.Scope() || !exactFixtureBytes(v.Type()) {
				return false
			}
		} else if s, ok := source.(*ast.SliceExpr); !ok || !e.c.wholeStaticByteAppends[s] {
			return false
		}
	} else {
		for _, arg := range call.Args[1:] {
			v := e.p.Info.Types[arg].Value
			if v == nil || v.Kind() != constant.Int {
				return false
			}
			n, ok := constant.Uint64Val(v)
			if !ok || n > 255 {
				return false
			}
		}
		if !e.mixedTestFreshByteAppend(call.Args[0], pending, depth+1) {
			return false
		}
	}
	pending[call] = true
	return true
}

func (e Emitter) noteMixedTestFreshByteAppends(lit *ast.CompositeLit, bytesField *types.Var) {
	// Each element has been checked to be a typed keyed row above.
	for _, row := range lit.Elts {
		for _, field := range ast.Unparen(row).(*ast.CompositeLit).Elts {
			pair := field.(*ast.KeyValueExpr)
			if e.p.Info.Uses[pair.Key.(*ast.Ident)] != bytesField {
				continue
			}
			pending := map[*ast.CallExpr]bool{}
			if !e.mixedTestFreshByteAppend(pair.Value, pending, 0) {
				continue
			}
			if e.c.mixedTestByteAppends == nil {
				e.c.mixedTestByteAppends = map[*ast.CallExpr]bool{}
			}
			for append := range pending {
				e.c.mixedTestByteAppends[append] = true
			}
		}
	}
}
