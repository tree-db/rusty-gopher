# Go → Rust feature map (v0.14)

The compiler reads Go, type-checks it, and deterministically emits Rust. It
has no model dependency at generation time. This is a subset, not a claim
about arbitrary Go programs. Rejected translations leave no partial output.
Qualified runtime: Linux amd64, Go 1.26.3, Rust 1.93.1; output crates run without Go.

| Area | Supported and tested | Not supported or not validated |
|---|---|---|
| Input and layout | Local module and package closure, one input Go file to one Rust file, Cargo wiring, file hash manifest. Exact package selection from full checkouts. | Arbitrary module dependencies, external tests, build matrix/cgo/assembly, multiple commands in one Cargo project. Selected-package mode emits selected tests, not dependency tests. |
| Values | Integers including typed fixed-width signed/unsigned negation, bool, byte strings, fixed scalar arrays, named primitive types and methods, value structs, default zeros. | Float/complex, most interfaces, reflection, layout compatibility, general named slice conversions, arrays as fields. |
| Functions | Direct calls/methods, methods on supported struct pointers, tuple/partial results, named and blank result slots, direct scalar variadic calls with preserved spread aliasing. | Generics, arbitrary method expressions/values, interface dispatch, general boxed closures, tuple-fed varargs, defer/recover. |
| Pointers | Shared slots for admitted address-taken scalar locals/ordinary function parameters, struct or named slice locals; `&T{…}`, `new(T)`, explicit dereference copy, direct/nested fields and guarded local pointer receiver promotion, nil tests. | Pointer-valued fields, arbitrary address-of field/index, arbitrary pointer arithmetic, nonnil aggregate pointer equality, address-taken loop/result slots and unmodeled parameters, ambiguous read/side-effect mixes. |
| Closures | Fixed-parameter, no-result local closures used only via direct calls; capture bindings may not be reassigned. Inline `sort.Search` predicate has separate restricted support. | Escaping/general closures, captured binding updates, nested local closures. |
| Slices | Nil/empty, shared backing, literal/make, indexed read/write, reslice/copy, nested unnamed slices, and [checked scalar compound updates](docs/qualification/SLICE-COMPOUND.md). Scalar `append` and `slices.Grow` under the explicit Go 1.26.3 heap profile; [private contents-only byte appends](docs/qualification/PRIVATE-BYTE-APPEND.md) in default mode. | General unprofiled append or capacity parity; arbitrary append of nested slices; compound operands without a sequencing proof and some parallel writes. |
| Maps | Scalar keys and scalar or exact unnamed `struct{}` values in flat maps; two unnamed nested layers with scalar leaves. Defined package-scope scalar maps support value methods and checked same-shape casts. Constant literals, make, len, nil, comma-ok, checked assignment order, delete/clear; assignment aliases backing and scoped `maps.Clone` copies the container. Supported local ranges use canonical initial key order and live values; static global map literals retain source order. | Stock Go randomized iteration order, pointer, record or interface keys, pointer/interface/nonempty or nominal record values, deep or unsupported map shapes, named package globals, nonconstant literals, compound/parallel writes, ambiguous order. |
| Package data | Constant-initialized readonly scalars and flat tables used through admitted operations such as strings.Join and static map range. | Mutable globals, alias escape, dynamic init and init functions. [Exported codec pointer audit](docs/qualification/POINTER-GLOBALS-AUDIT.md). Rust internals are not a stable API. |
| Flow | If/else, basic for/range, switch without tag, lexical loop control (including labels directly on for/range), primitive string panic. | Switch tags in the base subset, select, go/channels, goto, labels on non-loop statements, and deferred work. |
| Library | Narrow fmt.Println, errors.New and string/nil error semantics, UTF-8/JSON v1 validation, byte search, ParseUint 16/16, Big/LittleEndian 16/32/64, strings.Join, sort.Search. | General stdlib, I/O, sync/concurrency, custom errors, error identity, Go fmt method dispatch. |
| Tests and cleanup | Direct same-package unit tests, Fatal, limited Errorf, opt-in fixed-count benchmark workloads, rustfmt and rustc safe fix. | Fuzzing, timed/calibrated benchmarks, general testing API, general outer-package tests, recovered panic equivalence, perf parity. |

## Real package receipts

- [Figure1 interval maps](docs/qualification/GO-FIGURE1-NAMED-MAP-REPLAY.md): unchanged production with named-map value methods; 17,524 Go/Rust state observations per native profile. The four original Go tests pass in Go only.

- [Natural-sort v1.0.0](docs/qualification/GO-NATURAL-V100-REPLAY.md): the complete original Go tree translates with exact decimal `ParseUint(10,64)` and copied constant string test rows. Both untouched units and the stdout Example pass in Go-free Rust debug/release; 17,506 independent comparisons per profile.

- [Buffered ReaderAt](docs/qualification/GO-BUF-READERAT-REPLAY.md): exact constructor-owned `io.ReaderAt` fields reuse the native reader handle. All three untouched originals and the external stdout Example pass in Rust debug/release across two declared selections; 8,192 state transitions per Rust profile.

- TreeDB `internal/strictjson` at `ef5b689e…`: both source files unchanged; original Go test and generated Rust debug/release tests, 9,050 independent comparisons.
- `golang.org/x/text@v0.34.0/internal/tag`: both files unchanged; both tests pass in Go and Rust debug/release; 66,818 independent comparisons.
- `golang.org/x/text@v0.34.0/internal/stringset`: both files unchanged; original test passes in Go and Rust debug/release; 4,354 independent observations. Duplicate-check mutation fails. Go oracle uses explicit heap profile compiler flags.

- [LTTB time-series downsampling](docs/qualification/GO-LTTB-REPLAY.md): the complete original tree at cf56b75, with all original units (one) passing in native Rust. The sole benchmark has a manifest exclusion. Adds typed flat-record slice equality and bare test diagnostics.
- [Private rune views](docs/qualification/PRIVATE-RUNE-VIEWS.md): proved trims of local string-to-rune slice headers admit the unchanged agnivade/levenshtein v1.2.0 production algorithm. 4,096 native parity cases/profile; original current tests are qualified separately below.

- [Benchmark-only imports](docs/qualification/BENCHMARK-ONLY-IMPORTS.md): typed exclusion of original benchmark-only init-free package bindings, with exact Go archive and source receipts. Both original agnivade/levenshtein v1.2.0 unit roots now pass in native Rust under documented offline module wiring.

Run the per-package verification scripts for receipts, not just cargo check.

- [Native UTF-8 rune codecs](docs/qualification/UTF8-RUNE-CODEC.md): the typed reverse string/slice decoders reuse Go-compatible raw Rust decoding and `EncodeRune` uses Rust scalar encoding with checked writes through a live byte slice. No full standard-library port.
- [Stock Go UTF-8 stdout examples](docs/qualification/STOCK-UTF8-EXAMPLES-REPLAY.md): all 16 original examples run in Go-free native Rust. Scoped builtin rune and byte-list formatting includes exact indexed argument reuse; the original unit/benchmark file is not a native input.

See FEATURE-HISTORY.md for earlier versions.

- [Transparent plain record aliases](docs/qualification/PLAIN-TYPE-ALIAS-REPLAY.md): preserve the canonical type and method/slot identity across selected packages, without a new Rust struct. The unchanged Go issue #26390 regression builds after translation; native differential units exercise value and pointer behavior. The actual TreeDB page aliases clear, but the page package still has other blockers.

## v0.14 verification additions

- Scalar tagged switches, compile-time local constants, and increment/decrement of admitted integer local array/slice elements.
- Lexically scoped `break Label` and `continue Label` can target an
  enclosing `for` or `range` loop across nested statements. Continue on a
  three-clause `for` runs its post step before testing the condition again;
  a labeled break skips that post. [Loop-label replay](scripts/verify/verify-loop-labels.sh)
  also checks nil/range behavior and keeps `goto` and non-loop labels outside
  the subset.
- Local array slice views share backing with original storage. Whole-array rebind of a viewed array is rejected. Constant global array views are allowed only when consumed without mutation or alias escape.
- Supported error identity uses allocation identity, not equal text. Read-only constant-message sentinel errors and error-valued records are admitted. Record equality with embedded errors is not lowered.
- [Single-cause error wrapping](docs/qualification/WRAPPED-ERRORS.md) supports bare `%w` in a direct, constant `fmt.Errorf` with one builtin `error` operand, plus checked `errors.Is` / `errors.Unwrap`. It preserves the original cause, allocation identity, and raw message bytes. Multi-cause wrapping, dynamic formats, custom dispatch, and legacy adapters that flatten Go error chains stay out of scope.
- TreeDB MVCC: complete unchanged production codec at pinned ef5b689e, native Rust debug/release, 53,096 matching independent output records. Explicitly omitted Go test/benchmark/fuzz files from Rust generation; Go still runs them. Default remains to translate tests and fail closed.

### Go coverage buffer replay

- The Go 1.26.3 coverage slicewriter's two original files are pinned and archived unchanged. Both are translated to Rust; the native Rust executable runs the original translated test.
- Direct, nonescaping local test helpers may forward a tracked `*testing.T`. `Helper` has no stack-reporting effect on Rust; supported `Fatalf` records its message and aborts that test. This does not supply Go's runtime `testing` package or parallel test execution. The synchronous `Run` subset is described below.
- Constant-format `fmt.Errorf` supports `%d`, `%s`, `%q`, `%t`, `%%`, bare `%#U` for exact builtin integers other than `uintptr`, bounded literal-precision binary64 `%f`, and `%v` on admitted error values. It creates a fresh error; wraps and format directives outside that subset reject.
- Slice allocation with dynamic length/capacity evaluates both operands before applying checks. Host memory exhaustion and panic text are outside parity.

### Go buffered editor replay

- The Go 1.26.3 `cmd/internal/edit` production file and its original test translate file-for-file. The archived crate runs `TestEdit` without Go.
- Local package-level named slices can have direct value methods; slices of named records may contain plain scalar/string fields. Loading a record copies its value; assigning a slice copies its view and shares the backing store. Record append uses the pinned Go amd64 heap profile and Go record size, not Rust size.
- Indexed parallel assignment is limited to a single plain local slice base, without mixed targets or captured header rebinding. Indices and values are evaluated before staged stores; each store performs its bounds check in left-to-right order. The sibling read/call guard still rejects ambiguous alias ordering. Both single and parallel slice stores reject a potentially trapping target expression mixed with a call (for example, `q[1/z]=mark()`). Parallel stores also reject calls mixed with potentially trapping RHS operands; the pinned Go compiler can run those calls before the trap.
- [Slice `clear`](docs/qualification/SLICE-CLEAR.md) resets only the live window of an already-lowered slice, with existing aliases, length, capacity, and nilness intact. This does not add new pointer-valued slice elements or permit mutation of read-only global tables.
- `sort.Stable` accepts only a concrete named slice with direct value methods matching `Len`, `Less`, and `Swap`. The adapter pins Go 1.26.3's insertion sort and symmetric merge, including callback order, not merely the final permutation. General interface values, promoted methods, and pointer adapters are not supported.
- `sort.Sort` and `sort.IsSorted` also accept direct methods on concrete named slices, with `Len` proven to return the real slice length. The Rust adapter preserves the pinned Go 1.26.3 indexed callback order and shared backing. [Exact semver replay](docs/qualification/GO-SORT-INTERFACE-REPLAY.md): nine original Go units pass in Go and eight selected originals pass in native Rust; the default full native selection still refuses the original process-global `rand.Shuffle` test.
- `append([]byte, string...)` preserves raw string bytes. `fmt.Sprintf` accepts the same constant-format subset as the error printer; arbitrary directives, general runtime Stringer dispatch, and exact panic rendering stay outside the claim.

