# Go → Rust feature map (v0.14)

The compiler reads Go, type-checks it, and deterministically emits Rust. It
has no model dependency at generation time. This is a subset, not a claim
about arbitrary Go programs. Rejected translations leave no partial output.
Qualified runtime: Linux amd64, Go 1.26.3, Rust 1.93.1; output crates run without Go.

| Area | Supported and tested | Not supported or not validated |
|---|---|---|
| Input and layout | Local module and package closure, one input Go file to one Rust file, Cargo wiring, file hash manifest. Exact package selection from full checkouts. | Arbitrary module dependencies, external tests, build matrix/cgo/assembly, multiple commands in one Cargo project. Selected-package mode emits selected tests, not dependency tests. |
| Values | Integers, bool, byte strings, fixed scalar arrays, named primitive types and methods, value structs, default zeros. | Float/complex, most interfaces, reflection, layout compatibility, general named slice conversions, arrays as fields. |
| Functions | Direct calls/methods, methods on supported struct pointers, tuple/partial results, named and blank result slots, direct scalar variadic calls with preserved spread aliasing. | Generics, arbitrary method expressions/values, interface dispatch, general boxed closures, tuple-fed varargs, defer/recover. |
| Pointers | One shared slot for a supported address-taken struct or named slice local; `&T{…}`, `new(T)`, explicit dereference copy, direct/nested fields and guarded local pointer receiver promotion, nil tests. | Pointer-valued fields, arbitrary address-of field/index, arbitrary pointer arithmetic, nonnil pointer equality, address-taken loop/parameter/result slots, ambiguous read/side-effect mixes. |
| Closures | Fixed-parameter, no-result local closures used only via direct calls; capture bindings may not be reassigned. Inline `sort.Search` predicate has separate restricted support. | Escaping/general closures, captured binding updates, nested local closures. |
| Slices | Nil/empty, shared backing, literal/make, indexed read/write, reslice/copy, nested unnamed slices. Scalar `append` under explicit Go 1.26.3 heap profile; not a universal capacity claim. | Unprofiled append; arbitrary append of nested slices; some compound/parallel writes. |
| Maps | Scalar keys/values, constant literals, make, len, nil, comma-ok, checked assignment order, delete/clear and shared backing after value-copy. | General map iteration, pointer/record/interface keys or values, nonconstant literals, compound/parallel writes, ambiguous order. Constant global map literals can be ranged in source order, one allowed order. |
| Package data | Constant-initialized readonly scalars and flat tables used through admitted operations such as strings.Join and static map range. | Mutable globals, alias escape, dynamic init and init functions. Rust internals are not a stable API. |
| Flow | If/else, basic for/range, switch without tag, loop control, primitive string panic. | Switch tags, select, go/channels, arbitrary labels and deferred work. |
| Library | Narrow fmt.Println, errors.New and string/nil error semantics, UTF-8/JSON v1 validation, byte search, ParseUint 16/16, Big/LittleEndian 16/32/64, strings.Join, sort.Search. | General stdlib, I/O, sync/concurrency, custom errors, error identity, Go fmt method dispatch. |
| Tests and cleanup | Direct same-package unit tests, Fatal, limited Errorf, rustfmt and rustc safe fix. | Fuzz/benchmarks, general testing API, outer-package tests, recovered panic equivalence, perf parity. |

## Real package receipts

- TreeDB `internal/strictjson` at `ef5b689e…`: both source files unchanged; original Go test and generated Rust debug/release tests, 9,050 independent comparisons.
- `golang.org/x/text@v0.34.0/internal/tag`: both files unchanged; both tests pass in Go and Rust debug/release; 66,818 independent comparisons.
- `golang.org/x/text@v0.34.0/internal/stringset`: both files unchanged; original test passes in Go and Rust debug/release; 4,354 independent observations. Duplicate-check mutation fails. Go oracle uses explicit heap profile compiler flags.

Run the per-package verification scripts for receipts, not just cargo check.
See FEATURE-HISTORY.md for earlier versions.

