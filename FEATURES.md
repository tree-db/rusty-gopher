# Go→Rust feature map — released v0.8

**Bottom line:** v0.8 can automatically translate small, multi-package Go programs with real control flow, value records, and shared slice data. It cannot yet translate ordinary Go library code that depends on methods, pointers, `error`, maps, or standard-library APIs. TreeDB is not an end-to-end translation target yet.

This is a map of the released compiler, not a roadmap presented as support. A feature not listed as working is not assumed supported. The scope below is for the selected Go build on amd64; the differential test environment was Linux amd64, Go 1.26.3, and Rust 1.93.1.

| Area | Works now | Where it stops |
|---|---|---|
| Project and build | Go module, local packages/import aliases, one executable with Cargo wiring. Each selected Go source and internal test file gets a generated Rust counterpart with a source hash. Library-only emission exists. | Multiple commands, general external dependencies, cgo/assembly and external test packages. Build-inactive files are tracked when Go reports them; build-matrix parity and library-only targets have not been qualified. |
| Numbers, bool, strings | Signed/unsigned integers through 64 bits, integer conversions and wrapping arithmetic, boolean logic, comparisons, supported UTF-8 string literals/concatenation, byte length and Unicode range. | Floats, complex, uintptr, general compound operators, arbitrary byte strings, string indexing/slicing and byte/rune conversions. Error/panic behavior is not equivalent by default. |
| Functions and assignments | Ordinary functions, cross-file/cross-package calls, unnamed multiple returns, forwarding tuples, scalar and grouped local declarations, parallel assignments to simple targets with preserved RHS evaluation order. | Methods/receivers, closures, generics, general variadics, named results/naked return, package variables/init, local const declarations. No general pointer/indexed parallel assignment. |
| Records | Named value structs, including nested value fields, zero values, keyed/positional literals, simple field reads/writes, copy on assignment and call. Equality of supported fields passed an independent probe. | Pointers, embedded or tagged fields, slice-valued fields, arbitrary named scalar/wrapper types. No guarantee of Go memory layout, Go reflection, or binary compatibility. |
| Collections | Plain scalar/UTF-8 string slices: nil versus empty, literal/make, length/capacity, indexed reads and simple writes, two-/three-index reslicing, and overlapping `copy`. Fixed-arity and slice-spread `append` in the explicit Go 1.26.3 heap profile. Slices share storage correctly; a Rust Vec clone is not substituted for a Go slice assignment. | Default (unprofiled) `append`, maps, named/nested/keyed slices, slice-index compound/multiple assignments, and copy from string to bytes. |
| Control flow | `if/else`, ordinary `for`, local `break/continue`, and `range` over integers, supported strings, and supported slices. Slice range snapshots the header but reads live elements. | `switch`, type switch, select, defer, recover, goto/labeled branches, channels/goroutines, and range over other value types. |
| Library and I/O | Narrow scalar `fmt.Println`; selected language builtins (not a general standard-library translation layer). | Even `fmt.Printf` and `bytes` are not supported yet. No files, networking, synchronization, encoding/decoding, OS or runtime integrations. |
| Tests and cleanup | Same-package `TestX(*testing.T)` using `Fatal`; emits Rust tests. The default pipeline uses rustfmt and rustc lint/fix in staging, records warnings and fixes, and type-checks generated test targets. | General testing APIs such as `t.Run`, `t.Helper`, `t.Parallel`, fuzzing and benchmarks; no Clippy or cross-target cleanup claim. Test execution is an explicit replay, not a side effect of translation. |

**New in v0.8:** Unnamed fixed scalar arrays with value-copy semantics,
keyed literals, indexes, length/capacity, and integer bit shifts (including
oversized counts and signed right shift). Array slicing, range, nested or
struct-field arrays, and general pointers remain unsupported.

## Evidence

- The release replay compared **eight unrelated modules plus a renamed variant** in debug and release, with **17 named translated tests** and **seven deliberately changed assertions** that failed in Go and generated Rust. Output binaries ran without Go on PATH.
- The v0.6 baseline audit added **29 independent, Go-valid microprograms**: five positive matches and 24 explicit rejections, all without publishing a Rust workspace on rejection. `probe-results.json` includes the actual diagnostics; `probe.py` replays them against the released generator. The probe suite uses debug Rust; the broader release replay covers both profiles.
- Measured scope is these fixtures, not a percentage of Go or TreeDB. An official Go program that builds is not automatically a claimed input. Language/toolchain features can interact; a checked row is not proof of every combination.

## What to build next

1. **Byte fundamentals:** fixed byte arrays, byte-string conversions/indexing, bit shifts, and string spread into byte slices. Keep append capacity labeled as profile-specific.
2. **Ordinary library shape:** named types, value/pointer receivers, pointer aliasing, common `(T, error)` patterns, and maps. Multiple return values already work; the `error` interface is the missing half.
3. **Practical packages:** common APIs in `bytes`, `encoding/binary`, and `io` first. Then measure on unmodified packages from multiple projects and rank the actual blockers. Use a real package milestone, not a percentage of syntax recognized.

Run `bash verify.sh` for the full v0.8 qualification; append uses the explicit Go profile documented in README.