### Integer min and max

- The predeclared runtime `min` and `max` accept exact builtin signed and unsigned integers at their checked Go width. Each operand is evaluated once; pure comparisons run without an array allocation, arithmetic overflow, or type conversion. Conflicting sibling calls and traps reject. Go-checked constant expressions retain existing folding. Runtime floating-point (including NaNs and signed zero), string, `uintptr`, defined integer types, and unresolved type parameters remain outside this subset. [Replay](scripts/verify/verify-integer-extrema.sh) covers all ten supported integer types, explicit grouping, call ordering, and refusal cases.
- An opaque, direct `math/bits.TrailingZeros8(uint8) int` call emits the native Rust byte primitive (zero returns eight). Only a typed constant or a plain integer binding, optionally narrowed to a byte, is exempt from sibling call/storage guards. Arguments are evaluated once; argument calls and possible traps are retained. Observable unqualified conversion capacity is rejected. [Replay](scripts/verify/verify-native-trailing-zeros8.sh) covers all 256 inputs and the indexed mask shape that exposed the missing primitive in TreeDB. This is not a complete TreeDB RaBitQ port.

### Binary64 and external Go tests

- Binary64 supports literals, basic arithmetic, comparisons, local scalar compound assignments, and the pinned `math.Floor`, `math.Abs`, `math.Inf`, `math.Min`, `math.Max`, `math.Hypot` and `math.Sqrt` adapters. Direct typed `math.IsNaN` and `math.IsInf` calls use [native binary64 classification](scripts/verify/verify-float-predicates.sh), including all three Go sign classes (either infinity for zero, positive only for any positive sign, and negative only for any negative sign). The profile is Go 1.26.3 Linux/amd64 v1 and normal Rust builds for x86_64 Linux. If only tests or their exclusive dependencies use binary64, the target restriction applies only under Rust’s `cfg(test)` and the profile receipt records `test_only`. Constants use Go-rounded bit patterns; runtime signed zeros are retained. The replay compares NaNs by classification, not payload. Float32, unlisted dynamic float/integer casts, float map keys and float formatting beyond the fixed decimal subset are not lowered. Test-only numeric `%v` prints diagnostic values without promising byte-identical Go wording.
- Unnamed records of plain scalar/string fields work as values and slice elements. Helpers are generated once per Go structural identity. Conversions and implicit assignments between distinct named and unnamed records reject rather than pretend the Rust types are interchangeable.
- With an explicit library `--package` and all tests included, an unmodified external `package name_test` loads as Go's actual external package. [Checked mixed tests](docs/qualification/MIXED-TEST-GRAPH.md) can include the same package's internal tests when the Go tool identifies exactly the ordinary library, its file-for-file augmentation, and the external package's direct remap to that augmentation. Internal/external tests and their exclusive dependencies are absent from a default Rust build. Reachable rebuilt dependency variants, arbitrary remaps and external harness/init are still rejected. Physical file names determine output paths even in source with `//line` directives.
- [External ordered examples](docs/qualification/EXTERNAL-EXAMPLES-REPLAY.md) reuse the native stdout test harness and the same supported `fmt` grammar. Their runtime and files are test-only. Unordered comments, reachable map traversal, concurrent execution, and ordinary calls to runnable Example roots are not accepted. Benchmark opt-in is unchanged.
- [Explicit unit-and-example selection](docs/qualification/UNIT-EXAMPLES-REPLAY.md) omits only registered benchmark and fuzz roots (including fuzz seeds) for one selected package, including supported mixed test builds. It keeps the original Go build check, all file counterparts, imports, initializers, types, and helpers. The receipt enumerates retained and omitted roots. Default inclusion and fixed-count benchmark replay are unchanged.
- In a checked external test variant, a dot import of its own library is supported only when Go's typed package identity is exactly the library selected for the test (including its certified augmentation). Bindings remain file-local and lower to qualified Rust paths, not wildcard imports. Foreign dot imports, blank imports and unlowered global writes still fail closed. Run `scripts/verify/verify-external-self-dot.sh` for the plain/mixed fixture and refusal controls.
- Real-package gate: `verify-geometry.sh <pinned go-geom checkout>` translates the original Go production and external test files; it compares determinant signs with both Go and rational arithmetic. The upstream checkout is supplied by the caller, not redistributed in this repository.

### Direct scalar generic functions

- Private package functions can specialize on exact builtin scalar types at direct, statically typed calls. Both inferred and explicit Go instances use the Go type checker's chosen arguments. One Rust body per concrete instance lives in the original file's Rust counterpart; the receipt lists its Go type arguments. Aliases such as `byte` and `uint8` share an instance, but `int` and `int64` remain distinct even when their Rust storage type is the same.
- This is a closed, first-order subset: functions take named scalar parameters and return at most one scalar. Control flow is limited to local assignments, conditionals, and returns. Outside explicitly documented shape-specific adapters, there is no ABI for exported generics, first-class generic function value, variadic/tuple forwarding, generic record type, or call chain within a generic body. These reject rather than falling through to guessed Rust.
- [Fresh scalar pointer constructors](docs/qualification/GENERIC-SCALAR-ADDRESS-REPLAY.md) are an exported exception: a typed exact `T any` argument copied into a fresh cell by the entire body `return &argument`, with direct selected calls specialized to builtin scalars. This is not generic container support.
- Specializations used only by selected tests are compiled only under Rust's test configuration. Explicitly omitted files do not create specializations. A separate compile/run replay uses the Go compiler's original #48424 source unchanged; this is a runnable compiler regression, not an upstream `testing.T` package.
- One closed compound exception is a private helper with exactly one formal of `T`, an exact non-tilde `string | []byte` type set, and one scalar result. It can read that formal at checked nonnegative constant byte indices. The concrete specializations keep Go byte-string and slice semantics (including arbitrary bytes, shared slice storage, and bounds traps). Numeric `uintptr` uses the checked amd64 word width; this does not add pointer conversions or unsafe pointer operations. In selected code with numeric `uintptr`, conflicting calls and potentially trapping operands reject before emission, even if the word operation is hidden in another function. Builtin `byte`/`uint8` spelling equivalence is retained; user-defined alias and named constraint declarations remain outside this profile.
- [Byte-indexed generic replay](scripts/verify/verify-generic-byte-index.sh) compares inferred and explicit concrete calls in Go and Go-free Rust, tracks file counterparts and stable specialization identities, and rejects unsequenced sibling expressions with calls and bounds or arithmetic traps. The untouched stock `unicode/utf8` package progressed past its generic `word` helper to a fixed record array in the diagnostic probe; the whole stock package and its original Rust tests are not yet qualified.
- A checked `len(header) > N &&` admits constant suffixes in an OR of the small, proven-total byte-indexed specializations on that exact same local, non-escaping string or byte-slice header. The proof covers both the suffix bounds and every concrete byte access; it keeps the lexical calls and actual runtime checks. No facts pass through other expressions, statements, closures, or aliases. [Replay](scripts/verify/verify-guarded-byte-suffix.sh) covers the exact edge, right-arm short circuit, loop rechecks, missing dominance, mutation/effects, and insufficient helper bounds.

### Explicit byte-slice capacity observations

- A checked path from a dynamic string-to-byte conversion to builtin `cap` now refuses before output even when no other capacity guard is active. Independent calls to a byte-header helper stay independent; actual Go capacities and previous positive Rust output are checked by [the replay](docs/qualification/EXPLICIT-BYTE-CAP-REPLAY.md).

### Direct pointer-field byte zero extension

- A typed proof for direct same-field zero-tail append restores the untouched [stock slicewriter test](docs/qualification/POINTER-ZERO-TAIL-REPLAY.md) while preserving nil/trap order, aliasing, and the existing heap profile.

### Stock runtime arithmetic and numeric word records

- [Original runtime math replay](docs/qualification/STOCK-RUNTIME-MATH-REPLAY.md) translates the unchanged amd64 math and architecture sources and runs the sole original Go unit root in Rust. Checked flat record fields can carry numeric `uintptr`; same-type scalar global declarations may group names only with an explicit type and no initializers.

### Concrete generic records and read-only record tables

- Private method-free generic structs with scalar and flat named value fields get one concrete Rust record per Go type argument list. Field layout alone does not merge identities: even phantom types preserve their arguments. The type receipt preserves names and test-only scope. Aliases and function signatures that contain these records stay crate-private, including named slice and struct wrappers. Generic aliases/methods, pointer or reference fields, and types depending on unresolved body-local type parameters are outside this slice.
- Private package-level record slices may use literal rows with constant scalar leaves or nested flat value records. Direct range reads are allowed. A direct ordinary call may pass such a table only to an exact slice formal that is used exclusively as a range operand. Mutation, exposure, forwarding, and captured uses are rejected. The range body receives a copied flat row, not a reference into the table.
- The narrow `cmp.Compare` adapter compares built-in Go strings as unsigned bytes and built-in `int` in signed order without subtraction. It does not implement floating-point, named types, or general ordered type sets. Exact standard `strings.Compare` uses the same raw-byte string order, including invalid UTF-8.
- Real production gate: the stock Go 1.26.3 `internal/gover` production file translates unchanged. Native debug/release replay 4,580 malformed, version, prerelease, and large-number cases. Its original tests are archived and run in Go only; they are not yet translated.

### Bounded external test fixture initialization

- A checked external test `init()` can populate a same-file private slice of plain records through a bounded integer-range loop of direct builtin appends. Table fields may use typed constants, the exact loop index, raw-byte string literals, concatenation and bounded calls to the original standard `strings.Repeat`. The generated Rust materializes those immutable values without invoking Go. A separate 64 KiB conservative inline-construction budget charges the explicit seed and loop-body literals and their expression work; runtime loop repeats don't consume that budget. Proven empty `strings.Repeat` operations in these fixtures do not materialize the discarded input. The separate 1 MiB fixture budget bounds cumulative string-payload construction: materialized literals, byte-slice snapshots, Repeat inputs and outputs, and intermediate concatenation copies, across seed rows and all loop iterations. Direct range and builtin `len` are the only admitted table uses after init; writes, aliases, capacity observations, arbitrary initializer calls and unproved init bodies refuse before output.
- [Native replay](scripts/verify/verify-external-table-init.sh) runs the unchanged real fixture's external units and example, verifies the full Go→Rust file mapping, and probes before-init visibility, side effects, traps and unsupported uses. This is not general package init or global mutation support.

