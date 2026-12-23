package compiler

import _ "embed"

// The ordinary typed IR backend emits this reusable value/place runtime when
// needed. This is source only until the backend chooses a capability-checked
// representation; existing generated crates are not changed by this binding.
//
//go:embed runtime/go_memory.rs
var genericMemoryRuntime string
