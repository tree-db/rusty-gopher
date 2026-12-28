package compiler

import (
	"fmt"
	"go/types"
	"strings"
)

// Emit equality for the actual comparable concrete Go type. The expressions
// are references to already evaluated values. No source shape or Rust Eq/Hash
// constraint is used as a substitute for Go comparability.
func (e irRustEmitter) memoryComparableExpr(id IRTypeID, left, right string) (string, error) {
	t, ok := e.memoryShape(id)
	if !ok || e.p.Types[id].Go == nil || !types.Comparable(e.p.Types[id].Go) {
		return "", fmt.Errorf("typed memory: value is not a comparable Go type")
	}
	switch t.Kind {
	case IRTypeBasic:
		basic := types.Typ[t.Basic]
		if basic == nil || basic.Kind() == types.UnsafePointer || basic.Info()&types.IsUntyped != 0 {
			return "", fmt.Errorf("typed memory: key scalar representation not ready")
		}
		if _, err := e.rustType(id); err != nil {
			return "", err
		}
		return "(" + left + " == " + right + ")", nil
	case IRTypeChan:
		return e.memoryChannelComparablePair(id,id,left,right)
	case IRTypePointer:
		// Pointer equality is defined by Go location identity; zero-sized
		// pointees have implementation-dependent address comparison.
		layout, ok := concreteGoMemoryLayout(e.p.Types[t.Elem].Go, types.SizesFor("gc", "amd64"))
		if !ok || layout.Width == 0 {
			return "", fmt.Errorf("typed memory: zero-sized or unresolved Go pointer identity")
		}
		return "(" + left + ").same(" + right + ")", nil
	case IRTypeArray:
		// Go has already evaluated both outer operand values. A checked
		// zero-length array compares no elements, even though their type
		// must be comparable. Avoid emitting an unreachable but still
		// Rust-typechecked element expression into projected records.
		if t.Len == 0 {
			actual, ok := types.Unalias(e.p.Types[id].Go).Underlying().(*types.Array)
			if !ok || actual.Len() != 0 || !e.memoryEqualityElement(t.Elem, actual.Elem()) {
				return "", fmt.Errorf("typed memory: actual empty array equality shape differs")
			}
			return "true", nil
		}
		part, err := e.memoryComparableExpr(t.Elem, "a", "b")
		if err != nil {
			return "", err
		}
		return "(" + left + ").0.iter().zip((" + right + ").0.iter()).all(|(a, b)| " + part + ")", nil
	case IRTypeStruct:
		parts := []string{}
		for k, f := range t.Fields {
			if f.Name == "_" {
				continue
			}
			field := e.memoryFieldName(k, f.Name)
			part, err := e.memoryComparableExpr(f.Type, "&("+left+")."+field, "&("+right+")."+field)
			if err != nil {
				return "", err
			}
			parts = append(parts, part)
		}
		if len(parts) == 0 {
			return "true", nil
		}
		return "(" + strings.Join(parts, " && ") + ")", nil
	case IRTypeInterface:
		if _, err := e.rustType(id); err != nil {
			return "", err
		}
		return "(" + left + ").go_equal(" + right + ").expect(\"uncomparable Go interface value\")", nil
	default:
		return "", fmt.Errorf("typed memory: unsupported Go comparable type %d", id)
	}
}

// Hashability/comparability of a dynamic interface is checked even in
// a zero-entry map. Traverse the actual comparable composite key and use D's
// common InterfaceValue validator for nested interface slots. Comparing a
// value with itself is not equivalent (NaN, dynamic type identity).
func (e irRustEmitter) memoryKeyValidation(id IRTypeID, value string) (string, error) {
	t, ok := e.memoryShape(id)
	if !ok || e.p.Types[id].Go == nil || !types.Comparable(e.p.Types[id].Go) {
		return "", fmt.Errorf("typed memory: value is not a comparable Go key")
	}
	switch t.Kind {
	case IRTypeInterface:
		if _, err := e.rustType(id); err != nil {
			return "", err
		}
		return "(" + value + ").map_key_validate().expect(\"uncomparable Go map key\");", nil
	case IRTypeArray:
		code, err := e.memoryKeyValidation(t.Elem, "elem")
		if err != nil || code == "" || t.Len == 0 {
			return "", err
		}
		return "for elem in (" + value + ").0.iter() { " + code + " }", nil
	case IRTypeStruct:
		var parts []string
		for k, field := range t.Fields {
			if field.Name == "_" {
				continue
			}
			code, err := e.memoryKeyValidation(field.Type, "&("+value+")."+e.memoryFieldName(k, field.Name))
			if err != nil {
				return "", err
			}
			if code != "" {
				parts = append(parts, code)
			}
		}
		return strings.Join(parts, " "), nil
	case IRTypeBasic, IRTypePointer, IRTypeChan:
		return "", nil
	default:
		return "", fmt.Errorf("typed memory: key validation not ready for type %d", id)
	}
}

