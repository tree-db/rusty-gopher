# Full stock Go math/bits production in native Rust

Rusty Gopher translates all three production files and all 49 functions selected
by Go 1.26.3 for `math/bits` on Linux amd64 v1. The arithmetic algorithms and
tables are [emitted from the original Go source](../../generated/go-stock-math-bits/src/ported/math/bits/bits.rs),
not replaced by handwritten Rust algorithms. The per-file manifest records the
original bytes, and [a separate receipt](../../generated/go-stock-math-bits/go2rust-stock-arithmetic.json)
pins the Go runtime files that specify the two error values.

## The small runtime boundary

The stock `bits_errors.go` file declares two Go linker aliases. Within this
exact typed package, Rusty Gopher recognizes only their builtin `panic` uses
and emits a native `ArithmeticPanic` payload. Explicit overflow and zero
branches remain in their original functions. Dynamic integer division and
remainder in this stock body use the same typed zero payload after evaluating
their operands. This matters: `Div32` on zero and both remainder paths can
trigger the ordinary integer zero trap, not just a Go source `panic` call.

A pure native Rust caller can catch and distinguish `DivideByZero` and
`Overflow`, inspect the exact Go type name `runtime.errorString` and message,
and see the original argument evaluation and unwind boundary. Payloads are
silent until the caller handles them. The same message in an unrelated
string panic is not a runtime arithmetic error. Rust's unwind target is
required. This is not arbitrary `go:linkname`, a new Go-side `recover` subset,
or byte-for-byte top-level crash formatting and exit status.

## What was run

    ./scripts/verify/verify-stock-math-bits.sh

In each offline native Rust profile, 52,173 public caller records matched actual
stock Go and independent Python arithmetic. The tape exercises every emitted
public function, including 384 divide-by-zero and 2,458 quotient-overflow cases
and both successful and unwinding caller traces. Three additional native Rust
integration tests catch the payload, distinguish it from a same-string foreign
panic, and check the unreassigned result on unwind. Replacing one overflow
with divide-by-zero fails these tests. A lookalike Go module, altered pinned
runtime file, wrong profile, and Rust abort mode all refuse.

## One original Example file runs, not yet the whole test suite

All 62 original top-level roots (26 unit tests and 36 stdout examples)
pass in Go with the real mixed graph and untouched files. In a separate
explicit verification selection, Rusty Gopher now runs all 28 originals
from [`example_test.go`](../../generated/go-stock-math-bits-examples/src/ported/math/bits/example_test.rs).
The verifier selects that entire unchanged file in a private scratch
GOROOT, retaining the original production files and `export_test.go`; it
does not select `bits_test.go` or `example_math_test.go`. Debug and
release Rust run those real 28 examples out of the original 62, using
their original Go Output comments, without Go on the execution path.

    ./scripts/verify/verify-rebuilt-fmt.sh

Go rebuilds `fmt` in this mixed profile because
`fmt → math → math/bits [math/bits.test]`. The compiler checks the exact
dependency edges and active source files, pins the original compile-time
test export and the full stock fmt source closure (including transitive
writers and assembler headers, CGO off), and supplies that specific Go export
archive to just this external source's checker. Native output runs an
adapter, not a second copy of fmt or the Go runtime. This boundary covers
direct ordered Example statements for one built-in scalar `fmt.Println`,
or constant-format `fmt.Printf` on the existing limited `%b`/`%d`
integer path. A signed binary-format argument must be a nonnegative
constant; the verifier checks the visible mismatch for a Go negative.
Escaping results, unsupported formats, modified stock sources, and
other rebuilt direct imports still fail closed. An altered `os.File.Write`
with unchanged Go list topology changes the actual Go transcript in the
verifier; the compiler rejects the altered stock source closure.

## Rebuilt runtime and testing imports reach source checking

The full selection previously stopped at `runtime [math/bits.test]`.
The checked stock augmentation now also admits the external owner's
actual `runtime` and `testing` exports for type checking. It verifies
the active source closure, requires each dependency that reaches the
augmented library to use its rebuilt variant, and checks the Go build ID
in each imported archive's package definition. A second listing uses
the selected SDK directly, a fresh private build cache and no external
cache helper. Both package definitions must match that build byte for
byte. The importer retains only the privately built definitions, then
the compiler removes the temporary cache. This costs one cold build
for a selection that needs the verified rebuilt exports. The owner sees the
named `runtime.Error` interface from that rebuilt export. The boundary
requires the pinned Linux amd64 v1 stock inputs, CGO off, and empty
effective `GOFLAGS` so source overlays cannot change those inputs.

    python3 -IB scripts/verify/verify-rebuilt-runtime-testing.py "$compiler"

The verifier uses the unmodified stock files, then checks refusal for
ordinary or missing exports, a missing build ID, an altered active
dependency edge and a comment added to testing.go in a private SDK copy.
The independent `verify-rebuilt-fmt.sh` continues to
check its 28 original Examples and formatter refusal cases.

## Seeded fixed tables reach Rust import checking

The full mixed selection previously stopped at the initializer at
`math/bits/bits_test.go:1317:1`. The compiler now checks the private
fixed array and its anonymous record alias, a constant seed for index
zero, and a counted loop that fills every field of each remaining row.
It evaluates only local integer operations with Go widths and shift
semantics. Every inner loop must terminate on every input row within
128 iterations. The translation caps the table at 4,096 rows,
64 KiB of inline storage, 1 MiB of emitted table source, and
1,048,576 evaluation operations.

Before materializing the immutable Rust array, the compiler rules out
early observations, aliases to the storage, and mutations outside the
certified initializer. Only post-init indexed scalar field reads and
builtin `len` may use the table. An independent external test exercises
all 51 fields of its 17 rows in native Go and Go-free debug and release
Rust, including narrow integer overflow and wide signed right shifts.

    bash scripts/verify/verify-external-fixed-table-init.sh "$compiler"