### Native Go table-driven test helpers

- Direct `T.Logf` uses checked constant formats and does not mark failures. Formatted test diagnostics support Go `%v` for exact `[]string` (including nil and empty). Ordinary logs use Rust test capture; non-UTF-8 messages preserve bytes by writing directly. Go harness source prefixes and indentation are not reproduced. [Replay](scripts/verify/verify-test-logf.sh) checks both logs and failing comparisons.
- Direct private nongeneric test helpers may return one normally supported Go value. They still receive only the caller's active `testing.T`; pointer results retain their shared slot and nilness, and a helper fatal stops only its active test or subtest. [Replay](scripts/verify/verify-test-results.sh) checks cross-file helper calls, shared and nil pointers, and rejected result/handle escapes.
- Plain `T.Error` and extended `T.Fatal` accept direct builtin scalars, nil, supported errors, and method-free flat records. Message bytes use Go-style spaces and field-order braces; the harness's file/line prefix is not reproduced. Tests can declare block-local flat scalar records and use them in value slices without erasing nominal identity. [Replay](scripts/verify/verify-plain-test-values.sh) covers evaluation order and child-only fatal stops.
- Private test-file functions can forward the active `*testing.T` through a single failure cell and receive direct same-package function callbacks of the exact concrete signature. Supported ordinary and generic helpers can range over certified read-only record tables. Separate callbacks stay separate even when they share one generic specialization.
- Private helper declarations of the exact shape `(*testing.T, string, ...any)` may return a boolean or no value. Calls pack known scalar, byte-slice, nil and supported error values while keeping their Go dynamic type. A packet is usable only for `len`, indexed equality, and forwarding its unchanged constant format and full argument list to the current `T.Errorf`. General interfaces, dynamic formats, first-class packet values and caller spreads are not supported. See [the replay](scripts/verify/verify-test-packets.sh).
- Plain diagnostics, test-packet packing and packet equality reject competing sibling calls and possible traps rather than using Rust's eager operand order. Constant and unsigned shift counts do not introduce a shift trap. The existing alias-load guard also rejects reads of address-taken fields mixed with a potentially mutating call. [Ordering replay](scripts/verify/verify-test-operand-order.sh).
- The test-only `reflect.DeepEqual` adapter compares matching exact scalar or flat value-record types, including private fields and IEEE float comparison. Reference identity, maps, general slice types, interfaces and production reflection are not lowered. Diagnostic `%v` and `%+v` for these supported values do not promise Go's exact diagnostic spelling or user-defined format methods.
- `Errorf` marks the same test failed and continues, `Fatalf` stops that test, and `Helper` supplies no Go stack attribution. Arbitrary function values, captures, nil callbacks, aliases to the active test handle, dynamic test startup and `t.Parallel` stay unsupported.
- The stock `internal/gover` package and all five unmodified tests now translate together (`generated/gover-tests`). All 67 unchanged fixture rows pass in Rust. The separate production-only `generated/gover` replay still demonstrates explicit omit mode and 4,580 differential cases.

### Go command-line quoting and slice header pointers

- [The stock Go 1.26.3 quoting package](upstream/go-quoted) and its [Rust counterparts](generated/quoted/src/ported/cmd/internal/quoted) include both original tests. [Replay](scripts/verify/verify-quoted.sh) verifies the input hashes, confirms all 22 subtest callbacks execute, compares 19,155 byte-for-byte Go and Rust observations in both build profiles and detects deliberate implementation and aliasing faults.
- A pointer to an admitted named slice shares an addressable header, not just the backing array. After `old := *p`, stores through `*p` can replace that header without changing `old`; element stores before replacement can still be visible through both views. [Independent controls](scripts/verify/verify-slice-headers.sh) cover explicit and implicit pointer receivers, reslicing, nil and non-nil empty values, and RHS evaluation before a nil destination trap.
- Production support includes bytewise `strings.Contains`, integer `%c` with invalid-rune replacement, and constants such as `unicode.MaxASCII`. A blank `flag.Value` witness using a typed nil pointer is checked by Go, not executed. This does not implement the flag parser or general interface dispatch.
- [Synchronous subtests](scripts/verify/verify-subtests.sh) accept inline `func(*testing.T)` callbacks with a child failure context. A child fatal error stops only that child, marks its parent failed and lets siblings run. User panics propagate. Unsupported uses include parallel execution, captured parent handles, general callbacks, calls to Run inside non-Run callbacks, and unsequenced sharing of a `Run` result with sibling operands. Test-only string slices can appear in anonymous rows, be compared with `reflect.DeepEqual` (distinguishing nil and empty), and be formatted with `%q` in diagnostics.

### Exact standard readers

- The `io.Reader` and `io.ReaderAt` subset keeps `(n, err)` as two values, including nonzero counts with an error. It accepts the concrete handles from `bytes.NewReader` and `io.NewSectionReader`, and supplies `io.ReadFull` and stable `io.EOF` / `io.ErrUnexpectedEOF` identity.
- Copying a reader shares its position; constructing one over a byte slice keeps the original header and sees changes to its backing bytes. `ReadAt` does not advance the position. A boxed nil pointer is distinct from a nil interface; zero-length and negative-offset behavior follows Go, not Rust's standard I/O traits.
- Handle/type comparisons are supported only against nil. General interface conversions, type assertions, broader stdlib I/O and concurrency remain outside this subset. Direct concrete pointer-receiver bridges are described below. The Rust runtime hooks also accept injected readers for independent replay. See [contract checks](scripts/verify/verify-reader-io.sh).

### Go saferio package and layout-only specializations

- The [stock Go 1.26.3 saferio inputs](upstream/go-saferio) are archived unmodified, alongside [both generated Rust counterparts](generated/saferio/src/ported/internal/saferio). [Replay](scripts/verify/verify-saferio.sh) checks all 14 original subtest callbacks, 6,644 independent reader records and 267 generic layout records in both debug and release. Controls detect dropped writes and substituting a different error with the same EOF text.
- The supported generic layout subset specializes retained same-package Go call sites where a type is used only to obtain its `unsafe.Sizeof`. It uses the verified Go gc/amd64 size, not Rust's type layout. For `SliceCap`, the three original call-site types are `int`, `int64` and `byte`; `SliceCapWithSize` is still callable from Rust. This does not expose a generic Rust ABI or permit runtime unsafe operations.

### Go mutable byte-slice reader

- [Unmodified Go slicereader inputs](upstream/go-slicereader) and their [file-for-file Rust outputs](generated/slicereader) preserve cursor seeks, little-endian and ULEB128 reads, EOF-adjacent short and zero-length reads, and overlapping caller buffers. [Replay](scripts/verify/verify-slicereader.sh) runs the original test and compares 1,120 independent Go observations to each native Rust build profile.
- The exact standard `unsafe.String(&b[0], len(b))` over one local `[]byte` is lowered to an owned byte copy under Go's documented rule that backing bytes cannot change while the returned string exists. The generated Rust contains no unsafe block and preserves arbitrary string bytes and the empty-index trap. Arbitrary pointer construction, mismatched extents, memory mapping, and live mutable string views are not lowered.
- Signed and unsigned pointer-field increments and decrements wrap, preserving aliased cursor state. Supported local integer bitwise compound assignments retain Go's fixed-width type. Indexed compound stores use the separate [scalar-slice rules](docs/qualification/SLICE-COMPOUND.md); dynamic unsafe addresses and general file or writer interfaces are not lowered.

- Rust copies and slice appends read directly from disjoint backings; overlapping in-place operations still take a snapshot. The immutable byte-string adapter copies original bytes into its owned string once, without an intermediate vector. These optimizations preserve Go slice growth, byte values and length/index traps.

### Go expression-switch fallthrough

- A Go expression switch with explicit fallthrough chooses the first matching case using lazy, ordered predicates, then executes consecutive case bodies without re-testing their conditions. Default can appear in the middle; every case retains its own scope. Unlabelled break and continue keep their Go targets. This does not lower type switches or relax existing tag types.
- Local integer `/=` and `%=` use the existing fixed-width wrapping arithmetic rules, including signed minimum divided by -1.
- [Replay](scripts/verify/verify-switch-fallthrough.sh) checks real Go versus generated Rust debug and release, catches a dropped native fallthrough, and checks the [unaltered Go 1.26.3 ASCII85 inputs](upstream/go-ascii85). The [two generated Rust counterparts](generated/ascii85/src/ported/encoding/ascii85) build without Go and pass all nine original tests. [Whole package replay](scripts/verify/verify-ascii85.sh) covers direct buffer operations, streaming and typed corrupt-input errors, with two emitted-code mutations. It does not implement arbitrary Go interfaces or variadic helpers.

### Addressable fixed-array fields and pointer assignment

- A fixed-array field of a supported named record has stable shared backing. Taking a slice of it clones only a slice header, not the array bytes; writes and replacing the array field preserve existing views. Taking the array or record as a Go value still copies it. Whole-record overwrites (including an explicit return that replaces a named result), nested array-bearing record fields and unsupported compound array destinations fail closed. Bare and explicit self-returns copy the outgoing record without exposing the caller's array storage through older views of its result slot. Slicing a record declared by a three-clause loop initializer is refused until per-iteration storage is lowered; indexed access alone is unaffected. Field creation currently uses Vec/Rc ownership; the replay validates semantics, not speed against Go's inline arrays.
- Pointer-array views, indexed reads and writes stage the receiver and supplied operands before nil and bounds checks. Parallel pointer-field assignment captures targets first, evaluates the RHS once and commits left to right. It does not borrow the underlying record across callbacks.
- [Array field replay](scripts/verify/verify-array-fields.sh) checks aliasing, overlapping copies, deep value copies, fixed capacity and nil/bounds traces, and detects an intentionally copying view. [Parallel field replay](scripts/verify/verify-pointer-parallel.sh) checks rebind, alias and ordinary/nil store order. Neither asserts the whole ASCII85 package is translated.

### Direct streaming writer and local receiver bridges

- Exact `io.Writer`/`io.WriteCloser` calls preserve the count and error, including short counts with non-nil errors. A writer can also be obtained by narrowing a WriteCloser, without changing its receiver or close state.
- A translated local non-generic struct pointer can be boxed into `io.Reader`, `io.Writer`, or `io.WriteCloser` only when the Go method set contains the required direct pointer-receiver methods. Calls use those same methods on the same pointer. Boxing a nil pointer does not produce a nil interface. Bare Reader, Writer and WriteCloser fields on admitted records are constructor-initialized. Field, index and shared aggregate writes that could add reference cycles are rejected; ordinary unaddressed local rebindings and non-I/O field writes still work. Whole-record comparison over I/O fields is not supported. This is not a general Go garbage collector.
- Both sides of this bridge pass slice headers, not copied byte buffers. The [standalone streaming checks](scripts/verify/verify-writer-io.sh) compare partial counts, error identity, call order, overlapping buffers, aliased stream state, close and nil behavior in native Go and Rust. General interface boxes, unrelated standard-library writers, method values, non-nil comparison, and unverified promoted methods remain unsupported.

