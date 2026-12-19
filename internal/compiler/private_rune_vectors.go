package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

type runeVectorSeed struct {
	owner *types.Var
	input ast.Expr
}

type privateRuneVectors struct {
	seeds   map[*ast.AssignStmt]runeVectorSeed
	lengths map[*ast.CallExpr]*types.Var
	reads   map[*ast.IndexExpr]*types.Var
	swaps   map[*ast.AssignStmt][2]*types.Var
}

// This is a representation change, not admission. The original local rune
// proof already establishes that no rounded Go backing capacity is observed.
// This stricter sub-proof admits fresh function-body owners whose headers are
// used only by len, scalar indexing, or distinct in-place ownership swaps.
// One unsuitable use vetoes all promotion here, so there is never a split
// ownership decision across a coupled swap or a header alias.
func (e Emitter) planPrivateRuneVectors(f *ast.FuncDecl) *privateRuneVectors {
	if f.Body == nil || f.Type.TypeParams != nil || e.genericName != "" || e.test || len(e.c.localRuneSlices) == 0 {
		return nil
	}
	info := e.p.Info
	// Top-level short declarations dominate every subsequent use by Go
	// lexical scope. Nested or repeated initialization stays on the old path.
	proof := &privateRuneVectors{
		seeds:   map[*ast.AssignStmt]runeVectorSeed{},
		lengths: map[*ast.CallExpr]*types.Var{},
		reads:   map[*ast.IndexExpr]*types.Var{},
		swaps:   map[*ast.AssignStmt][2]*types.Var{},
	}
	owners := map[*types.Var]bool{}
	for _, stmt := range f.Body.List {
		a, ok := stmt.(*ast.AssignStmt)
		if !ok || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
			continue
		}
		id, ok := a.Lhs[0].(*ast.Ident)
		if !ok || id.Name == "_" {
			continue
		}
		v, ok := info.Defs[id].(*types.Var)
		if !ok || v.Pkg() != e.p.Type || e.slots[v] || !types.Identical(v.Type(), types.NewSlice(types.Typ[types.Rune])) {
			continue
		}
		conv, ok := ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
		if !ok {
			continue
		}
		if input := e.c.localRuneSlices[conv]; input != nil {
			owners[v] = true
			proof.seeds[a] = runeVectorSeed{v, input}
		}
	}
	if len(owners) == 0 {
		return nil
	}

	parents := parentNodes(f.Body)
	local := func(x ast.Expr) *types.Var {
		id, _ := x.(*ast.Ident)
		v, _ := info.Uses[id].(*types.Var)
		if !owners[v] {
			return nil
		}
		return v
	}
	ok := true
	ast.Inspect(f.Body, func(node ast.Node) bool {
		if !ok {
			return false
		}
		switch n := node.(type) {
		case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
			ok = false
		case *ast.BranchStmt:
			ok = n.Tok != token.GOTO
		case *ast.Ident:
			v := local(n)
			if v == nil {
				return true
			}
			operand := fixtureOuter(n, parents)
			switch use := parents[operand].(type) {
			case *ast.CallExpr:
				b, _ := ast.Unparen(use.Fun).(*ast.Ident)
				ok = info.Uses[b] == types.Universe.Lookup("len") &&
					len(use.Args) == 1 && use.Args[0] == operand && !use.Ellipsis.IsValid()
				if ok {
					proof.lengths[use] = v
				}
			case *ast.IndexExpr:
				ok = use.X == operand && e.c.localRuneIndexReads[use] && privateRowScalarUse(parents, use)
				if ok {
					proof.reads[use] = v
				}
			case *ast.AssignStmt:
				if use.Tok != token.ASSIGN || len(use.Lhs) != 2 || len(use.Rhs) != 2 {
					ok = false
					break
				}
				a, b := local(use.Lhs[0]), local(use.Lhs[1])
				// Exact full permutation, no aliasing RHS, evaluation effects
				// or addressable LHS locations other than these distinct locals.
				ok = a != nil && b != nil && a != b && local(use.Rhs[0]) == b && local(use.Rhs[1]) == a
				if ok {
					proof.swaps[use] = [2]*types.Var{a, b}
				}
			default:
				ok = false
			}
		}
		return ok
	})
	if !ok || len(proof.reads) == 0 {
		return nil
	}
	return proof
}

func (e Emitter) privateRuneVectorAssignment(a *ast.AssignStmt) string {
	if e.localRuneVectors == nil {
		return ""
	}
	if seed, ok := e.localRuneVectors.seeds[a]; ok {
		e.c.usesOwnedRuneVectors = true
		e.c.usesSlice = true
		return "let mut " + e.object(seed.owner, seed.owner.Name()) +
			": Vec<i32> = crate::go_string::owned_local_runes(" +
			e.eval(seed.input, types.Typ[types.String]) + ");\n"
	}
	if pair, ok := e.localRuneVectors.swaps[a]; ok {
		return "std::mem::swap(&mut " + e.object(pair[0], pair[0].Name()) +
			", &mut " + e.object(pair[1], pair[1].Name()) + ");\n"
	}
	return ""
}

// Keep the decoding algorithm single-sourced; only the result header differs.
// Strip the three wrappers rather than changing the legacy emitted runtime.
func ownedLocalRuneRuntime() string {
	return strings.NewReplacer(
		"local_runes_from_string(input: Str) -> crate::go_slice::Slice<i32>", "owned_local_runes(input: Str) -> Vec<i32>",
		"crate::go_slice::Slice::literal(bytes.iter().map(|&b| i32::from(b)).collect())", "bytes.iter().map(|&b| i32::from(b)).collect()",
		"crate::go_slice::Slice::literal(input.char_indices().map(|(_,r)| r).collect())", "input.char_indices().map(|(_,r)| r).collect()",
		"crate::go_slice::Slice::literal(out)", "out",
	).Replace(localRuneSliceRuntime)
}
