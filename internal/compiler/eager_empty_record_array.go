package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

// Zero length is a Go array property, not a prediction about a query
// or about how often a loop really executes. This narrow private
// declaration permits only range use, so no element of its anonymous
// record type is ever constructed, read, copied, addressed or compared.
type eagerEmptyRecordArray struct {
	p      *Package
	slot   *types.Var
	source *ast.CompositeLit
	ranges map[*ast.RangeStmt]bool
}

func planEagerEmptyRecordArray(p *Package, spec *ast.ValueSpec) *eagerEmptyRecordArray {
	if p == nil || p.Type == nil || p.Info == nil || spec == nil ||
		len(spec.Names) != 1 || len(spec.Values) != 1 {
		return nil
	}
	slot, _ := p.Info.Defs[spec.Names[0]].(*types.Var)
	if slot == nil || slot.Name() == "_" || slot.Exported() ||
		slot.Pkg() != p.Type || slot.Parent() != p.Type.Scope() {
		return nil
	}
	arr, _ := slot.Type().(*types.Array)
	if arr == nil || arr.Len() != 0 {
		return nil
	}
	record, _ := arr.Elem().(*types.Struct)
	if record == nil || record.NumFields() == 0 || record.NumFields() > 64 {
		return nil
	}
	for i := 0; i < record.NumFields(); i++ {
		f := record.Field(i)
		b, _ := f.Type().(*types.Basic)
		if f.Embedded() || record.Tag(i) != "" || b == nil ||
			(b.Kind() != types.Int && b.Kind() != types.String && b.Kind() != types.Bool) {
			return nil
		}
	}
	lit, _ := ast.Unparen(spec.Values[0]).(*ast.CompositeLit)
	if lit == nil || len(lit.Elts) != 0 || !types.Identical(p.Info.TypeOf(lit), arr) {
		return nil
	}
	q := &eagerEmptyRecordArray{p: p, slot: slot, source: lit, ranges: map[*ast.RangeStmt]bool{}}
	uses := map[*ast.Ident]bool{}
	for _, file := range p.Files {
		var parents []ast.Node
		ast.Inspect(file, func(n ast.Node) bool {
			if n == nil {
				parents = parents[:len(parents)-1]
				return true
			}
			if r, ok := n.(*ast.RangeStmt); ok && r.Body != nil && r.Tok == token.DEFINE &&
				r.Key != nil && r.Value != nil && eagerRegistryRangeBindings(r) {
				id, _ := ast.Unparen(r.X).(*ast.Ident)
				value, _ := r.Value.(*ast.Ident)
				if id != nil && p.Info.ObjectOf(id) == slot && value != nil && value.Name != "_" {
					// A labelled loop belongs to the ordinary explicit
					// control-label path, not this short emitter.
					labelled := false
					if len(parents) != 0 {
						_, labelled = parents[len(parents)-1].(*ast.LabeledStmt)
					}
					v, _ := p.Info.Defs[value].(*types.Var)
					if !labelled && v != nil && types.Identical(v.Type(), record) {
						uses[id], q.ranges[r] = true, true
					}
				}
			}
			parents = append(parents, n)
			return true
		})
	}
	for id, obj := range p.Info.Uses {
		if obj == slot && !uses[id] {
			return nil
		}
	}
	if len(q.ranges) == 0 {
		return nil
	}
	return q
}

func (e Emitter) eagerEmptyRecordArraySlot(q *eagerEmptyRecordArray, spec *ast.ValueSpec) (string, string) {
	if q == nil || q.p != e.p || spec == nil || len(spec.Names) != 1 || len(spec.Values) != 1 ||
		e.p.Info.Defs[spec.Names[0]] != q.slot || q.source != ast.Unparen(spec.Values[0]) ||
		!e.c.closedInitGlobal(q.slot) {
		e.reject(spec, "empty startup array lost its exact private declaration")
	}
	// There is no element layout observer. Keep exactly one zero array
	// slot (size zero) and its original one checker-ordered store.
	sym := "_rg_init_global_" + name(q.slot.Name())
	return fmt.Sprintf("std::thread_local! { pub(crate) static %s: std::cell::RefCell<[(); 0]> = std::cell::RefCell::new([]); }\n", sym),
		sym + " as " + name(q.slot.Name())
}

func (e Emitter) eagerEmptyRecordArrayRange(q *eagerEmptyRecordArray, r *ast.RangeStmt) string {
	if q == nil || q.p != e.p || !q.ranges[r] {
		return ""
	}
	tasks := e.c.checkedEagerRegistryStartup()
	if tasks == nil || tasks.emptyRecordArrays[q.slot] != q || !e.c.closedInitGlobal(q.slot) {
		e.reject(r, "empty array range lost its checked startup slot")
	}
	// Evaluate the same direct zero-length array before the range. Its
	// source body is unreachable; Go never assigns either range binding
	// or evaluates any body operation. No record field layout is invented.
	return "{ let _rg_zero_range_len = " + e.object(q.slot, q.slot.Name()) +
		".with(|_rg_slot| _rg_slot.borrow().len()); for _ in 0.._rg_zero_range_len {} }\n"
}
