package compiler

import _ "embed"

// The generic sequential Go test context uses the same raw-byte rune
// decoder as the language runtime and the pinned compiler's Go IsPrint
// table. The runner carries the canonical Go testing source notices.
//
//go:embed runtime/go_testing.rs
var genericTestingBody string

func genericTestingRuntime() string {
	return goRawRuneDecoder + printTable() + genericTestingBody
}
