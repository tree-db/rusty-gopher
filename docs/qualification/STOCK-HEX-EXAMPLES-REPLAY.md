# Five unchanged stock Go Hex examples

This page preserves the historical five-root selection and snapshot.
The later [combined replay](STOCK-HEX-COMPLETE-REPLAY.md) verifies all six
original examples together with all twelve unchanged internal units.

`--tests examples --package ./path/to/pkg` keeps the package's runnable stdout
examples, not its unit, benchmark or fuzz entries. Repeat
`--example-root ExampleName` to require exact names instead of all runnable
examples. The receipt records each selected or skipped entry. Go still loads
and type-checks the complete selected build. The option does not discard any
source file, initializer, import, or helper, and does not turn a selected call
to an omitted test root into a no-op.

`./scripts/verify/verify-stock-hex-examples.sh` verifies five original Go 1.26.3 roots in
both Go-free Rust profiles: Encode, Decode, DecodeString, Dump, and
EncodeToString. The installed Go toolchain runs all six original Go examples.
The native replay uses a *private physical copy* of the toolchain, with the
unchanged internal `hex_test.go` outside the selected source view. No retained
Go file is edited. The compiler compiles unchanged `hex.go` and
`example_test.go`, checks the five named stdout transcripts, and records
`ExampleDumper` as unselected. The Dumper example needs its separate
`os.Stdout` writer and deferred close; it is not lowered by this work.

The [selection receipt](../../generated/go-stock-hex-selected-examples/go2rust-test-selection.json)
lists the six example roots in the private source view. It does not list
the [12 original unit tests and four benchmarks](../../oracle/stock-hex/selection.json)
from the internal file, which are excluded at the file boundary. This is
not a pass for the full original Hex test suite.

The built-in `log.Fatal(error)` statement in an explicitly selected stdout
example is a failure path, not successful stdout. The Rust harness evaluates
the error once and fails that example without exiting the whole Rust test
process. It deliberately does not match Go's stderr log prefix/timestamps.
An example containing a defer or a nested literal cannot use this new fatal
lowering to unwind differently. Production logging and other logger calls
are not supported here. The verifier runs a failure case on both systems,
checks omission and init safeguards, and checks that the generated Hex
production counterpart still matches the shipped source.