## v0.14 verification additions

- Scalar tagged switches, compile-time local constants, and increment/decrement of admitted integer local array/slice elements.
- Local array slice views share backing with original storage. Whole-array rebind of a viewed array is rejected. Constant global array views are allowed only when consumed without mutation or alias escape.
- Supported error identity uses allocation identity, not equal text. Read-only constant-message sentinel errors and error-valued records are admitted. Record equality with embedded errors is not lowered.
- TreeDB MVCC: complete unchanged production codec at pinned ef5b689e, native Rust debug/release, 53,096 matching independent output records. Explicitly omitted Go test/benchmark/fuzz files from Rust generation; Go still runs them. Default remains to translate tests and fail closed.

### Go coverage buffer replay

- The Go 1.26.3 coverage slicewriter's two original files are pinned and archived unchanged. Both are translated to Rust; the native Rust executable runs the original translated test.
- Direct, nonescaping local test helpers may forward a tracked `*testing.T`. `Helper` has no stack-reporting effect on Rust; supported `Fatalf` records its message and aborts that test. This does not supply Go's runtime `testing` package or parallel test execution. The synchronous `Run` subset is described below.
- Constant-format `fmt.Errorf` supports `%d`, `%s`, `%q`, `%%`, and `%v` on admitted error values. It creates a fresh error; wraps and format directives outside that subset reject.
- Slice allocation with dynamic length/capacity evaluates both operands before applying checks. Host memory exhaustion and panic text are outside parity.

### Go buffered editor replay

- The Go 1.26.3 `cmd/internal/edit` production file and its original test translate file-for-file. The archived crate runs `TestEdit` without Go.
- Local package-level named slices can have direct value methods; slices of named records may contain plain scalar/string fields. Loading a record copies its value; assigning a slice copies its view and shares the backing store. Record append uses the pinned Go amd64 heap profile and Go record size, not Rust size.
- Indexed parallel assignment is limited to a single plain local slice base, without mixed targets or captured header rebinding. Indices and values are evaluated before staged stores; each store performs its bounds check in left-to-right order. The sibling read/call guard still rejects ambiguous alias ordering. Both single and parallel slice stores reject a potentially trapping target expression mixed with a call (for example, `q[1/z]=mark()`). Parallel stores also reject calls mixed with potentially trapping RHS operands; the pinned Go compiler can run those calls before the trap.
- `sort.Stable` accepts only a concrete named slice with direct value methods matching `Len`, `Less`, and `Swap`. The adapter pins Go 1.26.3's insertion sort and symmetric merge, including callback order, not merely the final permutation. General interface values, promoted methods, and pointer adapters are not supported.
- `append([]byte, string...)` preserves raw string bytes. `fmt.Sprintf` accepts the same constant-format subset as the error printer; arbitrary directives, named Stringer dispatch, and exact panic rendering stay outside the claim.

### Binary64 and external Go tests

- Binary64 supports literals, basic arithmetic, comparisons, local scalar compound assignments, and the pinned `math.Floor` adapter. The profile is Go 1.26.3 Linux/amd64 v1 and normal Rust builds for x86_64 Linux. If only tests or their exclusive dependencies use binary64, the target restriction applies only under Rust’s `cfg(test)` and the profile receipt records `test_only`. Constants use Go-rounded bit patterns; runtime signed zeros are retained. The replay compares NaNs by classification, not payload. Float32, dynamic float/integer casts, float map keys and production float formatting are not lowered. Test-only numeric `%v` prints diagnostic values without promising byte-identical Go wording.
- Unnamed records of plain scalar/string fields work as values and slice elements. Helpers are generated once per Go structural identity. Conversions and implicit assignments between distinct named and unnamed records reject rather than pretend the Rust types are interchangeable.
- With an explicit library `--package` and all tests included, an unmodified external `package name_test` with ordinary tests can load as Go's actual external package. A default Rust build does not compile the external test or packages reached only by tests. Mixed internal/external tests, test-recompiled package variants and external harness/init are still rejected. Physical file names determine the output paths even in source with `//line` directives.
- Real-package gate: `verify-geometry.sh <pinned go-geom checkout>` translates the original Go production and external test files; it compares determinant signs with both Go and rational arithmetic. The upstream checkout is supplied by the caller, not redistributed in this repository.