The exact in-memory adapters cover `new(bytes.Buffer)`, `&strings.Builder{}`, their supported Read/Write/String methods, and `strings.NewReader` Read/ReadAt. Each copied pointer retains the same state. Writes use a borrowed byte span with no temporary allocation; builder string results share immutable storage until the next write requires a copy. `Bytes`, capacity observation, mutable exposed spans and by-value Buffer/Builder remain unsupported. See [memory-stream replay](scripts/verify/verify-stdlib-streams.sh).
An addressable local `var b strings.Builder` can use `Write`, `String` and
`Grow`, including through direct pointer aliases. `Grow` reserves native space
but does not expose or reproduce Go's allocator capacity. [Stock hex replay](docs/qualification/STOCK-HEX-REPLAY.md)
qualifies this with the original stateful streams and independent negative controls.

`io.ReadAll` requires the pinned Go 1.26.3 heap profile and the stock `io/io.go` source hash. It keeps the exact destination-window and capacity growth schedule, the original partial bytes, and Go's EOF-identity rule. A single finished chunk is returned directly; multi-chunk results perform one assembly copy into the final allocation. `strings.Repeat` preserves raw bytes and overflow checks. The [ReadAll replay](scripts/verify/verify-readall.sh) compares 60 full read traces, not only final output.

### Named scalar error payloads

- When an admitted local named `int64` value error is present, one generated module preserves its exact type and integer payload inline. Error equality compares that tag and payload; ordinary errors and EOF sentinels still compare by allocation identity. Boxing does not render a message or allocate a textual stand-in.
- A closed local named byte error may use a single direct `fmt.Sprintf` with literal text and `%#U` on a builtin integer conversion of its own receiver. The type plus exact byte payload stays inline. A certified direct named `int64` error method may return safe constant and receiver-decimal text; arbitrary error methods, typed-nil error pointers, and general interface type assertions remain outside this subset. The Rust API can inspect exact payloads and obtain text separately.
- An `error` expression can use one of these exact tagged types in an assertion or a single-type switch case, with `nil` and `default` cases preserved. Comma-ok failures produce the zero integer value. [Replay](scripts/verify/verify-tagged-errors.sh) checks tag-sensitive equality, error propagation with nonzero counts, same-text EOF distinction, per-case bindings, and unsupported controls.

### Typed string panic and recovery

- The narrow named-string/deferred-recover lowering preserves the dynamic
  type and raw Go string payload. A checked matching recovery remains quiet;
  unrelated panic payloads continue to unwind. This is not general Go
  defer, recover, or panic-hook compatibility.
- If only generated tests (including test-only helpers) need the typed
  runtime, it is excluded from ordinary Rust library builds, including
  builds using `panic=abort`. An actual production typed panic or recover
  still requires `panic=unwind`.
- Escaping named panics show their original payload once at the generated
  outer test root, not at the throw site or within nested subtests. This is
  not a promise to reproduce Go's full panic transcript or to install a
  process-wide handler for production consumers. See the
  [boundary checks](scripts/verify/verify-typed-panic-boundary.sh) and
  [typed-recovery replay](scripts/verify/verify-typed-recover.sh).

The flat-record global subset admits a private immutable literal record and an exact same-package record-table row read from that validated value. Reads produce value snapshots; direct overwrites, addressing, and dynamic initializers are rejected. See [global record trust-boundary checks](scripts/verify/verify-flat-globals.sh).

### Borrowing a local slice header for an indexed store

- A single indexed store can avoid cloning a direct, ordinary slice header
  when its index and value use only side-effect-free scalar expressions.
  Named or pointer-backed headers, fields, calls and indirect operand reads
  retain the snapshot. Operand order and the backing write/bounds check are
  unchanged. See the [eligibility and trap controls](scripts/verify/verify-borrowed-slice-store.sh)
  and the [paired ASCII85 kernel benchmark](benchmarks/ascii85-kernel/README.md).

### Typed Go slice sorting

- Direct `slices.Grow` supports builtin scalar slices, including admitted named slices, only on the pinned heap profiles. It preserves nilness and no-growth aliases, copies the full old capacity on growth, and leaves len unchanged. [Stock example and differential replay](docs/qualification/SLICES-GROW-REPLAY.md).
- Direct `slices.Sort` mutates the visible backing region of admitted slices of builtin signed/unsigned integers and raw byte-string values, including an admitted named slice with a builtin element type. Nil, length, capacity, and bytes outside the effective length are unchanged. Floats, defined element types, first-class generic function values, and ambiguous operand evaluations remain out of scope. [Stock wrapper replay](docs/qualification/SLICES-SORT-ORDERED-REPLAY.md).
- Direct `slices.BinarySearch` and `slices.IsSorted` borrow unnamed slices of exact builtin integers, raw byte strings or float64. Search returns the first duplicate or lower bound; float order agrees with Go for NaN and signed zero. No named slice or element types, callbacks, or float32. [Ordered read replay](docs/qualification/ORDERED-SLICE-READS.md).
- `slices.SortFunc` supports selected `[]string` and `[]int` inputs, including admitted named slices, and either a synchronous inline comparator or a direct non-generic function from the compiled graph, with exact parameters and a Go `int` result. It replays Go 1.26.3's in-place unstable partition sort, including comparator order and partial writes before a comparator panic. The adapter does not snapshot the whole slice or hold its backing borrow across a callback. [Named callback and original natural-sort replay](docs/qualification/GO-NATURAL-V120-REPLAY.md).
- Exact `slices.Equal` supports matching string/int slices and observes nil and empty as equal. The [sort replay](scripts/verify/verify-slices-sort.sh) checks signed comparator ranks, raw string bytes, duplicate keys, aliased views, order-sensitive traces, and a deliberately different insertion threshold. General function values, arbitrary comparator element types, and captured binding reassignment remain unsupported.

### Native bit rotation and purego GoMetro

- Exact imported `math/bits.RotateLeft64` maps to Rust's unsigned 64-bit rotation; argument order is checked and counts retain Go's modulo-64 semantics. The rest of `math/bits` need not be translated for this adapter.
- Exact direct `math/bits.OnesCount8` and `math/bits.Len(uint)` use native Rust byte popcount and 64-bit word length with checked evaluation order and typed provenance. [Replay and TreeDB scope](docs/qualification/NATIVE-BIT-COUNTS.md).
- Local unsigned value arrays admit constant in-bounds element `+=` and `^=` with a once-only RHS. Addressed, sliced, captured and global arrays, signed elements and dynamic slots do not gain this route.
- The complete untouched GoMetro purego production package translates using these features and native endian reads. [Production replay](docs/qualification/GO-METRO-REPLAY.md) compares three public APIs over 10,040 cases in Go-free Rust debug/release; original tests run in Go only.

### Go byte-string scans

- Exact standard `bytes.Count(src, []byte{value})` on an unnamed Go byte slice stages both arguments before borrowing the visible bytes. It does not allocate the singleton literal or copy the slice. Other separator shapes are not admitted by this adapter. See the [pure-Go Parquet replay](docs/qualification/PARQUET-BYTEALG-REPLAY.md).


- [String-to-byte slice copy](docs/qualification/STRING-COPY-REPLAY.md) lowers the real Go `copy(dst, srcString)` to a bounded raw byte copy into the existing slice and returns the number written. It preserves aliases, works without an allocator profile, and rejects ambiguous sibling effects or traps. This does not synthesize a `[]byte(srcString)` temporary.

- Private builtin package string constants are inlined from Go type information even across source files in the same package. Plain exported string constants use static raw byte slices; named string constants remain unsupported.

- Exact standard-library `strings.Index` is a byte-substring search; `strings.IndexAny` searches decoded Go runes while returning a byte offset. Both scan without allocating or changing their inputs.
- `strings.Fields` uses Go's Unicode whitespace set, preserves original field bytes even when the input is malformed UTF-8, and returns an exact-capacity nonnil slice. It sizes the output vector exactly and copies each returned field once to the generated byte-string representation; it never duplicates the whole source for scanning. [Replay](scripts/verify/verify-string-scans.sh) compares both Rust profiles with stock Go.

### Seeded local legacy `math/rand`

- Typed `rand.New(rand.NewSource(seed))` in a fresh local and direct `Uint32()` reads use the pinned Go 1.26.3 algorithm and seed table. They do not substitute a different seeded sequence. Escaping/rebound locals, custom sources, global `math/rand`, current time, and other methods remain outside this adapter. The [x/image fixed-point test replay](docs/qualification/XIMAGE-FIXED-TESTS.md) runs all nine unchanged unit roots.

### Local formatted diagnostics

- A same-function, directly called reporter with a verified body of `dst = append(dst, fmt.Sprintf(format, args...))` supports constant `%s`, `%d`, and `%%` against builtin scalars. The lowering evaluates argument expressions before taking the live destination header and uses the pinned heap append semantics. The [reporter replay](scripts/verify/verify-format-reporters.sh) checks raw bytes, signed values, source operand order, destination rebinding, and old-buffer aliasing.
- This subset does not admit reusable variadic Go function values, arbitrary `[]any`, dynamic formatting, escaping callbacks, or deferred calls.
- Direct standard `fmt.Sprintf` supports canonical literal `%0Nd`, `1 <= N <= 128`, for builtin integers other than `uintptr`. The minimum width counts the sign and never truncates. The [fixed-point production replay](scripts/verify/verify-ximage-fixed.sh) checks the unchanged `golang.org/x/image/math/fixed` package in both Rust profiles.

### Deep local DFS over slices

- A directly called, nonescaping local void recursion with one top-level
  slice range and a sole direct self-call as the loop body can use a Rust
  heap worklist. It runs the prefix once, saves the slice header and initial
  length, reads the next element only after the previous child returns, and
  runs the suffix in postorder. Go parameters remain private to each frame;
  checked capture bindings remain shared.
- Requires fresh range variables (or no variables), no other recursive call
  in the body, and no prefix local used in a child call or in the suffix.
  Other previously supported recursive shapes keep the ordinary native-call
  path, which is **not** qualified at large depths. This is not a general
  Go stack or an extension to escaping closures.
- [Deep differential replay](scripts/verify/verify-recursive-range.sh) compares unchanged
  stock Go DAG against Rust on a 50,000-node chain and a branching graph
  with shared descendants, with an 8 MiB main-thread stack in both Rust
  profiles. It also checks live slice backing after a child updates and
  grows it, per-frame scope, nil/empty ranges, and emitted-code mutation.

### Whole Go HTTP ASCII package and simple lowercase

- Both source files of stock Go 1.26.3 `net/http/internal/ascii` translate
  unchanged. The complete Rust crate and [replay](docs/qualification/HTTP-ASCII-REPLAY.md)
  include both translated original tests and 11 subtests. An independent
  Go/Rust comparison checks 1,116,429 records per Rust build profile,
  including every Unicode scalar and malformed byte sequences.
