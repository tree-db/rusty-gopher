package compiler

import (
	"go/ast"
	"go/constant"
	"go/types"
)

// Closed ordinary package arrays of builtin scalar values can use their
// existing zero-array slot and actual initializer. The complete per-slot
// use census permits only scalar reads and canonical len; no body adopts
// the array as an aliased slice, mutable address, or first-class value.
type eagerStartupArray struct {
	p       *Package
	slot    *types.Var
	source  *ast.CompositeLit
	array   *types.Array
	reads   map[*ast.IndexExpr]bool
	lengths map[*ast.CallExpr]bool
}

func planEagerStartupArray(p *Package, spec *ast.ValueSpec) *eagerStartupArray {
	if p == nil || p.Type == nil || p.Info == nil || spec == nil ||
		len(spec.Names) != 1 || len(spec.Values) != 1 {
		return nil
	}
	slot, _ := p.Info.Defs[spec.Names[0]].(*types.Var)
	if slot == nil || slot.Name() == "_" || slot.Exported() ||
		slot.Pkg() != p.Type || slot.Parent() != p.Type.Scope() {
		return nil
	}
	array, _ := slot.Type().(*types.Array)
	if array == nil || array.Len() < 0 || array.Len() > 4096 {
		return nil
	}
	elem, _ := types.Unalias(array.Elem()).(*types.Basic)
	if elem == nil || !types.Identical(array.Elem(), elem) {
		return nil
	}
	// Only the checked representation already supported by the ordinary
	// scalar emitter; do not enable an unrelated array representation.
	if elem.Kind() != types.String && elem.Kind() != types.Int8 && elem.Kind() != types.Int16 &&
		elem.Kind() != types.Int && elem.Kind() != types.Bool {
		return nil
	}
	lit, _ := ast.Unparen(spec.Values[0]).(*ast.CompositeLit)
	if lit == nil || p.Info.TypeOf(lit) == nil || !types.Identical(p.Info.TypeOf(lit), slot.Type()) ||
		int64(len(lit.Elts)) != array.Len() {
		return nil // this first declaration route has dense constant rows
	}
	for _, child := range lit.Elts {
		tv := p.Info.Types[ast.Unparen(child)]
		if tv.Value == nil || tv.Type == nil || !types.AssignableTo(tv.Type, elem) {
			return nil
		}
		switch elem.Kind() {
		case types.String:
			if tv.Value.Kind() != constant.String {
				return nil
			}
		case types.Bool:
			if tv.Value.Kind() != constant.Bool {
				return nil
			}
		default:
			if tv.Value.Kind() != constant.Int {
				return nil
			}
		}
	}
	q := &eagerStartupArray{p: p, slot: slot, source: lit, array: array,
		reads: map[*ast.IndexExpr]bool{}, lengths: map[*ast.CallExpr]bool{}}
	seen := map[*ast.Ident]bool{}
	owner := func(x ast.Expr) *ast.Ident {
		id, _ := ast.Unparen(x).(*ast.Ident)
		if id != nil && p.Info.ObjectOf(id) == slot {
			return id
		}
		return nil
	}
	for _, file := range p.Files {
		var parents []ast.Node
		ast.Inspect(file, func(n ast.Node) bool {
			if n == nil {
				parents = parents[:len(parents)-1]
				return true
			}
			switch x := n.(type) {
			case *ast.IndexExpr:
				if id := owner(x.X); id != nil && eagerRegistryIndexRead(x, parents) &&
					types.Identical(p.Info.TypeOf(x), array.Elem()) {
					seen[id], q.reads[x] = true, true
				}
			case *ast.CallExpr:
				name, _ := ast.Unparen(x.Fun).(*ast.Ident)
				if name != nil && p.Info.ObjectOf(name) == types.Universe.Lookup("len") &&
					len(x.Args) == 1 && !x.Ellipsis.IsValid() {
					if id := owner(x.Args[0]); id != nil {
						seen[id], q.lengths[x] = true, true
					}
				}
			}
			parents = append(parents, n)
			return true
		})
	}
	for id, obj := range p.Info.Uses {
		if obj == slot && !seen[id] {
			return nil
		}
	}
	if len(q.reads)+len(q.lengths) == 0 {
		return nil
	}
	return q
}

func (e Emitter) emitEagerStartupArrayRead(q *eagerStartupArray, x *ast.IndexExpr) string {
	if q == nil || q.p != e.p || !q.reads[x] {
		return ""
	}
	tasks := e.c.checkedEagerRegistryStartup()
	if tasks == nil || tasks.declarationArrays[q.slot] != q || !e.c.closedInitGlobal(q.slot) {
		e.reject(x, "read-only startup array lost its checked declaration")
	}
	e.checkNamedPanicOperands([]ast.Expr{x.X, x.Index}, "indexed read mixes calls with potentially trapping operands")
	// Evaluate the actual index before borrowing. Since every array use
	// has been closed, this cannot observe a modified array. Reading one
	// scalar also avoids cloning the full original generated table.
	return "{ let _rg_fixed_table_index = " + e.index(x.Index) + "; " +
		e.object(q.slot, q.slot.Name()) + ".with(|_rg_slot| _rg_slot.borrow()[_rg_fixed_table_index].clone()) }"
}
