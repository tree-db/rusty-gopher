package compiler

import "go/types"

// memoryLayoutFacts keeps Go representation facts separate from the Rust
// representation. In particular Slice and Ptr have different Rust storage
// sizes; using Rust size_of for a Go append growth profile is incorrect.
type memoryLayoutFacts struct {
	Width     int64
	Alignment int64
	Scan      bool
}

// concreteGoMemoryLayout computes facts for a fully instantiated Go value
// under the given target Sizes. The typed IR must separately select an
// implementation and prove that the particular operation is representable.
// Pointer-bearing types terminate the scan recursion at their own header,
// but their referred graph is still checked for unsubstituted type parameters.
func concreteGoMemoryLayout(t types.Type, sizes types.Sizes) (memoryLayoutFacts, bool) {
	if t == nil || sizes == nil {
		return memoryLayoutFacts{}, false
	}
	seen := map[types.Type]bool{}
	var concrete func(types.Type) bool
	concrete = func(raw types.Type) bool {
		if raw == nil {
			return false
		}
		t := types.Unalias(raw)
		if seen[t] {
			return true
		}
		seen[t] = true
		switch q := t.(type) {
		case *types.Basic:
			return q.Kind() != types.Invalid && q.Info()&types.IsUntyped == 0
		case *types.Named:
			if q.TypeParams().Len() != q.TypeArgs().Len() {
				return false
			}
			for i := 0; i < q.TypeArgs().Len(); i++ {
				if !concrete(q.TypeArgs().At(i)) {
					return false
				}
			}
			return concrete(q.Underlying())
		case *types.Pointer:
			return concrete(q.Elem())
		case *types.Slice:
			return concrete(q.Elem())
		case *types.Array:
			return q.Len() >= 0 && concrete(q.Elem())
		case *types.Map:
			return concrete(q.Key()) && concrete(q.Elem())
		case *types.Chan:
			return concrete(q.Elem())
		case *types.Struct:
			for i := 0; i < q.NumFields(); i++ {
				if !concrete(q.Field(i).Type()) {
					return false
				}
			}
			return true
		case *types.Signature:
			if q.TypeParams().Len() != 0 {
				return false
			}
			for _, tuple := range []*types.Tuple{q.Params(), q.Results()} {
				for i := 0; i < tuple.Len(); i++ {
					if !concrete(tuple.At(i).Type()) {
						return false
					}
				}
			}
			return true
		case *types.Interface:
			if !q.IsMethodSet() {
				return false
			}
			for i := 0; i < q.NumMethods(); i++ {
				if !concrete(q.Method(i).Type()) {
					return false
				}
			}
			return true
		default:
			return false // Type parameters, tuples, constraints and unknown kinds.
		}
	}
	if !concrete(t) {
		return memoryLayoutFacts{}, false
	}
	width, align := sizes.Sizeof(t), sizes.Alignof(t)
	if width < 0 || align <= 0 {
		return memoryLayoutFacts{}, false
	}
	var pointerData func(types.Type) bool
	pointerData = func(t types.Type) bool {
		switch q := types.Unalias(t).Underlying().(type) {
		case *types.Basic:
			return q.Kind() == types.String || q.Kind() == types.UnsafePointer
		case *types.Pointer, *types.Slice, *types.Map, *types.Chan, *types.Signature, *types.Interface:
			return true
		case *types.Array:
			return q.Len() != 0 && pointerData(q.Elem())
		case *types.Struct:
			for i := 0; i < q.NumFields(); i++ {
				if pointerData(q.Field(i).Type()) {
					return true
				}
			}
		}
		return false
	}
	return memoryLayoutFacts{Width: width, Alignment: align, Scan: pointerData(t)}, true
}
