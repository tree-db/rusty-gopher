package compiler

import (
	"fmt"
	"go/types"
	"strings"
)

// This is a checked Go value comparison, not an assignment conversion
// or a Rust layout comparison. Go permits equality of a comparable
// named array/struct and an assignable distinct unnamed type. Both
// operand values have already been sampled in ordinary SSA order.
func (e irRustEmitter) memoryEqualityType(id IRTypeID) (types.Type, IRType, error) {
	if e.p == nil || id == 0 || int(id) >= len(e.p.Types) || e.p.Types[id].ID != id {
		return nil, IRType{}, fmt.Errorf("typed memory: invalid equality operand type")
	}
	t := e.p.Types[id].Go
	shape, ok := e.memoryShape(id)
	if t == nil || !ok || !types.Comparable(t) {
		return nil, IRType{}, fmt.Errorf("typed memory: equality operand is not an actual comparable Go type")
	}
	return t, shape, nil
}

func (e irRustEmitter) memoryEqualityField(s *types.Struct, index int, field IRField) bool {
	if e.p == nil || s == nil || index < 0 || index >= s.NumFields() ||
		field.Type == 0 || int(field.Type) >= len(e.p.Types) || field.Go == nil {
		return false
	}
	actual := s.Field(index)
	t := e.p.Types[field.Type].Go
	return t != nil && field.Name == actual.Name() &&
		field.Embedded == actual.Embedded() && field.Tag == s.Tag(index) &&
		types.Id(field.Go.Pkg(), field.Go.Name()) == types.Id(actual.Pkg(), actual.Name()) &&
		field.Go.Embedded() == actual.Embedded() &&
		types.Identical(field.Go.Type(), actual.Type()) &&
		types.Identical(t, actual.Type())
}

func (e irRustEmitter) memoryEqualityElement(id IRTypeID, actual types.Type) bool {
	return e.p != nil && id != 0 && int(id) < len(e.p.Types) &&
		e.p.Types[id].Go != nil && actual != nil &&
		types.Identical(e.p.Types[id].Go, actual)
}

// Both expressions are references to the actual independently sampled
// Go operand values. No additional Place load, conversion, or byte cast
// is allowed. The existing same-type comparator continues to own the
// scalar, pointer-location, and dynamic-interface leaf semantics.
func (e irRustEmitter) memoryComparablePairExpr(leftID, rightID IRTypeID, left, right string) (string, error) {
	if leftID == rightID {
		return e.memoryComparableExpr(leftID, left, right)
	}
	lt, ls, err := e.memoryEqualityType(leftID)
	if err != nil { return "", err }
	rt, rs, err := e.memoryEqualityType(rightID)
	if err != nil { return "", err }
	if !types.AssignableTo(lt, rt) && !types.AssignableTo(rt, lt) {
		return "", fmt.Errorf("typed memory: distinct equality operands are not assignable")
	}
	lu, ru := types.Unalias(lt).Underlying(), types.Unalias(rt).Underlying()
	if !types.Identical(lu, ru) {
		return "", fmt.Errorf("typed memory: distinct equality operands lack identical underlying Go types")
	}
	if ls.Kind != rs.Kind {
		return "", fmt.Errorf("typed memory: distinct equality shapes disagree")
	}
	switch l := lu.(type) {
	case *types.Array:
		r, ok := ru.(*types.Array)
		if !ok || ls.Kind != IRTypeArray || ls.Len != l.Len() || rs.Len != r.Len() ||
			l.Len() != r.Len() ||
			!e.memoryEqualityElement(ls.Elem, l.Elem()) || !e.memoryEqualityElement(rs.Elem, r.Elem()) {
			return "", fmt.Errorf("typed memory: actual array equality element/length proof differs")
		}
		// Static comparability was checked even when length is zero.
		// No element value is compared in an actual empty array.
		if l.Len() == 0 { return "true", nil }
		part, err := e.memoryComparablePairExpr(ls.Elem, rs.Elem, "a", "b")
		if err != nil { return "", err }
		return "(" + left + ").0.iter().zip((" + right + ").0.iter()).all(|(a, b)| " + part + ")", nil

	case *types.Struct:
		r, ok := ru.(*types.Struct)
		if !ok || ls.Kind != IRTypeStruct || l.NumFields() != r.NumFields() ||
			len(ls.Fields) != l.NumFields() || len(rs.Fields) != r.NumFields() {
			return "", fmt.Errorf("typed memory: actual struct equality field count differs")
		}
		var parts []string
		for k, lf := range ls.Fields {
			rf := rs.Fields[k]
			if !e.memoryEqualityField(l, k, lf) || !e.memoryEqualityField(r, k, rf) ||
				lf.Name != rf.Name || !types.Identical(l.Field(k).Type(), r.Field(k).Type()) {
				return "", fmt.Errorf("typed memory: actual corresponding equality fields differ")
			}
			// Blank fields contribute to static comparability, but never
			// to the actual comparison result. Evaluate all other fields
			// in declared source order with short-circuit AND.
			if lf.Name == "_" { continue }
			leftField := e.memoryFieldName(k, lf.Name)
			rightField := e.memoryFieldName(k, rf.Name)
			part, err := e.memoryComparablePairExpr(lf.Type, rf.Type,
				"&("+left+")."+leftField, "&("+right+")."+rightField)
			if err != nil { return "", err }
			parts = append(parts, part)
		}
		if len(parts) == 0 { return "true", nil }
		return "(" + strings.Join(parts, " && ") + ")", nil

	default:
		// Leaf descriptors should intern identical Go types to the same
		// ID. If equivalent actual Go leaf identity has a distinct ID,
		// permit the existing leaf operation only with identical checked
		// Rust representation. This is not an assignable-scalar or
		// pointer conversion: actual Go type identity remains necessary.
		if !types.Identical(lt, rt) {
			return "", fmt.Errorf("typed memory: distinct equality leaf lacks identical Go type")
		}
		lr, err := e.rustType(leftID)
		if err != nil { return "", err }
		rr, err := e.rustType(rightID)
		if err != nil { return "", err }
		if lr != rr {
			return "", fmt.Errorf("typed memory: identical equality leaf has incompatible representation")
		}
		return e.memoryComparableExpr(leftID, left, right)
	}
}