The fixed-table change moved the first refusal to
`unsupported import runtime` at `math/bits/bits_test.go:9:2`.

## External arithmetic tests can recover and assert runtime.Error

The checked external `unit-examples` path plans the six original
arithmetic tests' first-statement defer, direct `recover`, nil check,
and comma-ok assertion of the rebuilt runtime's named `Error`.
It checks every use of that runtime import and uses the original
comparison and diagnostics. The two stock arithmetic payloads
carry their exact Go messages. An ordinary string panic with identical
text reaches the assertion with `ok == false`. Calling `Error` on
the resulting nil interface fails, and a foreign native unwind
escapes with its original payload.

Each emitted arithmetic test hashes the bytes used by the parser, including
examples outside the recovery proof. Immediately before publication, the
compiler rechecks the recovery observers, their referenced declarations,
the arithmetic implementation, the certified runtime and testing source
roster (including assembly headers), and the separate test export. This
reuses the selected source list and leaves the frozen export archives alone.

    python3 -IB scripts/verify/verify-external-runtime-error.py "$compiler"

This verifier runs an independent external fixture using actual stock
zero and overflow operations, successful division, a string panic,
and an import alias. Its five roots match native Go in both Go-free
Rust profiles. It also checks the observable failure diagnostics,
payload identity and atomic refusal of mixed or unproved uses.

This recovery support moved the first refusal to `unsupported import
unsafe` at `math/bits/bits_test.go:11:2`.

## External units can use the checked uint Sizeof constant

`TestUintSize` uses `unsafe.Sizeof` on a local `uint` at line 16. On
the pinned Linux amd64 v1 heap profile, the compiler now verifies the
builtin identity and compares its checked `uintptr` constant with the
pinned layout for both types. Every use of the same import binding must
belong to a retained external unit root. The ordinary constant emitter
leaves the operand unevaluated. A private direct `uint` alias can
disappear when all of its checked uses occur inside those operands.
The compiler rechecks the captured original test bytes before publishing.

    python3 -IB scripts/verify/verify-external-unit-sizeof.py "$compiler"

The verifier compares three independent roots in native Go and Go-free
debug and release Rust. It checks the failure diagnostic from an incorrect
width calculation, proves a panicking operand stays unevaluated, and
checks atomic refusal for out-of-scope alias uses, pointer operations,
mixed builtins, unselected roots, nonconstant layouts and the wrong
target.

Layout support moved the first refusal to the function parameter of the
local `TestAddSubUint` helper at `math/bits/bits_test.go:716:10`.

## External arithmetic tests can call checked local function parameters

A synchronous local test helper can take a function with two or three
inputs and two results of one built-in unsigned type (`uint`, `uint32`, or
`uint64`). The checked source must show one immediate call through
the parameter as the helper's first tuple assignment. Each argument
at a helper call must be an authenticated direct function or a
noncapturing literal that forwards its typed parameters to one such
function. The helper may capture its root's testing handle, including
for ordinary error reporting. The compiler rejects other captures,
escaping or mutated bindings, asynchronous helper calls, and
unproved function arguments. A true Go alias in a proved signature
uses the same representation as its target. A defined word type remains
outside this rule. The compiler retains parser bytes for the helper,
arguments, target, signature aliases and referenced package declarations,
including called bodies and typed initializers. It checks these files
again before publication. An unrelated file that exceeds the capture
limit can stay outside the proof.

    python3 -IB scripts/verify/verify-external-unit-callable.py "$compiler"

The verifier runs independent roots in native Go and Go-free debug and
release Rust. Three-input cases compare stock carry and borrow. Two-input
cases cover stock `Mul64` and asymmetric pairs at each supported width.
They check direct calls, reversed arguments, noncapturing forwarding
literals, left-to-right evaluation, a single invocation, and both result
positions. Incorrect expected tuples and injected argument swaps fail
through the ordinary test reporter.

## External overflow tests can observe a panic in a synchronous callback

The two original overflow units each iterate over an immutable local table
of noncapturing unsigned function literals. Their helper takes a `func()`
and calls it once after directly deferring a `recover() == nil` check. The
compiler ties the helper, table, and current operation to the original
checked bindings. Each callback runs in the current iteration and uses the
ordinary emitter for argument evaluation and for the selected test's
failure report.

The catch recognizes the Go builtin-string and stock arithmetic payload
types. On normal return the original deferred guard reports the missing
panic. Other unwinds resume with the original payload. The checked callback
boundary excludes test termination, escaped or mutated callable bindings,
and unrelated defer. In Go, test termination runs deferred functions with a
nil recover value, which would require a separate Goexit proof.

    python3 -IB scripts/verify/verify-external-unit-panic.py "$compiler"

The independent fixture checks callback and argument order, normal row
values, both Go panic families, a missing panic, and unrecognized Rust
unwinds. Before two-input callbacks, the unfiltered stock selection
refused at `math/bits/bits_test.go:934:13` in `TestMulDiv` with
`non-scalar or named type: func(x uint, y uint) (hi uint, lo uint)`.

    python3 -IB scripts/verify/verify-rebuilt-runtime-testing.py "$compiler"

The original stock selection now passes all 62 roots in native Go and in
Go-free debug and release Rust. The verifier compares every root's name
and pass status for 26 units and 36 examples, including `TestMulDiv`,
`TestMulDiv32`, and `TestMulDiv64`. Each runtime checks the examples' output
against their original Go `Output` comments. With `--tests include`,
explicit benchmark replay for `BenchmarkLeadingZeros` remains the first
refusal. Fixed-27 eligibility is tracked separately in #2322.
