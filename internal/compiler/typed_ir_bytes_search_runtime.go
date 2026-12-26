package compiler

import _ "embed"

// The authenticated ordinary byte subsequence provider emits this
// separate module only when a checked subslice search call uses it.
// The generic place runtime remains byte-identical.
//
//go:embed runtime/go_byte_search.rs
var ordinaryByteSearchRuntime string
