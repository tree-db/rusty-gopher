package compiler

import "go/types"

// concreteRecursiveScalarLayout certifies one already-instantiated node
// layout. It does not make the node or any of its methods reachable. An
// owner must separately close the call graph, field access and escape rules
// before installing a RecursivePtr carrier for this layout.
type concreteRecursiveScalarLayout struct {
	runtime *recursiveRecordShape
	origin  *types.Struct
}

func checkedConcreteRecursiveScalarLayout(named *types.Named) *concreteRecursiveScalarLayout {
	if named == nil || named.TypeArgs().Len() != 1 {
		return nil
	}
	origin := named.Origin()
	obj := origin.Obj()
	if origin == named || obj == nil || obj.Pkg() == nil || obj.Parent() != obj.Pkg().Scope() ||
		origin.TypeParams().Len() != 1 {
		return nil
	}
	formal, arg := origin.TypeParams().At(0), named.TypeArgs().At(0)
	if !unconstrainedParam(formal) || !genericScalar(arg) {
		return nil
	}
	before, ok := origin.Underlying().(*types.Struct)
	after, actualOK := named.Underlying().(*types.Struct)
	if !ok || !actualOK || before.NumFields() != after.NumFields() {
		return nil
	}
	r := &recursiveRecordShape{named: named, edge: map[*types.Var]bool{}}
	payload := 0
	for i := 0; i < before.NumFields(); i++ {
		from, to := before.Field(i), after.Field(i)
		if from.Embedded() || from.Name() == "_" || before.Tag(i) != "" ||
			to.Origin() != from.Origin() {
			return nil
		}
		ft, tt := from.Type(), to.Type()
		if types.Identical(ft, formal) {
			if !types.Identical(tt, arg) {
				return nil
			}
			payload++
			continue
		}
		if ptr, ok := ft.(*types.Pointer); ok {
			tgt, ok := ptr.Elem().(*types.Named)
			if !ok || tgt.Origin() != origin || tgt.TypeArgs().Len() != 1 ||
				!types.Identical(tgt.TypeArgs().At(0), formal) {
				return nil
			}
			resolved, ok := tt.(*types.Pointer)
			if !ok || !types.Identical(resolved.Elem(), named) {
				return nil
			}
			r.edge[to] = true
			continue
		}
		if !genericScalar(ft) || !types.Identical(ft, tt) {
			return nil
		}
	}
	if payload == 0 || len(r.edge) == 0 {
		return nil
	}
	return &concreteRecursiveScalarLayout{runtime: r, origin: before}
}

// field keeps the field identity from the declaration and the receiver's
// full type arguments. A foreign field or another specialization of the
// same declaration cannot authorize this arena access.
func (p *concreteRecursiveScalarLayout) field(sel *types.Selection) *types.Var {
	if p == nil || sel == nil || sel.Kind() != types.FieldVal || len(sel.Index()) != 1 {
		return nil
	}
	recv := sel.Recv()
	if ptr, ok := recv.(*types.Pointer); ok {
		recv = ptr.Elem()
	}
	if !types.Identical(recv, p.runtime.named) {
		return nil
	}
	i := sel.Index()[0]
	picked, ok := sel.Obj().(*types.Var)
	if !ok || i < 0 || i >= p.origin.NumFields() ||
		picked.Origin() != p.origin.Field(i).Origin() {
		return nil
	}
	return p.runtime.named.Underlying().(*types.Struct).Field(i)
}
