# Live byte trim views with Go rune semantics

Direct standard `bytes.TrimRightFunc` admits a same-package private compiled
predicate with the exact `func(rune) bool` signature, not a function value or
closure. Each rune is decoded from the live backing in reverse, one byte at a
time on malformed input, and passed to the predicate exactly once. The read
borrow ends before invoking Go code. If the predicate stops the trim, the
original Go implementation reads the retained byte and its **current** width
again from the full source remainder. The returned prefix preserves the
original slice backing, capacity, and nil/non-nil distinction.

Direct standard `bytes.TrimLeft` supports a Go constant string cutset or a
same-package private plain string variable with one constant initializer.
The typed graph checks every selected file for assignment, range
assignment or taking the variable's address, and refuses this variable path
in a graph with a source linkname directive. It emits the ordinary typed
global read; runtime cutsets and exported state are outside this scope.
The verifier checks raw malformed cutsets, a same-spelling local shadow,
and preservation of the actual source backing and spare capacity after
trim. The adapter scans forward, matching decoded Go code
points; preserving a suffix also preserves its offset backing and capacity.
Stock Go's historical nil result on empty/all-trimmed input is different
from `TrimRightFunc` and kept. Neither adapter registers its first input as
a contents-only read or silently copies slice data.

Run `./scripts/verify/verify-native-byte-trim.sh COMPILER NEW_OUTPUT` using pinned Go 1.26.3
and Rust 1.93.1 on Linux/amd64. The paired command oracle verifies callback
order and stop, width of valid and malformed RuneError, nil/empty results,
live views and cap against Go. The separate mutable runtime test is not
front-end admission of source closures; it verifies the borrow boundary
and fresh width, first with the Go standard library and then through the
actual generated Rust adapter. A callback-condition mutant must change the
observable result. Unsafe scope variants refuse before creating output.

Pinned unmodified `mime/quotedprintable` exercises these operations in
`reader.go` at lines 94 and 96. The verifier records the original Go test
run and current compiler probes separately, without claiming full Rust
production or original Rust tests unless independently qualified.
