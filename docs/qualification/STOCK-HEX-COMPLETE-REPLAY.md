# Combined original Go Hex tests and stdout examples

The combined verifier selects all twelve original unit tests and all six
original stdout examples, with no root omissions or source edits. It pins
all three input files against [the Go 1.26.3 source hashes](../../oracle/stock-hex/SHA256SUMS).
Both Go-free Rust profiles must match the same eighteen named Go roots.
The complete emitted Rust is checked in under
[generated/go-stock-hex-complete](../../generated/go-stock-hex-complete), with names,
counts, hashes and controls in the [exact evidence](../../oracle/stock-hex/complete-evidence.json).
The verified build passes all eighteen roots in Go, native Rust debug, and
native Rust release. Existing production Rust and the prior five-root native
snapshot are byte-identical. The previous [internal evidence](../../oracle/stock-hex/UNIT-EVIDENCE.md) and
five-root examples snapshot remain separate historical qualifications.

The additional original ExampleDumper uses the actual translated
encoder/dumper, not a replacement output fixture. Go's test runner has
already redirected os.Stdout when the example begins. The typed native
adapter supplies exactly that captured write endpoint, without exposing
a file handle or a production os API. The fixed stdout transcript contains
a final partial line: a native mutant that skips the original deferred
Close registration must fail that exact example.

This is a narrow reusable Example scope: one exact os.Stdout operand to a
selected unary io.Writer constructor that returns a fresh local
io.WriteCloser with one captured writer field; one top-level deferred
Close of its exact newly bound interface; only direct Write calls on
the same interface. The receiver and writer field cannot escape or
rebind. The new selected concrete Close accepts only writes to that
capture, ordinary non-callback operations and conversions. Unknown
callbacks, explicit cleanup panic, recovery, goroutines, or other
defer shapes stay refused. An input byte slice is admitted only when the
selected concrete Write cannot observe its spare capacity or retain
the input; the exact range-index one-byte window is within its original,
unrebound header length.

The native runner registers the current interface value, executes one
deferred Close after body return or unwind, then checks stdout. Return
before registration has no cleanup. It does not use a generic Rust Drop
path for user cleanup and does not implement nonlocal Go recover. Explicit
cleanup-panic Go programs are refused; an unexpected second native unwind
preserves both payloads and fails the test rather than aborting the test
process. Panic stack text is not claimed to be cross-language identical.

Run `./scripts/verify/verify-stock-hex-complete.sh /path/to/go2rust` with Go 1.26.3 and
Rust 1.93.1 on Linux/amd64. In addition to the original Go/Rust roots and
flush mutation it checks ordinary completion, early return before/after
registration, an original-language body panic, a native observer that
sees exactly one close after the panic and the original payload, a
defensive double-payload observer, and eight out-of-scope
controls with no emitted output. These controls do not omit or rewrite
any stock test sources.
