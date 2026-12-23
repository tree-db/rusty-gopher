package compiler

import _ "embed"

// The structured typed IR string range uses the exact same raw byte decoder
// as the ordinary compiler's published string runtime.
//
//go:embed runtime/go_string_range.rs
var genericStringRangeBody string

func genericStringRangeRuntime() string {
	return goRawRuneDecoder + genericStringRangeBody
}
