package compiler

import _ "embed"

// The generic typed backend emits the shared map implementation only when its
// declared key/value semantics are supported; this source packet is not itself
// an activation hook or a package-specific translation.
//
//go:embed runtime/go_map.rs
var genericMapRuntime string
