package compiler

import "go/types"

func plainRaggedIntPrint(t types.Type) bool {
	if t == nil {
		return false
	}
	outer, ok := types.Unalias(t).(*types.Slice)
	// Exact anonymous [][]int (type aliases are identical). In
	// particular, a defined row or element may dispatch fmt methods.
	return ok && types.Identical(outer.Elem(), types.NewSlice(types.Typ[types.Int]))
}

const plainRaggedIntPrintRuntime = `
// No user callbacks run under these read borrows. The outer storage
// holds slice headers and cannot alias a backing allocation of i64;
// repeated or overlapping inner windows remain shared and live.
pub(crate) fn append_print_ragged_ints(out: &mut Vec<u8>, value: &Slice<Slice<i64>>) {
    append_plain_slice(out, value, append_print_ints);
}
`
