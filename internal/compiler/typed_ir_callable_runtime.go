package compiler

import _ "embed"

// Shared generic callable runtime, consumed by the typed IR backend
// for exact signature types. Merely embedding it does not install a
// legacy first-order/fixture callback override.
//
//go:embed runtime/typed_ir_callable.rs
var typedIRCallableRuntimeSource []byte

func typedIRCallableRuntime() []byte {
	return append([]byte(nil),typedIRCallableRuntimeSource...)
}