### Direct scalar generic functions

- Private package functions can specialize on exact builtin scalar types at direct, statically typed calls. Both inferred and explicit Go instances use the Go type checker's chosen arguments. One Rust body per concrete instance lives in the original file's Rust counterpart; the receipt lists its Go type arguments. Aliases such as `byte` and `uint8` share an instance, but `int` and `int64` remain distinct even when their Rust storage type is the same.
- This is a closed, first-order subset: functions take named scalar parameters and return at most one scalar. Control flow is limited to local assignments, conditionals, and returns. There is no ABI for exported generics, first-class generic function value, variadic/tuple forwarding, generic record type, or call chain within a generic body. These reject rather than falling through to guessed Rust.
- Specializations used only by selected tests are compiled only under Rust's test configuration. Explicitly omitted files do not create specializations. A separate compile/run replay uses the Go compiler's original #48424 source unchanged; this is a runnable compiler regression, not an upstream `testing.T` package.

### Concrete generic records and read-only record tables

- Private method-free generic structs with scalar and flat named value fields get one concrete Rust record per Go type argument list. Field layout alone does not merge identities: even phantom types preserve their arguments. The type receipt preserves names and test-only scope. Aliases and function signatures that contain these records stay crate-private, including named slice and struct wrappers. Generic aliases/methods, pointer or reference fields, and types depending on unresolved body-local type parameters are outside this slice.
- Private package-level record slices may use literal rows with constant scalar leaves or nested flat value records. Direct range reads are allowed. A direct ordinary call may pass such a table only to an exact slice formal that is used exclusively as a range operand. Mutation, exposure, forwarding, and captured uses are rejected. The range body receives a copied flat row, not a reference into the table.
- The narrow `cmp.Compare` adapter compares built-in Go strings as unsigned bytes. It does not implement floating-point, named types, or general ordered type sets.
- Real production gate: the stock Go 1.26.3 `internal/gover` production file translates unchanged. Native debug/release replay 4,580 malformed, version, prerelease, and large-number cases. Its original tests are archived and run in Go only; they are not yet translated.

### Native Go table-driven test helpers

- Private test-file functions can forward the active `*testing.T` through a single failure cell and receive direct same-package function callbacks of the exact concrete signature. Supported ordinary and generic helpers can range over certified read-only record tables. Separate callbacks stay separate even when they share one generic specialization.
- The test-only `reflect.DeepEqual` adapter compares matching exact scalar or flat value-record types, including private fields and IEEE float comparison. Reference identity, maps, general slice types, interfaces and production reflection are not lowered. Diagnostic `%v` and `%+v` for these supported values do not promise Go's exact diagnostic spelling or user-defined format methods.
- `Errorf` marks the same test failed and continues, `Fatalf` stops that test, and `Helper` supplies no Go stack attribution. Arbitrary function values, captures, nil callbacks, aliases to the active test handle, dynamic test startup and `t.Parallel` stay unsupported.
- The stock `internal/gover` package and all five unmodified tests now translate together (`generated/gover-tests`). All 67 unchanged fixture rows pass in Rust. The separate production-only `generated/gover` replay still demonstrates explicit omit mode and 4,580 differential cases.

### Go command-line quoting and slice header pointers