- Direct `strings.ToLower` uses the compiler's exact Go Unicode simple
  mappings, consumes invalid UTF-8 one byte at a time, and retains the
  immutable input storage when no replacement or lowercasing is required.
  This does not add general Unicode transformations.

### Explicit stock Go standard-library package graphs

- Select an actual Go 1.26.3 GOROOT package with `--stock-stdlib` and
  list any reachable dependencies to translate with repeated
  `--stdlib-dependency`. The compiler keeps standard import paths and
  records selected packages and file hashes. An omitted dependency that
  needs its Rust source, a disconnected entry, or an unsupported external
  test variant fails closed. The compiler does not silently include dependency tests.
- Both original `go/version` files and its real `internal/gover` dependency
  translate unchanged. [The replay](docs/qualification/GO-VERSION-REPLAY.md) checks all three
  original tests, 52 table rows, and 11,448 independent parity records in
  each Rust build profile. Direct `strings.Cut` and `strings.HasPrefix` are
  bytewise, including invalid UTF-8; `Cut` shares the matched input's
  immutable string spans.

### Stock coverage counter merger, external unit tests, and fixed array iteration

- The complete original Go 1.26.3 `internal/coverage/cmerge` implementation
  and its external test file translate with both original `internal/coverage`
  dependency files. Both unchanged test roots pass natively in Rust debug
  and release. The [replay](scripts/verify/verify-cmerge.sh) visits all three original merge
  scenarios and compares 3,078 independently generated API records plus
  16 typed-array records per Rust profile.
- The stock graph can include an ordinary external test variant, or a
  [checked mixed test graph](docs/qualification/MIXED-TEST-GRAPH.md) with one direct augmented
  library edge. Generated Go test drivers and their private dependency
  variants are not Rust inputs, and test scope stays excluded from a
  Rust production build. The graph loader does not lower otherwise
  unsupported operations in original test bodies.
- Fixed scalar arrays range over a value snapshot when elements are used;
  one-key ranges skip evaluation when the Go length is constant. The
  Go 1.26.3 compiler distinguishes an explicitly present blank second
  binding for trapping array operands, so that case is qualified under the
  pinned heap profile only. The replay checks nil owners, array/slice aliases,
  operand call counts, and a wrong live-read mutation.
- Plain exported Go string constants are available as Rust static raw
  bytes through package re-exports. Their internal names do not collide
  with Go parameters or local bindings; [replay](scripts/verify/verify-exported-string-shadow.sh).
- Numeric and boolean package constants with typed same-file local binding
  collisions keep the public Rust package name while the conflicting leaf
  symbol is reserved. Local, parameter, result, receiver, block and type-switch
  bindings still use Go scope; [replay](scripts/verify/verify-constant-shadow.sh).
  Translated uses still take their exact Go constant value. Private untyped
  integer and rune constants beyond their Go default width remain
  compile-time values at their checked use sites, not Rust declarations.
  An oversized untyped export is refused rather than assigned a Rust ABI;
  a representable explicitly typed export keeps its scalar type.
  [Replay](scripts/verify/verify-wide-constant.sh) checks positive and negative values,
  context typing, and both native profiles. Named
  record integer padding is erased, without any Rust memory-layout promise.
  Unkeyed literals with blank padding reject. An unnamed scalar slice in
  a test row keeps Go's shared backing and is not given Rust record equality. Go's
  builtin byte/uint8 and rune/int32 aliases yield the same anonymous record
  identity, including in slice elements; genuinely named slice elements
  remain outside this test-row subset.
- A typed value-switch made only of scalar inputs, constant cases and pure
  returns gets a read-only call summary. This does not imply general method
  purity. The replay rejects actual writes when sibling evaluation order is
  not proven.

### Unchanged go-varint and closed byte reads

- Pinned `github.com/multiformats/go-varint` v0.0.6 translates both
  original files and passes all seven original tests in Go and in Go-free
  Rust debug/release. [Replay](scripts/verify/verify-go-varint.sh) compares 8,196 exact
  records per Rust profile, including malformed inputs, remaining bytes,
  overflow/error identity, partial writes before a short-buffer panic,
  and cursor and slice aliases. A broken minimal-encoding check fails
  the unchanged upstream test.
- `math/bits.Len64`, `encoding/binary.PutUvarint`, `Uvarint` and
  `ReadUvarint` lower as bounded bit/byte operations. The streaming
  decoder preserves its different partial-result and EOF rules. Exact
  `io.ByteReader` interface handles accept `*bytes.Reader` and
  `*bytes.Buffer`; copies keep the same position and a typed nil
  remains distinct from a nil interface. This is not general Go dynamic
  interface support.
- `bytes.NewBuffer` retains the shared initial backing and copies the
  header, not the bytes. When a seeded buffer is selected, the whole
  generated graph refuses `bytes.Buffer` writes and Writer conversions;
  it does not approximate unknown growth or alias effects. A bounded
  warmed, single-byte read reports zero Go allocations per run and zero
  Rust allocation/reallocation calls over 64 reads; no throughput claim.

### Read-only fixed record arrays

- Package arrays with flat named records may be initialized with literal
  constant fields. Keyed slots, implicit indices after a key, keyed or
  positional fields and omitted zero slots retain Go's arrangement. Reads
  clone only the selected record. A value range over this exact immutable
  binding also clones one row at a time, releasing its borrow before the
  loop body; ordinary array ranges still snapshot, and taking the whole
  table by value still makes a Go copy. New populated tables are limited to
  64 KiB of conservatively estimated inline Rust storage so debug lowering does not
  silently materialize large table temporaries on the stack. Runtime row
  initializers or aliases, writes, and storage escapes stay outside this
  subset. [Replay](scripts/verify/verify-fixed-record-tables.sh) compares Go and both native
  Rust profiles and checks atomic refusals.

### Records with shared slice fields

A slice of records may contain unnamed scalar-slice fields. Copying a record
copies those slice headers while preserving their backing arrays; profiled
append uses Go's size and scan class rather than the Rust layout. See the
[alias and growth replay](scripts/verify/verify-slice-record-fields.sh).

### Owned local byte buffers

- A standalone zero-value local `bytes.Buffer` can be written with `Write`, `WriteString`, and checked constant-format `fmt.Fprintf(&buffer, …)` without boxing a writer. A sole direct `return buffer.Bytes()` moves the storage with no byte copy and preserves nil and the pinned Go 1.26.3 capacity, including reslicing into the tail.
- The compiler rejects address escape, value copying, captured uses, live views, or other methods on these exact local values. The existing `*bytes.Buffer` streaming subset is unchanged. Allocation failure identity is not qualified. [Replay](scripts/verify/verify-owned-buffer.sh) compares both native Rust profiles with Go, preserves operand order and counts, and detects a wrong capacity class.

Captured test-fixture reads specialize exact `os.ReadFile` only under explicit fixture selection and the pinned Go heap profile. The generated program chooses from captured regular files; it performs no ambient filesystem read. A fixture read returns new writable bytes and Go's logical regular-file capacity. Missing flat file names fail in the closed namespace; paths outside that scope report an explicit fixture-scope error. Default translation does not claim native `os.ReadFile` support. See [fixture read replay](scripts/verify/verify-fixture-read.sh).

### Go byte replacement and suffix views

- The exact standard bytes.ReplaceAll and bytes.TrimSuffix support arbitrary byte sequences. ReplaceAll
  copies even when nothing matches, uses nonoverlapping matches, and treats each invalid UTF-8 byte as
  one rune when the pattern is empty. Its no-match copy uses the explicit pinned heap profile, so
  the generated result preserves Go's observable nilness and capacity.
- TrimSuffix changes only the slice view, keeping the original offset, backing and capacity. It
  doesn't require the heap profile. See [Go/Rust parity and alias checks](scripts/verify/verify-byte-edits.sh).
- In graphs using the new byte searches/edits, string views, path/fixture
  adapters, owned buffers, indexed string concatenation, private constant
  byte data, byte-slice test formatting, records with byte-slice fields,
  static array-view sizing, or the relaxed read-only byte-call ordering,
  dynamic string-to-byte conversions must have a proven contents-only
  consumer. The check runs before publishing, across the selected package
  graph. Reslicing first can expose spare capacity even if the eventual
  consumer only reads bytes. Constant conversions and explicit `make` plus
  `copy` remain supported. See the
  [isolated activation replay](scripts/verify/verify-diff-byte-capacity.sh),
  [suffix capacity replay](scripts/verify/verify-trim-suffix-capacity.sh), and
  [string-view boundary replay](scripts/verify/verify-string-view-boundaries.sh).
- `bytes.Index`, `bytes.HasSuffix`, `bytes.TrimSuffix`, `bytes.ReplaceAll`,
  `strings.SplitAfter`, `strings.TrimSpace`, `filepath.Base`, captured
  `filepath.Glob` / `os.ReadFile`, and writes to a checked owned buffer
  refuse mixes of calls and potentially trapping operands whose Go evaluation
  order is not proven, both in adapter arguments and their enclosing operand
  groups. `strings.Cut` and `strings.HasPrefix` retain their existing argument
  checks. Bind ambiguous operands separately in the intended order.
  [Byte adapter replay](scripts/verify/verify-byte-adapter-order.sh) and
  [Diff/Txtar adapter replay](scripts/verify/verify-diff-adapter-order.sh).

### Offline test fixtures and Linux filepath operations

- With explicitly selected tests and one package, --test-fixtures DIR captures the approved
  flat directory under that package. Only direct regular files are admitted; links, directories,
  non-UTF-8 names and oversize snapshots fail before output. A relative ledger records every file
  SHA-256 and exact emitted bytes. The generated Rust reads only that embedded snapshot.
- filepath.Base is pure Linux byte-path handling. The bounded filepath.Glob adapter requires the
  pinned heap profile and a compile-time constant pattern with one component inside the fixture
  root. It checks valid Go filename patterns against the captured names in sorted order, and
  preserves nil/no-match results and Go's observable incrementally grown slice capacity. Arbitrary
  dynamic patterns, recursive traversal, malformed patterns and ambient discovery stay outside
  the subset. See [parity and scope checks](scripts/verify/verify-fixture-paths.sh).

- Test diagnostics (Errorf, Fatalf and Logf) support %s for exact byte slices,
  including embedded NULs and malformed UTF-8. All argument effects precede
  reading the staged slice views. [Raw byte and child failure replay](scripts/verify/verify-test-byte-text.sh).

### Read-only byte pipeline effects

A typed, straight-line byte helper can rebind local slice headers and call exact read-only `bytes.ReplaceAll` and `bytes.TrimSuffix` without obscuring sibling storage reads. The proof forbids writes through aliases, append/copy, pointer or global rebinds, and unknown calls in the helper; actual argument expressions are still checked independently. [Replay](scripts/verify/verify-readonly-byte-effects.sh) demonstrates both a returned alias and a fresh copy, and refuses valid Go cases that mutate the referenced storage.

### Original benchmark workloads at a fixed count

