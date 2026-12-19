package compiler

import (
	"go/constant"
	"go/types"
)

// A Go untyped integer can be used in checked conversions or folded
// expressions even when it cannot be materialized in its default type.
// On the admitted Go amd64 target these defaults are int64 for ordinary
// integers and int32 for rune constants. Do not guess a Rust scalar ABI.
func untypedIntegerOutsideDefault(t types.Type, v constant.Value) bool {
	b, ok := types.Unalias(t).(*types.Basic)
	if !ok || v == nil || v.Kind() != constant.Int {
		return false
	}
	switch b.Kind() {
	case types.UntypedInt:
		_, fits := constant.Int64Val(v)
		return !fits
	case types.UntypedRune:
		n, fits := constant.Int64Val(v)
		return !fits || int64(int32(n)) != n
	}
	return false
}
