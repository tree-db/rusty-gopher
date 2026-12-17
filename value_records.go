package main

import "go/types"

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
	return true
}