- Explicit `--bench-replay N --package PATH --tests include` translates
  supported same-package benchmark bodies in the same Rust files as their
  original unit tests. Benchmarks are ignored by normal Cargo tests and run
  separately with `-- --ignored`. The JSON receipt names the original and Rust
  roots and fixes `B.N`; unsupported handle use fails without writing output.
- `ResetTimer` is a checked source marker, not an operating timer. Workload
  testing does not imply timing, allocation, or calibration equivalence.
  [Go-varint v0.0.7 replay](docs/qualification/GO-VARINT-V007-REPLAY.md) exercises nine unchanged
  unit tests plus two original seven-iteration workloads and 8,196 independent
  output records in each profile. This does not port the TreeDB MVCC benchmarks.

### Concrete byte-reader positioning

- A direct call on a supported `*bytes.Reader` honors `SeekStart`,
  `SeekCurrent` and `SeekEnd`, Go's wrapping int64 addition, independent
  errors, nil-receiver argument order and cursor sharing across concrete
  aliases and supported interfaces. A successful rewind uses only the
  existing position and backing, without copying the buffer. Error and
  step observations are replayed by [the Seek test](scripts/verify/verify-bytes-reader-seek.sh).
- Does not admit a general `io.Seeker`, `ReadRune` or `UnreadRune`. The
  existing Go-reader runtime and generated artifacts are unchanged when
  seeking is unused.

### Dynamic binary64 integer casts and Jump Consistent Hash

- Stock Go 1.26.3 Linux/amd64 v1 admits exact dynamic `int` / `int64` and `uint` / `uint64` into binary64, and binary64 to exact `int`, `int64`, and `int32`. Integer-to-binary64 uses nearest-even. Signed return conversion truncates toward zero within bounds, with signed MIN on NaN, infinity and overflow, not Rust's saturation. The value is evaluated once. Float32, float-to-unsigned, narrow signed targets, named/defined and unresolved type-parameter forms are not admitted by this proof. Compiler conversion debug flags remain outside this profile.
- [Jump Consistent Hash replay](docs/qualification/GO-JUMP-CASTS-REPLAY.md) compares all of the pinned original production code and two unchanged Go correctness tests with native Rust. Independent signed/unsigned bit arithmetic captures ties, values beyond precise integer representability, signed zero, nonfinite input and the signed-32/64 thresholds.

### Additional binary64 math operations

The pinned Go binary64 profile includes typed math.Abs, math.Inf, math.Min and
math.Max with individual fixed arguments. Min/Max follow Go's infinity and NaN
precedence and signed-zero choices, not Rust's native min/max behavior.
The [differential replay](scripts/verify/verify-float-math.sh) compares 4,672 observations in
each native Rust mode, and verifies argument evaluation order. NaN payloads
remain outside the profile; non-NaN output is compared bit for bit.

Builtin binary64 values can also use constant-format %f (six fractional
digits) or %.Nf for a literal precision from 0 to 32, in both fmt.Sprintf and
supported diagnostic formatting. Signed zero, NaN and infinity spelling,
rounding edges and exact decimal bytes are checked in the same replay.
Dynamic precision, other float verbs and named-value formatting are not
implied by the fixed-decimal adapter.

- In a larger expression containing an admitted math or newly extended format
  adapter (builtin Boolean %t, fixed decimals, or a proven diagnostic Stringer),
  the same operand check covers binary expressions, ordinary calls,
  return values and literals. Mixed calls and traps that cannot be ordered are
  rejected; staging the source operands in separate statements remains supported.
  [Math replay](scripts/verify/verify-float-enclosing.sh) and [format replay](scripts/verify/verify-float-format-order.sh)
  include binary64 division, mixed and escaped format directives, and dead-branch controls.

### Statically checked ordinary defer

- The original [Go gc issue19710](docs/qualification/STATIC-DEFER-REPLAY.md) program translates
  file-for-file. Loop iterations register deferred map deletes in the enclosing
  function; the returned map still observes those deletions. No Go executable
  or source is needed to run the translated program.
- Fixed arguments and exact value receivers are evaluated and copied at
  registration. Capturing a map copies its header, not its backing. A
  function-local LIFO stack runs registered actions on return, fallthrough,
  and panic unwinding. A registration that itself panics does not enqueue a
  cleanup. Rust panic-abort builds reject a crate using this path.
- The current stack accepts typed builtin delete and a direct zero-result
  selected function or exact plain value method proven non-trapping. Its
  body may use scalar diagnostics, map deletion, simple Boolean gates and
  other proven cleanup calls with read-only parameter values. Unknown calls,
  recursion, pointer/promoted or interface receivers, dynamic/inline deferred
  functions, variadics, named results, and panic/recover in a cleanup are not
  admitted. The older, separate leading typed-recover form remains unchanged.
- The Go gc diagnostic builtin println emits supported integer, Boolean and
  string values to stderr with the original spaces, newline and raw string
  bytes. It is not fmt.Println; float, pointer and arbitrary value printing
  are not included. Native stack trace and runtime panic diagnostic text or
  report placement are not mapped.
- The [replay](scripts/verify/verify-static-defer.sh) checks effects and operand order in both
  Go and Go-free Rust modes, including unwind after a body/registration panic
  without letting a deferred action itself panic.

### Pointers to builtin scalar objects

- The unchanged [Go issue26153](docs/qualification/SCALAR-POINTER-REPLAY.md) compiler regression
  exercises a caller string slot written through a by-value pointer parameter.
- Take the address of a supported scalar local or ordinary function parameter,
  allocate a zeroed scalar with new(T), or evaluate and copy a scalar with the
  Go 1.26 form new(expr). Passing, returning, copying or rebinding a pointer
  respects object identity and the lifetime of the old slot. Equality of two
  scalar pointers compares slot identity, never values. Builtin byte/uint8
  and rune/int32 aliases preserve Go type identity.
- Loads and single stores retain the existing late nil check, including a
  store whose RHS mutates the same slot. Ambiguous operand order is refused.
  Aggregate and interior addresses, mutable globals, pointer-to-pointer,
  pointer-bearing fields or containers, parallel pointer stores, named results,
  addressed loop bindings and address-taken closure parameters are not added.
- [Pinned differential replay](scripts/verify/verify-scalar-pointers.sh) checks escaped
  locals and independent parameter activations, caller-visible writes, nil
  loads/stores and original self-check mutation detection in Go-free Rust
  debug and release. This is not a performance parity claim: the Rust slot
  is reference-counted, even where the Go compiler might keep its object on
  the stack.

### Unchanged Go geometry real intervals and record test scopes

- The official `golang/geo/r1` package now translates from both original
  source files and its original unit test file. The [replay](scripts/verify/verify-r1.sh)
  runs its 12 unchanged tests and compares all public operations on 4,420
  independent case rows per Rust profile, including signed zero,
  infinities, NaN class, small lengths and exact decimal text.
- A private flat global record may use a same-package, zero-argument
  constructor whose only operation is directly returning a constant
  record literal. Lowering uses the literal, not deferred execution of
  arbitrary code. Initializers with writes, reads of mutable storage,
  other calls or compiler directives remain outside the proof.
- Anonymous test rows can contain named flat value records without
  replacing their Go identity. Test diagnostics may render a direct value
  String method only when it is proven to return constant-format Sprintf
  over receiver scalar fields or scalar constants. Unchecked Stringer
  dispatch, custom Formatter/Error precedence, pointer/embedded methods
  and formatter panics remain out of scope. Exact builtin Boolean %t is
  supported in constant formats.

### Unchanged Go planar geometry, nested value records, and exact norms

- All three original `golang/geo/r2` files and its two selected `r1`
  production files translate file-for-file. [Offline replay](scripts/verify/verify-r2.sh)
  runs 16 translated original tests and compares 9,237 independent
  Go/Rust output rows. The already-covered `r1` tests are run separately
  by its own package replay.
- Fixed arrays of selected non-generic named records that recursively
  contain only plain scalar/value-record fields support literal, value,
  return and test comparison contexts. Test `reflect.DeepEqual` accepts
  two identical such array types; it is not arbitrary reflection.
  Anonymous test rows can also contain nested copies of these named records.
  A call and an independently trapping expression in their literal fields
  or enclosing siblings must be put in separately sequenced statements.
  Existing backing/layout restrictions on array pointers and fields remain.
  A proven direct index of an ordinary uncaptured local or by-value
  parameter stages its index and clones only the selected record, not all
  rows. Other places, snapshot operations, and operand-order gates are unchanged.
- A direct variadic call can collect plain flat record values in a
  fresh slice or reuse an explicitly spread slice's backing. This keeps
  nil/empty distinctions, value copying and guardrails for ambiguous
  evaluation order. Nested storage-bearing fields and variadic interfaces
  are not implied.
- Fixed-format `%s` can invoke an exact same-package value-receiver
  String method proven to format only scalar receiver projections,
  constants or a certified pure value projection with its own proven
  String method. Diagnostic `%v` additionally accepts fixed arrays of
  such records. General Stringer dispatch and user Formatter/Error
  precedence remain unsupported.
- Private test-file record initializers may use transitively proven
  side-effect-free, bounded construction. Direct typed calls and
  finite range over fresh explicit variadic operands are checked at
  their known lengths. Mutable reads/writes, arbitrary code, cycles,
  unproved index bounds and escaping backing are rejected; this does
  not implement general Go init. The proof still conservatively checks both
  branches of an if/else and the body of a proved empty variadic range;
  a side effect in those dead statements can cause an upfront refusal.
- The qualified `math.Hypot` uses Go 1.26.3 amd64's scaled formula and
  ordering of special values, not platform libm. Its non-NaN results
  and `math.Sqrt` use ordinary IEEE binary64 rounding; NaN payloads
  are out of scope.

### Exact IEEE CRC32 and local named test records in anonymous rows

- The exact `hash/crc32.ChecksumIEEE` adapter reads the supplied shared
  byte-slice window and preserves nil, empty, alias and offset semantics.
  [Its replay](scripts/verify/verify-checksum-ieee.sh) compares 1,027 Go/Rust results per
  Rust profile. Generic `hash.Hash32` values and custom tables are not
  implied by this adapter.
- An anonymous test row may contain a method-free flat named record
  declared in the surrounding test. Its Rust row takes that named type
  as a type parameter; the original declaration still owns the name and
  layout in the block. Same-spelled local declarations in different
  scopes do not share identity. Nonflat local records are refused.
- The complete upstream `easy-func/string/crc32` package translates from
  both unchanged files and [replays](scripts/verify/verify-easy-crc32.sh) its original
  test and all six synchronous subtests. An independent raw-byte
  string corpus compares 1,039 checksums per profile.

### Stateful I/O fields and fixed-array bit updates

- A simple assignment may replace a direct `io.Reader` or `io.Writer`
  field of a supported named struct pointer. Each locally boxed receiver
  in that whole translated graph must be structurally leaf-owned: no
  owner pointer, interface, or mutable owner graph can be retained by
  it. Existing interface aliases still reference their original
  receivers. Possible backreferences and aggregate/parallel stores
  remain refused.
