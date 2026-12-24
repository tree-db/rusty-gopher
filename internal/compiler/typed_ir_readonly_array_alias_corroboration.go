package compiler

import (
	"fmt"
	"go/types"
)

// An explicit correspondence between two independently checked views
// of an imported nominal scalar-array declaration. The two external
// packages are deliberately not interchangeable Go package objects.
// Their importers' actual selected source/archive receipts must be
// proved separately by the caller. This type-only check establishes
// no package/source authority, Go assignability, new IR identity,
// pointer result ABI, root/operation permission or initialization.
type typedIRReadOnlyArrayAliasCorroboration struct {
	source, independent *types.Package
	sourceAlias, independentAlias *types.TypeName
	canonical, corroborating *types.Named
	length int64
	element types.BasicKind
}

func typedIRReadOnlyAliasImported(pkg, dep *types.Package) bool {
	if pkg == nil || dep == nil || pkg == dep || pkg.Scope() == nil || !pkg.Complete() ||
		dep.Scope() == nil || !dep.Complete() {
		return false
	}
	count := 0
	for _, actual := range pkg.Imports() {
		if actual == dep {
			count++
		}
	}
	return count == 1
}

func typedIRReadOnlyAliasNamed(n *types.Named) (*types.Array, *types.Basic, bool) {
	if n == nil || n.Origin() != n || typedIRParamLen(n.TypeParams()) != 0 ||
		n.TypeArgs() != nil && n.TypeArgs().Len() != 0 {
		return nil, nil, false
	}
	obj := n.Obj()
	if obj == nil || obj.IsAlias() || !obj.Exported() || obj.Pkg() == nil ||
		!obj.Pkg().Complete() || obj.Pkg().Scope() == nil ||
		obj.Parent() != obj.Pkg().Scope() || obj.Pkg().Scope().Lookup(obj.Name()) != obj ||
		obj.Type() != n {
		return nil, nil, false
	}
	arr, ok := n.Underlying().(*types.Array)
	if !ok || arr.Len() <= 0 {
		return nil, nil, false
	}
	// The first independently corroborated nominal payload is an
	// array of literal builtin scalar values, not another nominal
	// declaration, pointer/reference, private record or callable.
	elem, ok := types.Unalias(arr.Elem()).(*types.Basic)
	if !ok {
		return nil, nil, false
	}
	switch elem.Kind() {
	case types.Bool, types.Int, types.Uint,
		types.Int8, types.Int16, types.Int32, types.Int64,
		types.Uint8, types.Uint16, types.Uint32, types.Uint64,
		types.Float32, types.Float64:
		if !types.Identical(elem, types.Typ[elem.Kind()]) {
			return nil, nil, false
		}
	default:
		return nil, nil, false
	}
	return arr, elem, true
}

// sourceAlias must be the result of the actual selected external
// source checker declaration, canonical the actual stock named
// declaration of that same import environment. independentAlias and
// corroborating are from independently acquired export metadata for
// the same selected packages. The caller must independently prove
// those selections and their actual importers/archive provenance;
// mere identical paths and these type shapes cannot prove that.
func typedIRCheckedReadOnlyArrayAliasCorroboration(source, independent *types.Package,
	sourceAlias, independentAlias *types.TypeName, canonical, corroborating *types.Named,
) (*typedIRReadOnlyArrayAliasCorroboration, error) {
	fail := func() (*typedIRReadOnlyArrayAliasCorroboration, error) {
		return nil, fmt.Errorf("unproved explicitly paired imported nominal fixed-array alias")
	}
	if source == nil || independent == nil || source == independent ||
		source.Scope() == nil || independent.Scope() == nil ||
		!source.Complete() || !independent.Complete() ||
		source.Path() == "" || source.Path() != independent.Path() ||
		source.Name() != independent.Name() ||
		sourceAlias == nil || independentAlias == nil || sourceAlias == independentAlias ||
		!sourceAlias.Exported() || sourceAlias.Name() != independentAlias.Name() ||
		!sourceAlias.IsAlias() || !independentAlias.IsAlias() ||
		sourceAlias.Type() == nil || independentAlias.Type() == nil ||
		sourceAlias.Pkg() != source || independentAlias.Pkg() != independent ||
		sourceAlias.Parent() != source.Scope() || independentAlias.Parent() != independent.Scope() ||
		source.Scope().Lookup(sourceAlias.Name()) != sourceAlias ||
		independent.Scope().Lookup(independentAlias.Name()) != independentAlias ||
		canonical == nil || corroborating == nil ||
		types.Unalias(sourceAlias.Type()) != canonical ||
		types.Unalias(independentAlias.Type()) != corroborating {
		return fail()
	}
	actualArr, actualElem, actualOK := typedIRReadOnlyAliasNamed(canonical)
	exportArr, exportElem, exportOK := typedIRReadOnlyAliasNamed(corroborating)
	if !actualOK || !exportOK || actualArr.Len() != exportArr.Len() ||
		!types.Identical(actualElem, exportElem) || !types.Identical(actualArr, exportArr) {
		return fail()
	}
	actualName, exportName := canonical.Obj(), corroborating.Obj()
	actualOwner, exportOwner := actualName.Pkg(), exportName.Pkg()
	if actualName.Name() != exportName.Name() ||
		actualOwner.Path() == "" || actualOwner.Path() != exportOwner.Path() ||
		actualOwner.Name() != exportOwner.Name() ||
		actualOwner.Path() == source.Path() ||
		!typedIRReadOnlyAliasImported(source, actualOwner) ||
		!typedIRReadOnlyAliasImported(independent, exportOwner) {
		return fail()
	}
	return &typedIRReadOnlyArrayAliasCorroboration{
		source: source, independent: independent,
		sourceAlias: sourceAlias, independentAlias: independentAlias,
		canonical: canonical, corroborating: corroborating,
		length: actualArr.Len(), element: actualElem.Kind(),
	}, nil
}

