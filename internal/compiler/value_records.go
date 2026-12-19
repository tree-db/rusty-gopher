package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// A selected named record whose value recursively copies plain fields, not
// external layout or reference-bearing storage. Go cannot recursively nest
// value-only structs without a reference at some edge.
func (e Emitter) plainNamedValueRecord(t types.Type) bool {
	if t == nil {
		return false
	}
	v, ok := types.Unalias(t).(*types.Named)
	if !ok || v.TypeParams().Len() != 0 || v.Obj().Pkg() == nil ||
		v.Obj().Parent() != v.Obj().Pkg().Scope() || e.c.pkgs[v.Obj().Pkg().Path()] == nil {
		return false
	}
	if result, seen := e.c.plainValueRecords[v]; seen {
		return result
	}
	if e.c.plainValueRecords == nil {
		e.c.plainValueRecords = make(map[*types.Named]bool)
	}
	// Membership depends only on the typed value graph and the already
	// selected packages. Walk each named node once, not each embedding
	// path. Mark it unproved before descending (direct value cycles are
	// invalid Go, but are never treated as valid by a partial visit).
	e.c.plainValueRecords[v] = false
	r, ok := v.Underlying().(*types.Struct)
	if !ok {
		return false
	}
	for i := 0; i < r.NumFields(); i++ {
		f := r.Field(i)
		if f.Embedded() || f.Name() == "_" || r.Tag(i) != "" ||
			(!genericScalar(types.Unalias(f.Type())) && !e.plainNamedValueRecord(f.Type())) {
			return false
		}
	}
	e.c.plainValueRecords[v] = true
	return true
}

// Find ordinary local/parameter array reads whose names cannot be changed
// through an index call. Do not change how globals, indirect places, captured
// bindings, or array-backed views are loaded. Key by the typed object, since a
// nested lexical binding can shadow an array with the same spelling.
func (e Emitter) planDirectRecordArrayReads(body *ast.BlockStmt, sig *types.Signature) map[*ast.IndexExpr]*types.Var {
	var reads map[*ast.IndexExpr]*types.Var
	if e.typedRecover != nil {
		return nil // Typed recovery substitutes its own storage for locals.
	}
	blocked := make(map[*types.Var]bool)
	for i := 0; i < sig.Results().Len(); i++ {
		blocked[sig.Results().At(i)] = true
	}
	localArray := func(x ast.Expr) *types.Var {
		id, ok := ast.Unparen(x).(*ast.Ident)
		if !ok {
			return nil
		}
		v, ok := e.p.Info.Uses[id].(*types.Var)
		if !ok || v.Pkg() != e.p.Type || v.Parent() == nil || v.Parent() == e.p.Type.Scope() {
			return nil
		}
		if _, ok := v.Type().(*types.Array); !ok {
			return nil
		}
		return v
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			// Keep all array accesses in inline closures on their existing
			// route, as well as any outer references to captured arrays.
			ast.Inspect(n.Body, func(inside ast.Node) bool {
				if id, ok := inside.(*ast.Ident); ok {
					if v := localArray(id); v != nil {
						blocked[v] = true
					}
				}
				return true
			})
			return false
		case *ast.UnaryExpr:
			if n.Op == token.AND {
				if v := localArray(n.X); v != nil {
					blocked[v] = true
				}
			}
		case *ast.IndexExpr:
			v := localArray(n.X)
			if v != nil && !e.arraySlots[v] && !e.slots[v] && e.plainNamedValueRecord(v.Type().(*types.Array).Elem()) {
				if reads == nil {
					reads = make(map[*ast.IndexExpr]*types.Var)
				}
				reads[n] = v
			}
		}
		return true
	})
	for n, v := range reads {
		if blocked[v] {
			delete(reads, n)
		}
	}
	return reads
}
