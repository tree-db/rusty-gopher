package compiler

import "go/types"

// Blank integer fields are never addressable in Go. Erasing them in
// the Rust value representation does not promise a compatible wire or
// native layout; layout-only Go queries still use the Go type checker.
func integerPadding(t types.Type) bool {
	if a, ok := t.Underlying().(*types.Array); ok {
		t = a.Elem()
	}
	b, ok := t.Underlying().(*types.Basic)
	return ok && b.Info()&types.IsInteger != 0
}