- An addressable integer array field can be shifted or bitwise-updated
  at a constant in-bounds slot. Counts are unsigned or known
  nonnegative constants. The RHS cannot call a callback or introduce
  an independent trap, and the update touches the backing that
  existing slices already share. [Replay](scripts/verify/verify-leaf-io-array.sh)
  covers 133 output records per Rust profile, including narrow signed
  and unsigned shifts, typed nil, count+EOF and independent rejection
  of a cycle and an effectful operand.

### Aliased bytes.Buffer views and the bit-stream package

- The concrete `bytes.Buffer.Bytes` adapter selects an alias-preserving
  Slice-backed runtime with the pinned heap profile. A returned view
  directly shares the unread backing. The typed receiver can come from an
  imported factory without the caller importing bytes. Immediate view
  writes, nil versus empty, cap after a partial read, reslice, slide and
  growth follow Go.
  This is not an ABI guarantee after a Buffer modification invalidates
  the view. General shared-seed writer graphs remain refused; the
  analyzed default constructors and literal nil seed are supported.
  In this graph a dynamic string-to-byte conversion must stop at a
  proved contents-only consumer, not escape as capacity-bearing storage.
  Use an explicit make and copy when the capacity is part of the contract.
  The same typed operand-order guard applies to live-Buffer graphs through
  ordinary helpers and boxed I/O as well as concrete method calls.
- Test diagnostics admit exact byte list/text/hex and bounded constant
  unsigned binary widths. Global literal `fmt.Errorf` values retain
  identity; dynamic formatting and wrapping in global initializers
  remain outside this subset.
- [Original bitstream replay](scripts/verify/verify-bitstream.sh) verifies both original
  file mappings, six native tests, 708 independent cases per profile,
  two failure controls, exact Bytes operand order and scoped refusals.

### Owned byte buffers and Go rune whitespace

- Local zero-value `bytes.Buffer` declarations retain a single addressable
  object per binding, including grouped declarations and shared pointer
  handles. Copying a Buffer by value is not implemented. Concrete
  buffers admit `Len`, `WriteRune`, `Reset` and `WriteTo` into an exact
  concrete Buffer, not an arbitrary runtime writer. Without live views,
  direct transfer borrows the source range without a temporary. A
  self-transfer reports the original unread byte count and leaves
  the object empty.
- A fresh `make([]byte, 0, n)` may supply `bytes.NewBuffer` directly or
  through a single-use local in the immediately adjacent statement.
  Ownership is proven on resolved Go variables before emission. This
  creates the reserved empty backing directly. Shared/read-only seeds
  still use the existing representation, and mixed graphs with an
  unproved seed and a mutable buffer operation are refused. The Buffer
  `Cap` method and arbitrary Writer dispatch through `WriteTo` are not
  supplied.
- In a graph using concrete live views, these same pointer operations
  use the pinned Slice-backed storage. `WriteRune` reserves four bytes
  for non-ASCII runes before shortening, `Reset` keeps backing capacity,
  and exact self-transfer performs the write before reset so a later
  fresh view sees the correct capacity. Proven exclusive terminal
  value-local `Bytes` is still a separate representation.
  [Mixed replay](scripts/verify/verify-live-buffer-wordwrap-mix.sh) checks both in one
  crate and rejects an ambiguous dual-use variable.
- `unicode.IsSpace` uses Go's White_Space set, not the host library's
  locale or Unicode behavior. [The buffer replay](scripts/verify/verify-byte-buffer-flow.sh)
  covers byte/rune copying, nil targets, handle and backing aliases and
  all Unicode scalar codepoint candidates, including surrogate exclusions.
- [The operand-order replay](scripts/verify/verify-buffer-order.sh) checks nested and
  enclosing argument evaluation for the new buffered-I/O and whitespace
  operations. Explicitly staged traps preserve prior effects; ambiguous
  unsequenced forms are refused.
- Both source and tests in `github.com/mitchellh/go-wordwrap` v1.0.1 are
  unchanged. [The package replay](scripts/verify/verify-wordwrap.sh) runs the original
  unit test in Go-free Rust and compares 2,129 public results per
  profile, including malformed UTF-8 and unsigned width boundaries.

### Unchanged Armon byte ring

The complete pinned `github.com/armon/circbuf` package and all eight
original tests translate using existing slice and record support.
[Independent replay](docs/qualification/CIRCBUF-REPLAY.md) distinguishes live short/aligned
views from wrapped snapshots, preserves ordered overlapping copies, and
compares 130 public observations per Rust profile. This is new coverage on
existing compiler code, not general `bytes.Buffer` or any new I/O capability.

### Readonly integer transition tables and exact UTF-8 rune counts

- Private package literals can hold dense `[][N]int` rows or
  `map[[N]int][M]int` transitions for fixed widths 1–32. Row index, length
  and capacity, exact array-key lookup and comma-ok are supported. Arrays
  are independent value copies. Immutable tables cannot escape or be
  mutated. Missing keys return zero with false; duplicate valid literal
  keys retain the final Go row. Rust uses static rows and native match
  arms, not a mutable synthetic Go map.
- `unicode/utf8.RuneCountInString` counts every malformed byte as one
  RuneError, using the same decoder as Go string range. It does not copy
  the input. [The replay](scripts/verify/verify-static-int-tables.sh) compares 1,177
  signed bounds, lookup, ownership and UTF-8 observations per native
  profile. This does not implement dynamic array-key maps, package
  initialization effects or writable global arrays.

### Rune–string conversions

An exact builtin byte or rune converts to one Unicode scalar, replacing
invalid rune values with RuneError. Conversion of a typed `[]rune` reads
its current window and returns a separate immutable string. Neither
operation changes allocation or capacity rules for subsequent string-to-byte
conversion. [Rune replay](scripts/verify/verify-rune-text.sh) checks 282 observations per
native profile, retained aliases, invalid values and scope refusals.

### Explicit no-inline heap profile for escaping rune-byte results

The opt-in `go1.26.3-linux-amd64-v1-heap-noinline` profile on a selected
package allows the exact direct single-return `[]byte(string([]rune))`
shape in ordinary functions. The returned bytes have independent
storage and the pinned Go heap size-class capacity, including zero
spare bytes. It does not extend that proof to local conversions, tuple
returns or arbitrary dynamic strings, and it leaves the existing profile
unchanged. [Uniseg replay](docs/qualification/UNISEG-REPLAY.md) exercises it on the actual
unchanged Unicode engine and checks the default-profile refusal.

### Ordered Go examples and nested rune test tables

The original Uniseg v0.2.0 test file contains eight unit tests, an ordered
stdout Example, and 622 conformance rows. [Its full replay](docs/qualification/UNISEG-REPLAY.md)
checks the original Output comment from executed Rust stdout using Go's
whitespace trim. The capture is test-only and supports the exact existing
stdout adapter plus discarded direct fmt.Printf with unadorned %d/%x/%s/%%.
Unordered or ordinarily called Example roots fail explicitly. The private
constant nested rune tables permit read-only ranges and proven projections;
their backing cannot escape or be written through a row. Test-only nested
rune append preserves Go's 24-byte scanning header capacity model.

The new rune and static-table adapters, lexical loop labels, and native rune
test/example forms also activate the existing prepublication capacity check.
A dynamic string-to-byte conversion must have a proved contents-only use or
explicit writable storage when capacity can be observed. A selected no-inline
profile alone does not broaden the proof. [The isolated replay](scripts/verify/verify-uniseg-byte-capacity.sh)
checks the routes independently and keeps ordinary legacy scopes unchanged.

For rune text and rune counts, explicitly stage sibling operands when a Go
call can precede a bounds or arithmetic trap that Rust would evaluate first.
A conversion is not a call that orders its arguments; an actual call still
orders its required arguments before the next lexical call. Captured Example
`fmt.Println` checks its arguments too; formatted Example and test
diagnostics already use the checked formatter. [Operand-order replay](scripts/verify/verify-uniseg-operand-order.sh)
checks those distinctions against pinned Go and native Rust.

### Pointers to addressable fixed scalar array fields

- A positive-length fixed integer or bool array field of an admitted local
  named record may be addressed with `&r.Field`. Exact pointers share the
  field's backing with existing slices; pointer copies do not copy the
  elements. An array value and a copied record still get separate values.
  A copied pointer keeps its field alive after the containing record leaves
  scope, and writing a replacement array updates existing views.
- Admitted pointer operations are copying, nil comparison, typed local
  arguments/results, indexing, slicing, simple indexed stores and parallel
  stores through the same local pointer with constant indices. An
  address-taken value receiver with direct array fields gets its own local
  slot, not a pointer into the caller's original. Arbitrary array addresses,
  retention behind record fields, non-nil pointer comparison and
  per-iteration address capture are not lowered.
- [Pointer replay](scripts/verify/verify-array-pointers.sh) compares aliasing, isolated
  receiver copies, escaped backing, and nil/bounds side-effect order in both
  Rust profiles, and detects a detached backing.

### Typed checksum comparison workloads
- A private, nonescaping short local can hold the exact
  `hash/crc32.MakeTable(0)` table for `Checksum`. Inline zero tables and
  direct nil table operands also work. The polynomial-zero table is
  all zeros; its checksum depends on length, and Go only dereferences
  a nil table when it consumes a byte. This is separate from
  `ChecksumIEEE` and adds no general CRC table/manipulation API.
- A short local originating at exact `hash/fnv.New32()` has concrete
  FNV-1 state and supports `Write`, `Sum32`, and `Reset`. Writes read
  the current byte window without escaping it, return its count and
  nil, and nil data leaves state unchanged. Neither adapter adds
  arbitrary hash interfaces, captures, rebinding, or method values.
- Scoped checksums and native test formatting of builtin unsigned integers
  with `%x` activate the existing dynamic string-to-byte capacity check for
  the selected graph. Direct checksum byte operands still qualify as
  contents-only; neither checksum reads beyond their logical length.
  [Capacity replay](scripts/verify/verify-scoped-checksum-capacity.sh) checks both checksum
  modes and the formatter independently.
- [Replay](scripts/verify/verify-scoped-checksums.sh) compares 2,664 rows per Rust
  profile, both fixed-count workload shapes, and exact ordering and
  scope controls. These are correctness replays, not speed comparisons.

### Pinned native facts for test-only dynamic byte conversions

- Explicit `--test-byte-capacity` with `--tests include`, a local module
  package and the pinned heap profile permits direct, single-line conversions
  of an unmodified test range value or its direct string field. It never
  applies to ordinary production functions, test helper calls, escaping casts,
  or ambiguous native inline/position facts. The default compiler still
  refuses newly reachable unmodeled string-byte capacity.
- An offline native Go test build (no execution) checks `-m=1` against the
  actual typed original site. It compiles a private snapshot of the captured
  module metadata and selected Go source files, and matches diagnostics by
  original module-relative position. The local graph may import the pinned
  standard library, not external or vendored modules. Allocator and compiler
  rules are fingerprinted. The two certified Rust modes implement a
  zero-copy-classified length cap, or the nonescaping Go temporary's cap 32
  through length 32 and rounded heap cap thereafter. Returned byte values
  remain non-nil for empty inputs. Their allocation placement and copy speed
  are not claimed to match Go.
