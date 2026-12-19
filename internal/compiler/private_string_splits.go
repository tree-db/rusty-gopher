package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

type privateSplitSeed struct {
	owner *types.Var
	call  *ast.CallExpr
}

type privateStringSplits struct {
	seeds   map[*ast.AssignStmt]privateSplitSeed
	lengths map[*ast.CallExpr]*types.Var
	reads   map[*ast.IndexExpr]*types.Var
}

// Replace storage, not source admission. One fresh split at a top-level
// short declaration dominates the header uses. No use may expose its
// backing identity or capacity: only typed len and scalar indexed reads
// are valid. A string read can escape: its view owns the source backing.
// Keep the actual split, index evaluation and checked bounds unchanged.
func (e Emitter) planPrivateStringSplits(f *ast.FuncDecl) *privateStringSplits {
	if !e.production() || f.Body == nil || f.Type.TypeParams != nil || e.genericName != "" {
		return nil
	}
	info := e.p.Info
	plan := &privateStringSplits{
		seeds:   map[*ast.AssignStmt]privateSplitSeed{},
		lengths: map[*ast.CallExpr]*types.Var{},
		reads:   map[*ast.IndexExpr]*types.Var{},
	}
	owners := map[*types.Var]*ast.AssignStmt{}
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
		if !ok || v.Pkg() != e.p.Type || e.slots[v] || !types.Identical(v.Type(), types.NewSlice(types.Typ[types.String])) {
			continue
		}
		call, ok := ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
		if !ok || len(call.Args) != 2 || call.Ellipsis.IsValid() ||
			stringPartitionFor(e.c.standardImportedFunc(e.p, call)) != stringSplit {
			continue
		}
		sep := info.Types[call.Args[1]].Value
		if sep == nil || sep.Kind() != constant.String || constant.StringVal(sep) == "" {
			continue
		}
		owners[v] = a
		plan.seeds[a] = privateSplitSeed{v, call}
	}
	if len(owners) == 0 {
		return nil
	}

	parents := parentNodes(f.Body)
	banned, observed := map[*types.Var]bool{}, map[*types.Var]bool{}
	structured := true
	ast.Inspect(f.Body, func(node ast.Node) bool {
		if !structured {
			return false
		}
		switch n := node.(type) {
		case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
			structured = false
		case *ast.BranchStmt:
			if n.Tok == token.GOTO {
				structured = false
			}
		case *ast.Ident:
			v, _ := info.Uses[n].(*types.Var)
			if owners[v] == nil {
				return true
			}
			operand := fixtureOuter(n, parents)
			switch use := parents[operand].(type) {
			case *ast.CallExpr:
				b, _ := use.Fun.(*ast.Ident)
				if info.Uses[b] == types.Universe.Lookup("len") && len(use.Args) == 1 &&
					use.Args[0] == operand && !use.Ellipsis.IsValid() {
					plan.lengths[use] = v
				} else {
					banned[v] = true
				}
			case *ast.IndexExpr:
				if use.X == operand && privateRowScalarUse(parents, use) {
					plan.reads[use] = v
					observed[v] = true
				} else {
					banned[v] = true
				}
			default:
				banned[v] = true
			}
		}
		return structured
	})
	if !structured {
		return nil
	}

	active := func(v *types.Var) bool { return observed[v] && !banned[v] }
	for stmt, seed := range plan.seeds {
		if !active(seed.owner) {
			delete(plan.seeds, stmt)
		}
	}
	if len(plan.seeds) == 0 {
		return nil
	}
	for site, v := range plan.lengths {
		if !active(v) {
			delete(plan.lengths, site)
		}
	}
	for site, v := range plan.reads {
		if !active(v) {
			delete(plan.reads, site)
		}
	}
	return plan
}

func (e Emitter) emitPrivateStringSplit(a *ast.AssignStmt) string {
	if e.localStringSplits == nil {
		return ""
	}
	seed, ok := e.localStringSplits.seeds[a]
	if !ok {
		return ""
	}
	e.checkStringPartitionArgs(seed.call)
	e.c.usesPrivateStringSplit = true
	e.c.searchPrimitives |= stringSplit
	e.c.usesStd, e.c.usesSlice = true, true
	host := e.eval(seed.call.Args[0], types.Typ[types.String])
	literal, _ := e.constantStringBytes(seed.call.Args[1])
	return "let " + e.object(seed.owner, seed.owner.Name()) + ": Vec<crate::go_string::Str> = " +
		"crate::go_std::strings_split_owned(" + host + ", " + literal + ");\n"
}