func (e irRustEmitter) memoryKeyOps(id IRTypeID) (string, error) {
	key, err := e.rustType(id)
	if err != nil {
		return "", err
	}
	eq, err := e.memoryComparableExpr(id, "a", "b")
	if err != nil {
		return "", err
	}
	check, err := e.memoryKeyValidation(id, "key")
	if err != nil {
		return "", err
	}
	if check == "" {
		return fmt.Sprintf("crate::go_map::KeyOps::new(|_: &%s| {}, |a: &%s, b: &%s| %s)", key, key, key, eq), nil
	}
	return fmt.Sprintf("crate::go_map::KeyOps::new(|key: &%s| { %s }, |a: &%s, b: &%s| %s)", key, check, key, key, eq), nil
}

func (e irRustEmitter) memoryMapType(t IRType) (string, bool, error) {
	if t.Key == 0 || int(t.Key) >= len(e.p.Types) || e.p.Types[t.Key].Go == nil || !types.Comparable(e.p.Types[t.Key].Go) {
		return "", true, fmt.Errorf("typed memory: invalid Go map key type")
	}
	key, err := e.rustType(t.Key)
	if err != nil {
		return "", true, err
	}
	value, err := e.rustType(t.Elem)
	if err != nil {
		return "", true, err
	}
	if _, err := e.memoryKeyOps(t.Key); err != nil {
		return "", true, err
	}
	return fmt.Sprintf("crate::go_map::Map<%s, %s>", key, value), true, nil
}

type irRustMapPlace struct {
	base string
	key  string
	ops  string
}

// A Go map element is a load/store pseudo-location, but not addressable.
// Consume only the evaluated map descriptor and key; no map borrow or key
// operation is performed until the actual lookup or store instruction.
func (e irRustEmitter) memoryMapPlace(id IRPlaceID) (irRustMapPlace, bool, error) {
	if e.fn == nil || id == 0 || int(id) >= len(e.fn.Places) {
		return irRustMapPlace{}, false, nil
	}
	place := e.fn.Places[id]
	if place.Kind != IRPlaceIndex || place.Parent != 0 {
		return irRustMapPlace{}, false, nil
	}
	ty, ok := e.memoryValueType(place.Base)
	if !ok {
		return irRustMapPlace{}, false, nil
	}
	t, ok := e.memoryShape(ty)
	if !ok || t.Kind != IRTypeMap {
		return irRustMapPlace{}, false, nil
	}
	keyType, ok := e.memoryValueType(place.Index)
	if !ok || keyType != t.Key || place.Type != t.Elem {
		return irRustMapPlace{}, true, fmt.Errorf("typed memory: map pseudo-place type mismatch")
	}
	keys, err := e.memoryKeyOps(t.Key)
	if err != nil {
		return irRustMapPlace{}, true, err
	}
	return irRustMapPlace{base: e.value(place.Base), key: e.value(place.Index), ops: keys}, true, nil
}

func (e irRustEmitter) memoryMapPlaceLoad(id IRPlaceID, commaOK bool) (string, bool, error) {
	p, handled, err := e.memoryMapPlace(id)
	if !handled || err != nil {
		return "", handled, err
	}
	method := "get"
	if commaOK {
		method = "lookup"
	}
	return fmt.Sprintf("(%s).%s(&(%s), &(%s))", p.base, method, p.key, p.ops), true, nil
}

func (e irRustEmitter) memoryMapPlaceStore(id IRPlaceID, value string) (string, bool, error) {
	p, handled, err := e.memoryMapPlace(id)
	if !handled || err != nil {
		return "", handled, err
	}
	return fmt.Sprintf("(%s).put((%s).clone(), %s, &(%s));\n", p.base, p.key, value, p.ops), true, nil
}

func (e irRustEmitter) memoryMapDelete(mapValue, keyValue IRValueID) (string, error) {
	t, ok := e.memoryValueType(mapValue)
	x, ok2 := e.memoryShape(t)
	k, ok3 := e.memoryValueType(keyValue)
	if !ok || !ok2 || !ok3 || x.Kind != IRTypeMap || k != x.Key {
		return "", fmt.Errorf("typed memory: map delete type mismatch")
	}
	ops, err := e.memoryKeyOps(x.Key)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("(%s).delete(&(%s), &(%s));\n", e.value(mapValue), e.value(keyValue), ops), nil
}

func (e irRustEmitter) memoryClear(value IRValueID) (string, error) {
	t, ok := e.memoryValueType(value)
	x, ok2 := e.memoryShape(t)
	if !ok || !ok2 || (x.Kind != IRTypeMap && x.Kind != IRTypeSlice) {
		return "", fmt.Errorf("typed memory: clear needs a map or slice")
	}
	return "(" + e.value(value) + ").clear();\n", nil
}
