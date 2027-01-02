package compiler

import (
	"fmt"
	"go/types"
)

// The Go compiler's string-to-rune-slice capacity depends on its allocation
// choice. This first lowering admits only SSA uses that observe decoded
// values or length, never a retained slice header, capacity, or growth.
func typedIRRuneSliceReadUses(fn *IRFunction, value IRValueID) bool {
	return typedIRRuneSliceReadUsesWithConversion(fn, value, nil)
}

func typedIRRuneSliceReadUsesWithConversion(fn *IRFunction, value IRValueID, conversion func(IRInstr) bool) bool {
	if fn == nil || value == 0 || int(value) >= len(fn.Values) {
		return false
	}
	indexes := make(map[IRPlaceID]bool)
	for n := 1; n < len(fn.Places); n++ {
		place := fn.Places[n]
		if place.Index == value {
			return false
		}
		if place.Base == value {
			if place.Kind != IRPlaceIndex || place.Parent != 0 {
				return false
			}
			indexes[place.ID] = true
		}
	}
	for n := 1; n < len(fn.Places); n++ {
		place := fn.Places[n]
		if indexes[place.Parent] {
			return false
		}
	}
	seen := false
	for n := 1; n < len(fn.Blocks); n++ {
		block := fn.Blocks[n]
		for _, op := range block.Instrs {
			if op.Callee == value {
				return false
			}
			for _, arg := range op.Inputs {
				if arg != value {
					continue
				}
				// The ordinary two-value slice range owns its private
				// iterator. Index-only range uses the same IRLen.
				if len(op.Inputs) != 1 || (op.Op != IRLen && op.Op != IRRangeInit &&
					!(op.Op == IRConvert && conversion != nil && conversion(op))) {
					return false
				}
				seen = true
			}
			for _, place := range op.Places {
				if !indexes[place] {
					continue
				}
				if op.Op != IRLoad || len(op.Places) != 1 || len(op.Results) != 1 {
					return false
				}
				seen = true
			}
		}
		for _, input := range block.Term.Inputs {
			if input == value {
				return false
			}
		}
	}
	return seen
}

// The same byte decoder as ordinary Go string range consumes one byte for
// each invalid encoding. Its emitted rune slice is only a private carrier:
// direct index checks, length and iteration remain common memory operations.
func (e irRustEmitter) memoryRuneSliceConvert(i IRInstr, from, to IRTypeID, target IRType) (string, bool, error) {
	if target.Kind != IRTypeSlice || target.Elem == 0 || int(target.Elem) >= len(e.p.Types) ||
		e.p.Types[target.Elem].Go == nil || !types.Identical(e.p.Types[target.Elem].Go, types.Typ[types.Int32]) {
		return "", false, nil
	}
	src, dst := e.p.Types[from].Go, e.p.Types[to].Go
	if src == nil || dst == nil || !types.ConvertibleTo(src, dst) {
		return "", true, fmt.Errorf("typed memory: unproved string to rune slice conversion")
	}
	readOnly := typedIRRuneSliceReadUsesWithConversion(e.fn, i.Results[0], func(consumer IRInstr) bool {
		if len(consumer.Results) != 1 || len(consumer.Places) != 0 || consumer.Callee != 0 {
			return false
		}
		fromID, ok := e.memoryValueType(consumer.Inputs[0])
		toID, ok2 := e.memoryValueType(consumer.Results[0])
		result, ok3 := e.memoryShape(toID)
		return ok && ok2 && ok3 && fromID == to && result.Kind == IRTypeBasic && result.Basic == types.String &&
			e.p.Types[toID].Go != nil && types.ConvertibleTo(dst, e.p.Types[toID].Go)
	})
	if !readOnly && (e.interfaces == nil || !typedIRLocalRuneSliceSlotProof(e.p, e.interfaces.familyBindings, e.fn, i)) {
		return "", true, fmt.Errorf("typed memory: string to rune slice requires capacity-blind direct index, length, or range uses (including direct checked string conversion)")
	}
	return "crate::go_memory::Slice::literal(crate::go_string_range::StringRange::new((" +
		e.value(i.Inputs[0]) + ").clone()).map(|(_, rune)| rune).collect())", true, nil
}

// Go's slice-to-string conversion observes only the current elements, not
// capacity or backing identity. The checked rune element is exactly int32
// (including aliases); a defined slice type is accepted only if Go itself
// says that its checked source type is convertible to the checked string.
func (e irRustEmitter) memoryRuneSliceToString(i IRInstr, from, to IRTypeID, source IRType) (string, bool, error) {
	if source.Kind != IRTypeSlice || source.Elem == 0 || int(source.Elem) >= len(e.p.Types) ||
		e.p.Types[source.Elem].Go == nil || !types.Identical(e.p.Types[source.Elem].Go, types.Typ[types.Int32]) {
		return "", false, nil
	}
	src, dst := e.p.Types[from].Go, e.p.Types[to].Go
	if src == nil || dst == nil || !types.ConvertibleTo(src, dst) {
		return "", true, fmt.Errorf("typed memory: unproved rune slice to string conversion")
	}
	// Each valid scalar is UTF-8 encoded, every invalid scalar (negative,
	// above MaxRune, or surrogate) becomes U+FFFD. Reading live indices
	// snapshots the current visible slice, preserving aliases and offsets
	// without retaining the slice or copying its whole backing allocation.
	return "{ let __rg_runes = &(" + e.value(i.Inputs[0]) + "); " +
		"let mut __rg_bytes = Vec::<u8>::new(); " +
		"for __rg_i in 0..__rg_runes.len() { " +
		"let __rg_rune = char::from_u32(__rg_runes.get(__rg_i) as u32).unwrap_or('\\u{fffd}'); " +
		"let mut __rg_utf8 = [0u8; 4]; __rg_bytes.extend_from_slice(__rg_rune.encode_utf8(&mut __rg_utf8).as_bytes()); } __rg_bytes }", true, nil
}
