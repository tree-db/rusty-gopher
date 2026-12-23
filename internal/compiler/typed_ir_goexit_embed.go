package compiler

import _ "embed"

//go:embed runtime/typed_ir_goexit.rs
var typedIRGoexitRuntime []byte
