# Rusty Gopher

Rusty Gopher is a deterministic Go-to-Rust transpiler. It type-checks Go
input and generates a native Rust crate, one Rust file per selected Go
source file. The generated Rust does not call back into Go.

**Start with [the runnable example](START-HERE.md) or the [feature map](FEATURES.md).**
The checked-in Rust covers TreeDB's strict JSON validator and MVCC key codec,
plus the Go x/text tag index and compact string-set builder. The MVCC codec's
upstream Go tests are not yet translated; its independent Rust parity replay
compares with stock Go. Those are distinct checks.

This is an executable source-to-source compiler for an explicit Go subset, not
a manual port or an inventory-only tool. The compiler itself is Go and uses
`go list`, `go/parser`, and `go/types` as its frontend. The generated Cargo
project uses only Rust standard library code and does not link or invoke Go.

~~~sh
go build -buildvcs=false -o /tmp/go2rust .
/tmp/go2rust translate --source /path/to/go-module --out /path/to/new-output
cargo test --locked --offline --manifest-path /path/to/new-output/Cargo.toml
cargo run --locked --offline --manifest-path /path/to/new-output/Cargo.toml
bash verify.sh
~~~

Use a trusted Go source checkout and warmed Go modules. The compiler uses the
selected Go build on amd64 (64-bit machine integers). It maps each selected Go
file to `src/ported/<same path>.rs`, keeps Go internal test files separate,
hashes each original input in `go2rust-manifest.json`, and emits Cargo/module
wiring. Inactive Go build files, if reported by Go, appear in `not_selected`.
One main package or a library-only workspace can be emitted. Currently
qualification is on multi-package modules with one CLI.

### Rust cleanup runs automatically
The default `--postprocess fix` formats the generated crate with rustfmt
(Rust 2021), applies rustc's automatic suggestions using `cargo fix`, formats
again, then checks formatting and type-checks all targets (including tests).
`--postprocess check` formats and reports compiler lints without applying
fixes; `fmt` only formats and verifies formatting; `none` emits raw Rust
and does not invoke Cargo or rustfmt. Rust 1.93.1 and rustfmt 1.8.0 were tested.
No Clippy component is required, and compiler linting is not Clippy.

Tools operate on a private copy of generated Rust. Cargo targets are kept
outside the output. Failing stages, unexpected files, or changes to the
Go-to-Rust mapping and Cargo manifest prevent publication. Successful
processed builds include `go2rust-postprocess.json` with tool versions,
files changed by the fixer, and remaining compiler warnings. Formatting
and automatic fixes are not themselves evidence of behavioral parity.
Translation type-checks generated tests but does not execute arbitrary
user programs; `verify.sh` runs and compares trusted fixture programs and
tests before and after cleanup. `verify-postprocess.sh` injects failures
and unexpected mutations through the same CLI.

**Executed scope:** scalar booleans and signed/unsigned integer widths,
supported byte-preserving Go strings, ordinary functions and locals, numeric constants,
explicit scalar conversions, local package imports, simple if/for control flow,
short circuit, integer wrapping including the signed minimum divided by -1,
a named value-only structs with nested fields, zero values, keyed or positional
literals, field updates and Go value-copy semantics, unnamed multiple returns
and tuple forwarding, grouped local declarations, and parallel assignment
(including repeated and blank destinations) to locals or direct value fields,
a narrow native
`fmt.Println`, and internal `TestX(*testing.T)` using Fatal.
Ordinary successful writes to stdout, not Go's full formatting or panic
semantics, are qualified. Global state, maps, pointers, named results and naked returns, embedded/tagged fields, methods,
interfaces, goroutines, most standard-library calls, external tests, cgo,
and assembly are not covered. Unsupported syntax is rejected before an
output workspace is published. Go frontend failures are reported separately
and might have package diagnostics rather than one source position.

**Fixed arrays and shifts:** Unnamed fixed arrays of supported scalar types
(including strings) have zero values, positional, keyed and inferred-length
literals, pass/return by value, equality, indexed reads/simple writes, and
len/cap. Array slicing, range, fields and nested arrays are not admitted.
Integer shifts preserve typed widths, overflow and sign extension; oversized
counts do not wrap, and negative runtime counts fail. Go and Rust panic
messages and exit codes are not normalized.

