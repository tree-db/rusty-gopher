# Go → Rust transpiler v0.4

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
supported UTF-8 strings, ordinary functions and locals, numeric constants,
explicit scalar conversions, local package imports, simple if/for control flow,
short circuit, integer wrapping including the signed minimum divided by -1,
a named value-only structs with nested fields, zero values, keyed or positional
literals, field updates and Go value-copy semantics, unnamed multiple returns
and tuple forwarding, grouped local declarations, and parallel assignment
(including repeated and blank destinations) to locals or direct value fields,
a narrow native
`fmt.Println`, and internal `TestX(*testing.T)` using Fatal.
Ordinary successful writes to stdout, not Go's full formatting or panic
semantics, are qualified. Indexing, global state, slices, maps, pointers, named results and naked returns, embedded/tagged fields, methods,
interfaces, goroutines, most standard-library calls, external tests, cgo,
and assembly are not covered. Unsupported syntax is rejected before an
output workspace is published. Go frontend failures are reported separately
and might have package diagnostics rather than one source position.

The fixtures and files under `generated/` are included. The Rust examples
are emissions, not hand-written replacements. The replay translates and
relocates the outputs, verifies reproducibility and input digests, compares
four unrelated original programs plus a renamed/changed one against generated
Rust in debug and release, requires all named Rust tests, and proves changes
to three Go assertions fail the generated tests. Negative fixtures check unsupported
syntax and unchanged pre-existing output. The runtime is run without Go in
PATH. This is not a full-language or TreeDB transpilation claim.