- [The stock Go 1.26.3 quoting package](upstream/go-quoted) and its [Rust counterparts](generated/quoted/src/ported/cmd/internal/quoted) include both original tests. [Replay](verify-quoted.sh) verifies the input hashes, confirms all 22 subtest callbacks execute, compares 19,155 byte-for-byte Go and Rust observations in both build profiles and detects deliberate implementation and aliasing faults.
- A pointer to an admitted named slice shares an addressable header, not just the backing array. After `old := *p`, stores through `*p` can replace that header without changing `old`; element stores before replacement can still be visible through both views. [Independent controls](verify-slice-headers.sh) cover explicit and implicit pointer receivers, reslicing, nil and non-nil empty values, and RHS evaluation before a nil destination trap.
- Production support includes bytewise `strings.Contains`, integer `%c` with invalid-rune replacement, and constants such as `unicode.MaxASCII`. A blank `flag.Value` witness using a typed nil pointer is checked by Go, not executed. This does not implement the flag parser or general interface dispatch.
- [Synchronous subtests](verify-subtests.sh) accept inline `func(*testing.T)` callbacks with a child failure context. A child fatal error stops only that child, marks its parent failed and lets siblings run. User panics propagate. Unsupported uses include parallel execution, captured parent handles, general callbacks, calls to Run inside non-Run callbacks, and unsequenced sharing of a `Run` result with sibling operands. Test-only string slices can appear in anonymous rows, be compared with `reflect.DeepEqual` (distinguishing nil and empty), and be formatted with `%q` in diagnostics.

### Exact standard readers

- The `io.Reader` and `io.ReaderAt` subset keeps `(n, err)` as two values, including nonzero counts with an error. It accepts the concrete handles from `bytes.NewReader` and `io.NewSectionReader`, and supplies `io.ReadFull` and stable `io.EOF` / `io.ErrUnexpectedEOF` identity.
- Copying a reader shares its position; constructing one over a byte slice keeps the original header and sees changes to its backing bytes. `ReadAt` does not advance the position. A boxed nil pointer is distinct from a nil interface; zero-length and negative-offset behavior follows Go, not Rust's standard I/O traits.
- Handle/type comparisons are supported only against nil. General interface conversions, user-defined Go reader implementations, type assertions, reader fields, broader stdlib I/O and concurrency remain outside this subset. The Rust runtime hooks also accept injected readers for independent replay. See [contract checks](verify-reader-io.sh).

### Go saferio package and layout-only specializations

- The [stock Go 1.26.3 saferio inputs](upstream/go-saferio) are archived unmodified, alongside [both generated Rust counterparts](generated/saferio/src/ported/internal/saferio). [Replay](verify-saferio.sh) checks all 14 original subtest callbacks, 6,644 independent reader records and 267 generic layout records in both debug and release. Controls detect dropped writes and substituting a different error with the same EOF text.
- The supported generic layout subset specializes retained same-package Go call sites where a type is used only to obtain its `unsafe.Sizeof`. It uses the verified Go gc/amd64 size, not Rust's type layout. For `SliceCap`, the three original call-site types are `int`, `int64` and `byte`; `SliceCapWithSize` is still callable from Rust. This does not expose a generic Rust ABI or permit runtime unsafe operations.

### Go mutable byte-slice reader

- [Unmodified Go slicereader inputs](upstream/go-slicereader) and their [file-for-file Rust outputs](generated/slicereader) preserve cursor seeks, little-endian and ULEB128 reads, EOF-adjacent short and zero-length reads, and overlapping caller buffers. [Replay](verify-slicereader.sh) runs the original test and compares 1,120 independent Go observations to each native Rust build profile.
- The exact standard `unsafe.String(&b[0], len(b))` over one local `[]byte` is lowered to an owned byte copy under Go's documented rule that backing bytes cannot change while the returned string exists. The generated Rust contains no unsafe block and preserves arbitrary string bytes and the empty-index trap. Arbitrary pointer construction, mismatched extents, memory mapping, and live mutable string views are not lowered.
- Signed and unsigned pointer-field increments and decrements wrap, preserving aliased cursor state. Supported local integer bitwise compound assignments retain Go's fixed-width type. Indexed compound stores, dynamic unsafe addresses, and general file or writer interfaces are outside this slice.

- Rust copies and slice appends read directly from disjoint backings; overlapping in-place operations still take a snapshot. The immutable byte-string adapter copies original bytes into its owned string once, without an intermediate vector. These optimizations preserve Go slice growth, byte values and length/index traps.
