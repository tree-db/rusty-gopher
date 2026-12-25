package compiler

import (
	"fmt"
	"go/types"
)

// The Go compiler's string-to-rune-slice capacity depends on its allocation
// choice. This first lowering admits only SSA uses that observe decoded
// values or length, never a retained slice header, capacity, or growth.
func typedIRRuneSliceReadUses(fn *IRFunction, value IRValueID) bool {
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
				if len(op.Inputs) != 1 || (op.Op != IRLen && op.Op != IRRangeInit) {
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
	if !typedIRRuneSliceReadUses(e.fn, i.Results[0]) {
		return "", true, fmt.Errorf("typed memory: string to rune slice requires capacity-blind direct index, length, or range uses")
	}
	return "crate::go_memory::Slice::literal(crate::go_string_range::StringRange::new((" +
		e.value(i.Inputs[0]) + ").clone()).map(|(_, rune)| rune).collect())", true, nil
}
