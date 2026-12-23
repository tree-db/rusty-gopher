package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

// One private fixed Any array can back an ordinary data slice window.
// Its elements are not a packet schema and the window is not a copy.
// Callback admission and the bounds origin are independent obligations.
type ordinaryAnyScratchPlan struct {
	pkg    *Package
	field  *types.Var
	owner  *types.Named
	window *ast.SliceExpr
	size   int64
}

func (c *Compiler) prepareOrdinaryAnyScratch(p *Package, owner *types.Named, field *types.Var, window *ast.SliceExpr) *ordinaryAnyScratchPlan {
	if !c.eligibleOrdinaryAnyDataPackage(p) || p.Info == nil || owner == nil ||
		owner.Obj().Exported() || owner.Obj().Pkg() != p.Type || owner.TypeArgs().Len() != 0 ||
		types.Comparable(owner) || field == nil || field.Exported() ||
		window == nil || window.Low != nil || window.High == nil || window.Max != nil || window.Slice3 {
		return nil
	}
	st, _ := owner.Underlying().(*types.Struct)
	a, _ := types.Unalias(field.Type()).(*types.Array)
	if st == nil || a == nil || a.Len() <= 0 || a.Len() > 64 || !exactRecursiveEmptyInterface(a.Elem()) ||
		!types.Identical(p.Info.TypeOf(window.High), types.Typ[types.Int]) {
		return nil
	}
	owned := false
	for i := 0; i < st.NumFields(); i++ {
		owned = owned || st.Field(i) == field
	}
	if !owned || ordinaryAnyCollectionTag(types.Unalias(p.Info.TypeOf(window))) != "Array" {
		return nil
	}
	slot, _ := ast.Unparen(window.X).(*ast.SelectorExpr)
	if slot == nil {
		return nil
	}
	ms := p.Info.Selections[slot]
	recv := ordinaryBinaryAnyLocal(p.Info, slot.X)
	if ms == nil || ms.Obj() != field || ms.Kind() != types.FieldVal || len(ms.Index()) != 1 ||
		recv == nil || !types.Identical(recv.Type(), types.NewPointer(owner)) ||
		ordinaryBinaryAnyLocal(p.Info, window.High) == nil {
		return nil
	}

	// No literal supplies custom backing and no other source selector may
	// address, copy, store, or take a second independently aliased window
	// of this field. The admitted slice itself is a real shared Go view and
	// keeps alias semantics when forwarded to an independently admitted
	// caller (the record/callback proof may forbid other forms of escape).
	count, good := 0, true
	for _, file := range p.Files {
		parents := closedCallableParents(file)
		ast.Inspect(file, func(n ast.Node) bool {
			if !good {
				return false
			}
			switch x := n.(type) {
			case *ast.Ident:
				if p.Info.Uses[x] == field {
					if parent, _ := parents[x].(*ast.SelectorExpr); parent != slot {
						good = false
					}
				}
			case *ast.SelectorExpr:
				if s := p.Info.Selections[x]; s != nil && s.Obj() == field {
					if x != slot || closedCallableParent(parents, x) != window {
						good = false
					} else {
						for at := ast.Node(window); at != nil; at = parents[at] {
							if _, nested := at.(*ast.FuncLit); nested {
								good = false
								break
							}
							if decl, ok := at.(*ast.FuncDecl); ok {
								fn, _ := p.Info.Defs[decl.Name].(*types.Func)
								if fn != nil && fn.Type().(*types.Signature).Recv() == recv {
									count++
								} else {
									good = false
								}
								break
							}
						}
					}
				}
			case *ast.CompositeLit:
				if types.Identical(p.Info.TypeOf(x), owner) {
					for _, item := range x.Elts {
						row, _ := item.(*ast.KeyValueExpr)
						if row == nil {
							good = false // no positional initialization can supply backing
							break
						}
					}
				}
			case *ast.UnaryExpr:
				if x.Op == token.AND && ordinaryBinaryAnyLocal(p.Info, x.X) == recv {
					good = false
				}
			}
			return good
		})
	}
	if !good || count != 1 {
		return nil
	}
	return &ordinaryAnyScratchPlan{pkg: p, field: field, owner: owner, window: window, size: a.Len()}
}

func (c *Compiler) commitOrdinaryAnyScratch(plan *ordinaryAnyScratchPlan) {
	if c.ordinaryAnyScratch == nil {
		c.ordinaryAnyScratch = make(map[*types.Package]*ordinaryAnyScratchPlan)
	}
	c.ordinaryAnyScratch[plan.pkg.Type] = plan
}

func (e Emitter) ordinaryAnyScratchField(f *ast.Field) string {
	p := e.c.ordinaryAnyScratch[e.p.Type]
	if p == nil || f == nil || len(f.Names) != 1 || !e.ordinaryAnyCollections() || !e.production() ||
		e.p.Info.Defs[f.Names[0]] != p.field {
		return ""
	}
	e.c.usesSlice, e.c.usesArrayFields = true, true
	return fmt.Sprintf("crate::go_slice::ArrayField<%s, %d>", ordinaryAnyRustType, p.size)
}
