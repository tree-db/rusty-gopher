package compiler

import "go/types"

// The boundary records a resolved method signature, but neither accepts its
// call sites nor certifies its body. In particular a synchronous function
// parameter is not a promise that arbitrary callbacks or nil calls lower.
type recursiveScalarMethodBinding struct {
	original *types.Func
	resolved *types.Func
	actual   map[*types.TypeParam]types.Type
}

func recursiveScalarComponentPointer(t types.Type, concrete []*types.Named) bool {
	p, ok := t.(*types.Pointer)
	if !ok {
		return false
	}
	for _, n := range concrete {
		if n != nil && types.Identical(p.Elem(), n) {
			return true
		}
	}
	return false
}

func recursiveScalarComponentValue(t types.Type, concrete []*types.Named) bool {
	return genericScalar(t) || recursiveScalarComponentPointer(t, concrete)
}

func recursiveScalarSynchronousCandidate(t types.Type, concrete []*types.Named) bool {
	s, ok := t.(*types.Signature)
	return ok && s.Recv() == nil && s.TypeParams().Len() == 0 && !s.Variadic() &&
		s.Params().Len() == 1 && s.Results().Len() == 0 &&
		recursiveScalarComponentValue(s.Params().At(0).Type(), concrete)
}

func bindRecursiveScalarMethod(receiver *types.Named, method *types.Func, component []*types.Named) *recursiveScalarMethodBinding {
	if receiver == nil || method == nil || receiver.TypeArgs().Len() != 1 ||
		!genericScalar(receiver.TypeArgs().At(0)) {
		return nil
	}
	method = method.Origin()
	s := method.Type().(*types.Signature)
	if s.Recv() == nil || s.RecvTypeParams().Len() != 1 || s.TypeParams().Len() != 0 || s.Variadic() {
		return nil
	}
	ptr, ok := s.Recv().Type().(*types.Pointer)
	if !ok {
		return nil
	}
	template, ok := ptr.Elem().(*types.Named)
	formal := s.RecvTypeParams().At(0)
	if !ok || template.Origin() != receiver.Origin() || template.TypeArgs().Len() != 1 ||
		!types.Identical(template.TypeArgs().At(0), formal) {
		return nil
	}
	if !recursiveScalarComponentPointer(types.NewPointer(receiver), component) {
		return nil
	}
	for i := 0; i < receiver.NumMethods(); i++ {
		resolved := receiver.Method(i)
		if resolved.Origin() != method {
			continue
		}
		sig := resolved.Type().(*types.Signature)
		if sig.Recv() == nil || !types.Identical(sig.Recv().Type(), types.NewPointer(receiver)) ||
			sig.Results().Len() > 1 {
			return nil
		}
		for j := 0; j < sig.Params().Len(); j++ {
			t := sig.Params().At(j).Type()
			if !recursiveScalarComponentValue(t, component) &&
				!recursiveScalarSynchronousCandidate(t, component) {
				return nil
			}
		}
		for j := 0; j < sig.Results().Len(); j++ {
			if !recursiveScalarComponentValue(sig.Results().At(j).Type(), component) {
				return nil
			}
		}
		return &recursiveScalarMethodBinding{
			original: method, resolved: resolved,
			actual: map[*types.TypeParam]types.Type{formal: receiver.TypeArgs().At(0)},
		}
	}
	return nil
}