// For a receiverless ordinary function record only exact positions
// using the paired nominal pointer type. All other type positions
// still require ordinary Go type identity. This is a narrow export
// corroboration relation, not a replacement for types.Identical in
// the real compiler graph or an ABI admissibility/return agreement.
type typedIRReadOnlyArrayAliasFunction struct {
	alias *typedIRReadOnlyArrayAliasCorroboration
	source, independent *types.Func
	pointerInputs, pointerResults []int
}

func (a *typedIRReadOnlyArrayAliasCorroboration) compareFunction(source, independent *types.Func) (*typedIRReadOnlyArrayAliasFunction, error) {
	fail := func() (*typedIRReadOnlyArrayAliasFunction, error) {
		return nil, fmt.Errorf("unproved ordinary fixed-array alias signature correspondence")
	}
	if a == nil || source == nil || independent == nil || source == independent ||
		source.Origin() != source || independent.Origin() != independent ||
		!source.Exported() || source.Name() != independent.Name() ||
		source.Pkg() != a.source || independent.Pkg() != a.independent ||
		a.source == nil || a.independent == nil ||
		source.Parent() != a.source.Scope() || independent.Parent() != a.independent.Scope() ||
		a.source.Scope().Lookup(source.Name()) != source ||
		a.independent.Scope().Lookup(independent.Name()) != independent {
		return fail()
	}
	fresh, err := typedIRCheckedReadOnlyArrayAliasCorroboration(a.source, a.independent,
		a.sourceAlias, a.independentAlias, a.canonical, a.corroborating)
	if err != nil || fresh == nil || *fresh != *a {
		return fail()
	}
	sig, _ := source.Type().(*types.Signature)
	other, _ := independent.Type().(*types.Signature)
	if sig == nil || other == nil || sig.Recv() != nil || other.Recv() != nil ||
		sig.Variadic() || other.Variadic() || typedIRParamLen(sig.TypeParams()) != 0 ||
		typedIRParamLen(other.TypeParams()) != 0 || typedIRParamLen(sig.RecvTypeParams()) != 0 ||
		typedIRParamLen(other.RecvTypeParams()) != 0 {
		return fail()
	}
	match := func(x, y *types.Tuple) ([]int, bool) {
		if x.Len() != y.Len() {
			return nil, false
		}
		var matched []int
		for j := 0; j < x.Len(); j++ {
			left, right := x.At(j).Type(), y.At(j).Type()
			ptr, ptrOK := types.Unalias(left).(*types.Pointer)
			otherPtr, otherPtrOK := types.Unalias(right).(*types.Pointer)
			usesCanonical := ptrOK && types.Unalias(ptr.Elem()) == a.canonical
			usesCorroborating := otherPtrOK && types.Unalias(otherPtr.Elem()) == a.corroborating
			if usesCanonical || usesCorroborating {
				if !usesCanonical || !usesCorroborating {
					return nil, false
				}
				matched = append(matched, j)
				continue
			}
			if !types.Identical(left, right) {
				return nil, false
			}
		}
		return matched, true
	}
	in, ok := match(sig.Params(), other.Params())
	out, outOK := match(sig.Results(), other.Results())
	if !ok || !outOK || len(in)+len(out) == 0 {
		return fail()
	}
	return &typedIRReadOnlyArrayAliasFunction{alias: a, source: source,
		independent: independent, pointerInputs: in, pointerResults: out}, nil
}