- [Independent replay](scripts/verify/verify-compiler-test-byte-capacity.sh) exercises
  lengths 0/1/32/33, slice aliases and unmodified original strings; mismatched
  or duplicate diagnostics, an escaping conversion, production leaks and
  the lack of the opt-in fail closed. The compile-only facts are not needed
  to run the generated Cargo output.

### Capacity checks in newly admitted external workload graphs

A projected external test fixture or an external fixed-count workload activates
the normal capacity guard across its selected graph, including ordinary imported
helpers. The specific escaped fixture initializer with a proved heap capacity
and conversions whose consumers can only read logical bytes remain supported.
[Native replay](scripts/verify/verify-external-byte-capacity.sh) checks both refusal paths and
a length-only control. Same-package benchmark replay is unchanged.

### Closed scalar method interfaces and float field updates

- An original named interface with direct methods of built-in integer,
  bool, and binary64 shapes (nonvariadic, up to one result) gets a Rust
  tagged sum of the exact direct pointer implementations boxed in the
  selected graph. Boxes share existing mutable record pointers; copies
  preserve identity, and an interface containing a typed nil pointer is
  distinct from a nil interface. No new heap allocation is required to
  box an already allocated pointer.
- Admitted receivers are production-defined flat scalar records, and the
  shared dispatch can target only production-defined pointer methods.
  [Method ownership replay](scripts/verify/verify-scalar-interface-test-methods.sh)
  distinguishes test-only methods from production methods boxed by tests.
  Direct calls, local/argument/result copies, and comparison with nil work. This
  is not general Go interface support: embedding, arbitrary function
  values, assertions, comparison with a non-nil interface or cross-
  interface boxing, and retained interfaces in aggregate fields fail
  closed. Pointer field updates also admit binary64 `+=`, `-=`, `*=`,
  and `/=` with the existing evaluation and target profile.
- The new modes preserve native receiver/argument evaluation before
  a nil-interface check. [Replay](scripts/verify/verify-scalar-interfaces.sh) checks
  typed nil and alias behavior, exact floating bits, and rejects pinned
  Go side-effect-before-trap sequences, including through ordinary
  helpers. Cases that need a guessed ordering still fail closed.

- **Stock `math/bits` production** (Go 1.26.3/Linux amd64 v1, all 49 original
  functions): structured native Rust payloads for the pinned zero/overflow
  runtime errors. [Production and caller replay](docs/qualification/STOCK-MATH-BITS-REPLAY.md).
  General linker aliases and Go recovery patterns are not admitted.
  In a separate selection one unchanged original example file now passes
  [28 of 62 original roots](docs/qualification/STOCK-MATH-BITS-REPLAY.md) in both native modes.
  This admits one exact rebuilt fmt edge, not the whole mixed suite.

- **Stock slash `path` production:** both original Go 1.26.3 files under the
  pinned heap profile, using typed raw-byte searches and UTF-8 rune decoding.
  [18,461 comparisons and all eight original ordered Examples](docs/qualification/STOCK-PATH-REPLAY.md),
  including the original table values and default error identity. The
  original units and benchmarks are not yet native, and the native error
  sentinel binding remains read-only.
- **Ordered Example stdout:** unadorned `%q` for built-in strings, and a
  standalone `fmt.Println` with exactly one `(bool, error)` producer in the
  plain-error profile. The producer runs once; returned errors are not
  raised. This is not general Go formatter or tuple support.

- **Stock UTF-16 production** (Go 1.26.3/Linux amd64 v1, pinned heap profile):
  all seven exports from unchanged `unicode/utf16/utf16.go`. [Go-free replay](docs/qualification/STOCK-UTF16-REPLAY.md)
  checks malformed surrogates, aliasing and capacities; original tests still run in Go only.

- **Stock endian helpers** (Go 1.26.3/Linux amd64 v1, pinned heap profile):
  all 18 exports of unchanged `internal/byteorder`, including its early bounds
  check before a store and exact append behavior. [Native replay](docs/qualification/STOCK-BYTEORDER-REPLAY.md).

- **Natural sorting (`fvbommel/sortorder`, pinned edc3fa94):** complete
  production translation from both unchanged Go files using native Rust
  ordering for typed `cmp.Compare` byte calls. [73,984 native API
  comparisons per profile and exhaustive byte controls](docs/qualification/SORTORDER-REPLAY.md).
  [All four unchanged original tests](docs/qualification/SORTORDER-UNITS-REPLAY.md) also
  pass in Go-free Rust debug/release; their four benchmark roots are
  explicitly omitted and no benchmark timing is asserted.

- **Levenshtein v1.0.2:** unchanged production and both original ASCII/Unicode
  tests run in Go-free Rust debug and release. [68,368 independent raw-byte
  pairs/profile](docs/qualification/LEVENSHTEIN-V102-REPLAY.md), exact counted local slice reads,
  and proved contents-only rune conversion. The benchmark is excluded.

- [Stock Path semantic replay](docs/qualification/STOCK-PATH-UNITS-REPLAY.md) emits both unchanged production sources and all three original test files. Eight semantic units and eight stdout examples pass in Go-free Rust debug and release. The Go-only allocation root is explicitly omitted with a source-identified receipt; neither that unit nor the two benchmarks is counted as native. Test-only additions admit checked read-only string spreads, stable exact error rows, and bare alternate quotes of builtin strings.

- [Stock coverage ULEB128 replay](docs/qualification/STOCK-COVERAGE-ULEB128-REPLAY.md) qualifies the package's only unchanged Go production file and sole public API: 24,626 canonical byte, capacity, and backing-alias records per Go-free Rust profile. No original tests exist; this is behavior parity, not a timing comparison.

- [Go LevelDB Bloom filter replay](docs/qualification/LEVELDB-BLOOM-REPLAY.md): the complete
  original package and all three unchanged original tests in native Rust.
  Identical named-slice casts preserve the shared header; checked named
  byte snapshots and Go amd64 `float64→uint32` retain their exact semantics.

- [Original stock Hex units](docs/qualification/STOCK-HEX-UNITS-REPLAY.md): six unchanged decoder, error and dumper units pass in Go-free Rust debug/release. Typed private byte fixtures and copied error values enable these roots; six other original units remain explicitly unqualified.

- [Original TreeDB MVCC units](docs/qualification/TREEDB-MVCC-UNITS-REPLAY.md): five unchanged native tests cover range membership, maximum key size, extreme-timestamp order, failed append preservation and namespace rejection. A typed native `bytes.Compare` adapter matches 682 independent cases/profile. This is a selected test view, not native Go leak-harness coverage.

- [strcase v0.1.0](docs/qualification/STRCASE-V010-REPLAY.md): all six original source and test
  files, 10 unchanged semantic units, and byte parity across all nine
  exports. Ten benchmarks and the two private benchmark-only helpers
  remain outside the native replay and are identified in its receipt.
- [Bounded endian reads](docs/qualification/BOUNDED-ENDIAN-REPLAY.md): an exact local byte header
  with a dominating bounds probe or fixed-length guard can combine checked
  standard endian loads in one expression. Rebindings, branch merges and
  unknown bounds continue to fail closed. The TreeDB-shaped replay checks
  6,176 records in Go-free Rust debug and release.


- **PostgreSQL wire integer writer (`jackc/pgio`, pinned 8d9c2a3):**
  full unchanged production and all nine original native Rust unit tests.
  The test-only `reflect.DeepEqual([]byte, []byte)` compares staged live
  windows with exact nil/empty semantics. [Wire replay](docs/qualification/JACKC-PGIO-REPLAY.md).
- **Run-length codec (`kirkegaard/go-rle/pkg/rle`, pinned a429ae7b):**
  unchanged codec and both original tests passed in native Rust debug/release
  with 3,072 exact Go/Rust records per profile. Verification only; no compiler
  delta. [Replay](docs/qualification/GO-RLE-PACKAGE-REPLAY.md).

- **Piecewise interpolation (`chmorgan/piecewiselinear`, pinned 42582719):**
  all three original source files, four unchanged original unit roots and
  32 subtests, plus the upstream stdout Example, pass in Go-free Rust.
  A direct Example `fmt.Println` with builtin binary64 uses the existing
  nearest-even decimal formatter. [Exact replay](docs/qualification/GO-PIECEWISELINEAR-REPLAY.md).
- [Stock platform metadata](docs/qualification/STOCK-PLATFORM-REPLAY.md): both unchanged Go production files translated; private constant record maps and checked public record slices. 492 byte-exact comparisons per native Rust profile; the original generator test is Go-only.
- [String metrics (smetrics)](docs/qualification/SMETRICS-REPLAY.md): all 14 unchanged Go files, seven original unit roots, and 4,096 exact all-API comparisons per Rust profile. Scoped binary64 scalar increments and private value-only pointer fixture tables.

- [Go-Glob](docs/qualification/GO-GLOB-REPLAY.md): both unchanged Go files and four original tests qualify in Rust. Exact direct `strings.Split` and `strings.HasSuffix` are raw-byte compatible, including malformed text.
- [Fixed byte-array stores and modern pgx](docs/qualification/JACKC-PGX-FIXED-STORE.md): all three original pgio production files and the write-only subset remain qualified in native Rust; the full reader and writer run is linked below.

- [Integer-slice header pointers and original min/max heaps](docs/qualification/GO-INT-HEAPS-REPLAY.md): two unchanged packages and original unit suites run native, with 32,768 exact operations per Rust profile and live alias/capacity checks.
- [Stock GODEBUG live table rows](docs/qualification/STOCK-GODEBUGS-REPLAY.md): scoped typed addressing preserves actual record aliases; one unchanged stock production file, 2,384 independent checks/profile and a killed row-copy mutant. Original native tests remain unported.

- [Rendezvous callbacks and field stores](docs/qualification/GO-RENDEZVOUS-REPLAY.md): scoped named unary function handles plus late slice-field stores and same-field bound appends; exact original unit and independent active routing/alias proof.

- [Original pgx reader callback rosters](docs/qualification/JACKC-PGX-READ-CALLBACKS.md): bounded noncapturing unit-test function rosters close all 23 unchanged pgx read and write tests; captured, escaping, and general function-map forms remain unsupported.

- [Portable TreeDB column kernels](docs/qualification/TREEDB-COLSIMD-REPLAY.md): both unchanged `purego` production files and 2,048 independent byte-exact observations per Go-free Rust profile. Maps typed `math/bits.OnesCount64` and `TrailingZeros64` to native Rust. All nine original tests pass in Go; none are claimed native.

- [Stock Go stringslite](docs/qualification/STOCK-STRINGSLITE-REPLAY.md): the complete unchanged production file and 4,096 exact all-API comparisons per Go-free Rust profile. Maps checked bytealg forward/reverse hash and search primitives, without claiming full `strings` or `bytes`.
