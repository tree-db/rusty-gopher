# Verified Go-to-Rust port: Go 1.26.3 internal/dag

This archive contains the **full generated Rust code**, the deterministic Go
compiler, and two original production files and two original test files.
The port is a graph parser and graph algorithms (topological ordering,
edge updates, transpose, and transitive reduction), not a Go or Rust
filesystem/network adapter.

| What | Where |
| --- | --- |
| **Generated production Rust** | `generated/dag/src/ported/internal/dag/alg.rs` and `parse.rs` |
| **Generated original tests** | `generated/dag/src/ported/internal/dag/alg_test.rs` and `parse_test.rs` |
| Ready-to-build Rust project | `generated/dag/Cargo.toml`, runtime modules, and package map |
| Original Go inputs | `upstream/go-dag/{alg,alg_test,parse,parse_test}.go` |
| Compiler | Root `go.mod` and `cli.go`; implementation in `internal/compiler` |
| Independent comparative oracle | `oracle/dag-corpus/` |
| Source-hash-to-Rust mapping | `generated/dag/go2rust-manifest.json` |

## Run the Rust without Go

On the tested Linux/amd64 setup, Rust 1.93.1, Cargo, a native linker,
Python 3 and standard shell tools are sufficient. From the archive root:

```sh
bash scripts/verify/replay-dag-native.sh
```

It compiles and executes the archived Rust with Go absent from the build and
run paths. The four original tests must pass in debug and release. The
native driver must reproduce the 597 saved Go observations in each build.
To run just the generated unit tests without leaving a Cargo build cache
inside the archived source directory:

```sh
(
    target=$(mktemp -d)
    trap 'rm -rf -- "$target"' EXIT
    cargo test --offline --locked --manifest-path generated/dag/Cargo.toml \
        --target-dir "$target"
)
```

## Translate and independently check the results again

With Go 1.26.3, Rust 1.93.1 including rustfmt, Cargo, Python 3 and the native
linker on Linux/amd64:

```sh
bash scripts/verify/verify-dag-corpus.sh
GO_DAG_TEST_MODE=omit bash scripts/verify/verify-dag-corpus.sh
```

The main verifier checks all four unedited Go inputs against the stock
toolchain and original file hashes, runs the original Go tests, rebuilds
the compiler, and regenerates and compares the entire Rust source directory twice. A
prior Cargo run may leave a top-level `generated/dag/target/` cache; the
comparison ignores only that ordinary directory, not any source, metadata,
or nested directories. It runs the Go implementation on 129 graph and grammar inputs
against an independent Python graph model, then replays 597 output
observations in each Rust profile. It also checks native detection of a
deliberately broken transpose. The second command exercises the
production-only mode. Tests and comparators run only the documented
subset; this is not a claim that all of Go's language or standard library is
supported.

The original archive used compiler commit `4ebdf1534e7967688e05da4a6fdc09d9924a50bf`
(tree `b4c6be88ca7953340f231ac5cb730cafc079ae10`); the independent corpus came
from `e15591b13a4f092a55ad7a83c963295205c60505`. The compiler input module
for the package run is `example.org/dag-replay`, using profile
`go1.26.3-linux-amd64-v1-heap` and the default Rust postprocessor. The
unchanged upstream Go inputs and licenses are bundled.

The forward integration atop the ASCII85 correctness base
`1c0ed2d53a4ab7d36f22b262d1ed34f786c4a6f5` replays the same four
original tests and independent corpus without changing the generated
DAG files, pinned Go sources, or recorded oracle bytes.

The follow-on integration atop the independently verified ASCII85
scalar-store performance base `e4994ab867d980a9e9e3b72e30b264266be3d7f7`
also preserves those bytes. The scalar-store and named-array return
replays continue to pass on that order of commits.

## Check the deep native traversal

`bash scripts/verify/verify-recursive-range.sh` translates the same four unchanged Go files,
then adds separate Go and Rust drivers. Under an 8 MiB native stack limit,
the translated `Topo` returns the same complete order as Go for a 50,000-node
chain and a branching graph with shared descendants. Both Rust debug and
release must match all 50,008 observations. The compiler recognizes the call's
typed slice-range shape, not the package or algorithm name. Only suspended
parents use heap frames; reading the next range element is delayed until the
previous child returns. The heap lowering changes the archived `alg.rs`.
Separately, terminal typed-panic diagnostics update `go_typed_panic.rs` and
the two generated test roots, `alg_test.rs` and `parse_test.rs`. The pinned Go
inputs and saved corpus are unchanged. This does not qualify other recursive
forms at depth.

## Check shared string views

When the typed Go output uses string-scan adapters, the generated string
runtime keeps an immutable reference-counted byte backing and byte bounds.
DAG's tokenizer can advance a suffix without allocating or copying that
suffix at every byte. This is a general string-runtime selection, not a
DAG-specific lowering. Only the archived `src/go_string.rs` changes here.

`bash oracle/shared-string-views/verify.sh` checks subview-relative offsets,
bounds, raw UTF-8 fragments, empty views, copy-on-write concatenation,
mutable-byte conversions, and compatibility with the admitted Builder and
Repeat adapters. A small surviving view can retain the original allocation,
as in Go. See `benchmarks/dag-whitespace/` for the scoped scaling replay.

## Shared string-index adapter refresh

The long multi-byte `strings.Index` optimization changes the emitted adapter
in `generated/dag/src/go_std.rs`; DAG's newline needle remains on the existing
single-byte path. The rest of the generated DAG crate, pinned Go inputs,
and recorded oracle are unchanged. The checked-in Go-Glob crate is the only
other current whole-tree golden that emits this adapter. The String Functions
verifier translates the pinned lesson afresh rather than comparing archived
source bytes. Its historical `go_std.rs` checksum was already stale on the
base tree and is not rewritten here.

The compiler used to regenerate this one file was
`8f07122265b947f8348fd166fe782ca38ebc7087cf1c49a280415644faa62fc0`
(SHA-256, Go 1.26.3, compiler inputs at `772048a58d633c5083a4aa22c2e88458530fb70f`,
Rust 1.93.1 and rustfmt 1.8.0). Both include and omit DAG corpus modes
reproduced 597 Go observations per Rust profile on 129 inputs and detected the
deliberate transpose mutation. Include mode also passed all four original
tests in Go and both Rust profiles, and compared the entire fresh crate
byte-for-byte with the updated golden. This replay reused the sealed
compiler binary rather than rebuilding it.
