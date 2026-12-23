# Generic typed IR compiler (experimental, issue #802)

The new route is a separate compiler backend, not a collection of package
recognizers. Existing translations remain on the legacy default route.

```sh
go2rust translate --backend typed-ir --source ./my-module --package . \
  --tests omit --out ./new-rust-directory --postprocess none
cd ./new-rust-directory
cargo build --locked --offline
```

Go's package selection, parser, type checker, object identities and source
positions are the front end. The typed intermediate representation has
explicit values, captured places, operations, and control-flow terminators.
A validation pass checks source identity, type/arity of storage and returns,
and dominance of value definitions before Rust emission. The Rust backend
consumes those semantic operations and never invokes the legacy emitter
on refusal.

This route currently owns one canonical local main module. Ordinary source
dependencies outside that module, Go source overlays and alternate module
files explicitly refuse;
canonical stock exports are separate typed API providers.

The shared route now has one typed place/value storage model: actual
Go arrays and records copy values; slice and map descriptors retain
shared backing; pointers carry stable projected-place identity. It
uses actual Go operation types for aggregate construction, map access,
ranges, slice views, copy and comparisons, rather than searching for
specific source spellings. Raw Go strings stay byte-preserving, including
rune range offsets.

Reachable concrete generic instances and closures are discovered from
typed Go objects and actual type arguments. A single callable ABI
represents direct declarations, method values, function expressions
and captures. The common interface carrier retains the nominal dynamic
type and checked declared method set; only demanded concrete method
bodies become adapters. The stock adapter registry initially owns a
limited canonical `fmt`, `errors` and `io` surface. An external import
without an actual covered provider still refuses; no arbitrary standard
library initialization is omitted.

The command entry executes checked package initialization order and
original init functions before main. The first shared memory ABI targets Go linux/amd64 and effective source
language versions Go 1.22 or newer (older per-loop variable identity
requires a separate semantics rule, not a silent modern interpretation). Observable growing-append capacity
requires the explicit existing pinned heap profile:

```sh
go2rust translate --backend typed-ir --source ./my-module --package . \
  --tests omit --append-profile go1.26.3-linux-amd64-v1-heap \
  --out ./new-rust-directory --postprocess none
```

The differential runner accepts the same optional append profile, using
the corresponding actual Go heap-oracle compiler flag. Without it, a
growing append operation is not silently lowered with an approximate
Rust growth rule. Generic library initialization wrappers, translated
tests, embedded data, foreign code, concurrency, range-over-function,
defer/panic/recover, full standard library and full numeric formatting
remain explicit limitations. The current positive qualification scope
is ordinary successful command executions, not arbitrary panics or
allocation failure behavior, nor every possible choice of operand-read order
where the Go specification leaves it unspecified. Map traversal order is not a fixed Go
guarantee; differential programs should avoid depending on one order.

The current sequential runtime uses shared reference-counted Go handles.
Unreachable cyclic object/closure graphs can retain storage: tracing Go GC,
finalizer behavior and memory-pressure parity are not yet implemented. Do
not treat finite command parity as long-running reclamation qualification.
Raw Go byte strings currently copy values through Vec; performance and
immutable shared string storage are separate future optimizations.

Rust emission uses a general CFG dispatcher and a generated concrete
record-layout module. Readable structured reconstruction is a future
backend transformation, not an admission rule.

Generated `go2rust-manifest.json` records each selected physical source hash
and its Rust counterpart. Each source file is rendered separately.
`go2rust-typed-ir.json` records the backend, selected files/functions,
blocks/operations, concrete instance/closure/initializer counts and an
explicit no-legacy-fallback receipt. The generic
differential runner copies all regular module files (excluding VCS
metadata), records paths/hashes in the evidence directory and checks that
same isolated snapshot throughout. CI keeps proof receipts and generated
counterparts, not the copied source directory. Select a module directory
containing the intended replay inputs. It then compares actual Go and Go-free Rust debug/release
stdout, stderr and exit status and checks direct Rust source dependency
receipts. It accepts arbitrary local command module paths, with no
compiler-side fixture matching:

```sh
python3 scripts/verify/verify-typed-ir.py --binary ./go2rust \
  --source ./my-module --package . --evidence ./new-evidence
```