**Slice subset:** Scalar and supported UTF-8 string slices use a native Rust
shared backing store with a copied length/capacity header. This preserves
Go's aliasing on assignment, function calls, and two- or three-index reslices.
Supported: nil vs non-nil empty, unkeyed literals, make, len/cap, bounds-checked
reads/writes, and overlapping copy in either direction. By default append is unsupported; see the explicit profile below. Other omissions: slice fields, named or
nested slice types, keyed literals, indexed compound/multiple assignment,
and string-to-byte-slice copy. Successful behavior is compared; Rust panic
text and Go panic/recover are not claimed equivalent.

**Append, opt in:** Pass `--append-profile go1.26.3-linux-amd64-v1-heap`
to translate fixed-arity and same-type slice spread append for supported
primitive slices. Build the Go oracle with
`-gcflags=all=-d=variablemakethreshold=0` (disables Go's speculative
stack-buffer path). The translator checks version/GOOS/GOARCH/GOAMD64, empty
GOEXPERIMENT and GOFLAGS, and hashes the selected toolchain sources for
this profile. The generated project records the oracle flag and source
hashes. It preserves nilness for empty appends, reuses shared backing when
capacity suffices, and detaches on growth. Capacity parity is only claimed
for the tested compiler/profile and successful allocations, not for
arbitrary stock Go builds, other tools or platforms. For example, a local nil
`[]int` appended with one value returned capacity 4 in the normal Go build
and 1 with this exact heap profile; for a local nil `[]byte` it was 32 versus 8. `append([]byte,
string...)` and named/nested slices are unsupported.

**Range:** Supported over typed integers (or integer literals), supported
byte-preserving Go strings (UTF-8 byte offsets and Unicode code points), and the above
primitive slices. Slice range captures the header/length once while reading
each element at the start of its iteration, so writes through another view
affect later elements. Supports no binding, blank bindings, fresh bindings,
and assignment to existing local identifiers. Range over maps, arrays,
iterators, channels, or with labeled branches is not supported.

The fixtures and files under `generated/` are included. The Rust examples
are emissions, not hand-written replacements. The replay translates and
relocates the outputs, verifies reproducibility and input digests, compares
eleven unrelated original programs plus a renamed/changed one against generated
Rust in debug and release, requires all named Rust tests, and proves changes
to nine Go assertions fail the generated tests. Negative fixtures check unsupported
syntax and unchanged pre-existing output. The runtime is run without Go in
PATH. This is not a full-language or TreeDB transpilation claim.

## Basic Go errors

The predeclared Go error type is supported for local variables and function
parameters/results on this slice. Use errors.New, nil checks and the Error()
method. The Rust port keeps all return slots even when an error is present,
and distinguishes nil from errors.New(""). It does not silently turn partial
results into Rust Result. Custom/interface errors, typed nils, wraps, identity
comparisons and error-valued record fields are not supported.

## Direct value-receiver methods

Direct calls like `p.Shift(dx, dy)` on supported named Go value structs
are emitted in the Rust counterpart of the file where the method was
declared. The receiver is passed by value and copied before argument
calls; changes inside the method do not update the caller's value.
Methods work across files and package boundaries, including calls on
unexported value types returned by a public constructor. Neither pointer
receivers nor implicit dereference, promotion, method values, and method
expressions are supported. Concrete methods do not enable interfaces.

### Port one package from an existing module

Use `--package ./path/to/package` with the original module root. The
selector must be a single module-relative directory (or `.`), not a
wildcard or import path. Go reports the package's build and test dependency
graph. The selected package’s own tests are translated; dependency
packages contribute production files only. The manifest lists omitted dependency
tests. Supported files get one Rust counterpart each.
External modules are not silently ported. Unsupported selected code and
dependencies still fail closed. The manifest records source-relative paths
and input hashes. Without this selector, translation still targets `./...`.

For a full-checkout test on the pinned TreeDB source used by this release,
run `./verify-package.sh /path/to/treedb-checkout`. The script compares two
direct translations and runs the untouched Go and Rust tests.

### Translate a named subset of upstream unit test files

With a single selected package, `--tests unit --test-file example_test.go`
(usable more than once) emits the chosen original files only. The compiler
loads and type-checks the original Go package first, then emits the selected
files. The `go2rust-test-files.json` receipt includes selected and omitted
files, source hashes, and registered test/benchmark/fuzz/example names.

This mode does not suppress build errors, unknown TestMain hooks, or
observable initialization in omitted files. References from retained code to
omitted helpers fail rather than silently changing the test. The default
remains `--tests include`; explicitly choosing test files does not establish
coverage of the entire package's tests.
