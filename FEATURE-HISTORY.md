# Go→Rust feature map — released v0.8

**Bottom line:** v0.8 can automatically translate small, multi-package Go programs with real control flow, value records, and shared slice data. It cannot yet translate ordinary Go library code that depends on methods, pointers, `error`, maps, or standard-library APIs. TreeDB is not an end-to-end translation target yet.

This is a map of the released compiler, not a roadmap presented as support. A feature not listed as working is not assumed supported. The scope below is for the selected Go build on amd64; the differential test environment was Linux amd64, Go 1.26.3, and Rust 1.93.1.

| Area | Works now | Where it stops |
|---|---|---|
| Project and build | Go module, local packages/import aliases, one executable with Cargo wiring. Each selected Go source and internal test file gets a generated Rust counterpart with a source hash. Library-only emission exists. | Multiple commands, general external dependencies, cgo/assembly and external test packages. Build-inactive files are tracked when Go reports them; build-matrix parity and library-only targets have not been qualified. |
| Numbers, bool, strings | Signed/unsigned integers through 64 bits, integer conversions and wrapping arithmetic, boolean logic, comparisons, byte-preserving Go string literals/concatenation, byte length/indexing/slicing, and Unicode range. | Floats, complex, uintptr, general compound operators, rune conversions and exact heap capacity from string-to-byte conversion. Error/panic behavior is not equivalent by default. |
| Functions and assignments | Ordinary functions, cross-file/cross-package calls, unnamed multiple returns, forwarding tuples, direct methods on named value structs, scalar and grouped local declarations, parallel assignments to simple targets with preserved RHS evaluation order. | Pointer receivers, promoted methods, method values and method expressions, closures, generics, general variadics, named results/naked return, package variables/init, local const declarations. No general pointer/indexed parallel assignment. |
| Records | Named value structs, including nested value fields, zero values, keyed/positional literals, simple field reads/writes, copy on assignment and call. Equality of supported fields passed an independent probe. | Pointers, embedded or tagged fields, slice-valued fields, arbitrary named scalar/wrapper types. No guarantee of Go memory layout, Go reflection, or binary compatibility. |
| Collections | Plain scalar/UTF-8 string slices: nil versus empty, literal/make, length/capacity, indexed reads and simple writes, two-/three-index reslicing, and overlapping `copy`. Fixed-arity and slice-spread `append` in the explicit Go 1.26.3 heap profile. Slices share storage correctly; a Rust Vec clone is not substituted for a Go slice assignment. | Default (unprofiled) `append`, maps, named/nested/keyed slices, slice-index compound/multiple assignments, and copy from string to bytes. |
| Control flow | `if/else`, ordinary `for`, local `break/continue`, and `range` over integers, supported strings, and supported slices, and expressionless switch. Slice range snapshots the header but reads live elements. | Tagged `switch`, fallthrough, type switch, select, defer, recover, goto/labeled branches, channels/goroutines, and range over other value types. |
| Library and I/O | Narrow scalar `fmt.Println`; selected builtins and adapters for bytes.IndexByte, utf8.Valid, json.Valid, and ParseUint at base 16 / width 16. | General `fmt.Printf` and other bytes/json/strconv APIs are not supported. No files, networking, synchronization, encoding/decoding, OS or runtime integrations. |
| Go errors | The predeclared Go error in locals, parameters and ordinary multiple returns; errors.New, nil tests, and Error(). Keeps partial results even on error. | No custom/interface errors, typed nils, error identity comparisons, wrapping, errors.Is/As, error-valued fields, or method values. |
| Tests and cleanup | Same-package `TestX(*testing.T)` using `Fatal` or narrow `Errorf` (one trailing quoted string); emits Rust tests. The default pipeline uses rustfmt and rustc lint/fix in staging, records warnings and fixes, and type-checks generated test targets. | General testing APIs such as `t.Run`, `t.Helper`, `t.Parallel`, fuzzing and benchmarks; no Clippy or cross-target cleanup claim. Test execution is an explicit replay, not a side effect of translation. |

**Added in v0.8:** Unnamed fixed scalar arrays with value-copy semantics,
keyed literals, indexes, length/capacity, and integer bit shifts (including
oversized counts and signed right shift). Array slicing, range, nested or
struct-field arrays, and general pointers remain unsupported.

## Evidence

- The release replay compared **eleven unrelated modules plus a renamed variant** in debug and release, with **22 named translated tests** and **nine deliberately changed assertions** that failed in Go and generated Rust. Output binaries ran without Go on PATH.
- The v0.6 baseline audit added **29 independent, Go-valid microprograms**: five positive matches and 24 explicit rejections, all without publishing a Rust workspace on rejection. The separate v0.6 feature-map bundle includes `probe-results.json` and its replay script. The probe suite uses debug Rust; the broader release replay covers both profiles.
- Measured scope is these fixtures, not a percentage of Go or TreeDB. An official Go program that builds is not automatically a claimed input. Language/toolchain features can interact; a checked row is not proof of every combination.

## What to build next

1. **Byte fundamentals:** arbitrary byte-string conversions/indexing and string spread into byte slices. Keep append capacity labeled as profile-specific.
2. **Ordinary library shape:** named types, pointer receivers, pointer aliasing, and maps. Add custom Go errors and wrapping only when pointer identity and typed-nil semantics can be preserved.
3. **Practical packages:** common APIs in `bytes`, `encoding/binary`, and `io` first. Then measure on unmodified packages from multiple projects and rank the actual blockers. Use a real package milestone, not a percentage of syntax recognized.

Run `bash scripts/verify/verify.sh` for the full v0.11 qualification; append uses the explicit Go profile documented in README.

### v0.12 additions

- Exact module-relative package selection; selected package tests are translated, dependency tests are listed but not run as part of that target.
- Inline predicates in sort.Search, strings.Join, and Big/LittleEndian Uint/PutUint for 16/32/64.
- Named scalar methods retain checked Go dispatch; Rust uses flattened scalar types. Go-specific formatting via named method sets is rejected.
- Named return slots and zero/blank values, without defer.
- Constant read-only package tables: supported scalar slice input to strings.Join and global map-literal range. Global writes, alias escapes, dynamic and mutable maps reject. Map order is unspecified by Go; emitted Rust uses literal order. Generated Rust internals are not a stable ABI.
- Test Errorf supports unadorned d/s/q and literal percent; q admits byte slices.
- Upstream x/text v0.34.0 internal/tag and TreeDB strictjson are separately checked; not a claim about the rest of either module.
