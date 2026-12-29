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
specific source spellings. Go 1.26 value-initializing new(expr) samples the
checked initializer once and gives it a fresh typed place; new(T) retains
zero initialization. Contextual named booleans retain the checked type in
nil comparisons and map/assertion comma-ok results. Assignable comparable
array and record values use checked element/field equality, and effect-only
copy preserves actual writes without manufacturing a returned count.
Checked compatible record value conversion copies the actual fields in
the checked order, including compatible types with different field tags;
value fields copy and pointer/slice/map headers retain existing alias
semantics. A covered slice-to-array value conversion copies the first
checked N elements, whereas conversion to an array pointer retains the
sampled actual backing window, shared element identity and nil/non-nil
zero-length distinction. This is not arbitrary pointer reinterpretation
or general fault/recovery/concurrency support. Raw Go strings stay
byte-preserving, including rune range offsets. Conversion from a string to a
rune slice can use the same decoder for direct element reads, length, and
range. The converted slice is a private carrier: observing capacity,
retaining or reslicing the header, and taking or mutating an element place
are outside this scope. Canonical ordinary `unicode/utf8.DecodeRuneInString`
and `DecodeRune` use that same decoder, producing the checked rune and Go
integer width together. Empty input returns RuneError with width zero;
malformed or truncated nonempty input consumes one byte. Byte-slice decoding
samples only its visible first four bytes, never its capacity or full backing
storage; nil and nonnil empty slices both return width zero. The existing stock source and static-initializer proof remains
required; this does not authorize the rest of the UTF-8 package.

Direct calls to `unicode.IsSpace(rune)` use the Latin-1 switch and the
selected range table from Go 1.26.3 on Linux amd64 v1. The provider checks
all five production files, the checked function and its startup dependencies.
It shares the Unicode table decoder with `strings.TrimSpace`. The latter
also checks its ASCII table. The generated predicate compares signed runes
against the derived ranges and requires no host Unicode library.

The same provider supports direct `unicode.IsLetter`, `unicode.IsNumber`
and `unicode.ToLower` calls in ordinary commands and unit tests. It emits
only the selected predicates and mappings from the pinned Go tables.
All four operations can coexist with `strings.ToLower`. The checked client
graph must use Unicode names only in these direct calls. Access to mutable
tables, including aliases through `unicode.Properties` in dormant functions
and tests, prevents admission. At publication the compiler rechecks the
source, call sites and selected tables. Native Go and both Rust profiles
compare membership transitions and case mappings from −1 through 0x110000.

Reachable concrete generic instances and closures are discovered from
typed Go objects and actual type arguments. A single callable ABI
represents direct declarations, method values, function expressions
and captures. Generic caller-local named types preserve their actual
checker identity when passed through another concrete instance; generic
local declarations are instantiated under the owning function's identity.
Concrete generic interface method symbols use the actual selected method
set/signature, including reconstructed anonymous interface methods linked
to their actual original declaration rather than matching spelling alone.
Ordinary concrete method values keep their sampled declaring receiver;
covered constraint method values instead sample the checked concrete type
argument once. A nonidentity receiver projection runs on invocation, after
argument evaluation, including the checked embedded-interface dispatch
path. A zero-path identical receiver uses the equivalent ordinary mode.
This is not a general typed-nil invocation or fault/recovery guarantee.
Callable/capture reachability skips expressions the actual Go checker
proves constant. Canonical checked Go `unsafe.Sizeof`, `Alignof` and
`Offsetof` queries also use the actual target checker's Sizes authority
for concrete generic substitutions without evaluating their operands.
Checked field offsets follow the actual value-embedded field path. The
canonical `unsafe` pseudo-package has no runtime initializer; its local
source import is accepted only after a complete physical checked-source
census of these layout-query uses. This does not admit raw unsafe pointer
or memory operations, foreign linkage, or Rust host-layout inference.
Other nonconstant runtime operands retain their effects. Explicit canonical
`runtime.GOARCH`/`GOOS` target-constant-only imports can also prove their
actual checked values from the same selected pinned target sources and a
complete physical checked-source use census. This is a compile-time fact
receipt, not a runtime operation, initialization waiver, or admission of
other runtime APIs. The common interface carrier retains the nominal dynamic
type and checked declared method set; only demanded concrete method
bodies become adapters. The stock adapter registry owns a limited canonical `fmt`, `errors` and
`io` surface. Ordinary scalar Print/Println and constant validated
Printf/Sprintf directives use raw Go bytes and the shared float formatter.
Ordinary default formatting and unadorned `%v`/`%+v` also cover checked
records, arrays, slices and maps with recursively supported static data.
Maps use the actual typed scalar-key ordering for formatting, independently
of Go range order. Checked ordinary static data also supports plain `%#v`
with actual Go declared-type syntax, nil/empty distinction and the limited
method-free syntax domain. Covered byte slices and arrays use their visible
actual bytes for the admitted plain string, quote, hex and decimal formats.
Unproved custom GoStringer/Formatter, dynamic recursive children and
reflection-sensitive types remain outside this domain. Covered ordinary
visible aggregate children may additionally use an actual checked local
same-type value-receiver Error or String method under the existing total
source proof, with the real sampled child value and Go method priority.
Map key ordering uses actual raw typed keys before rendering, and the
formatter holds no backing borrow while invoking the admitted callback.
Dynamic aggregate children, recursively referenced data, unsupported key
ordering, unproved child methods and visibility-sensitive callback cases
still refuse.
Dynamic formats, arbitrary Formatter methods and retained Printf count/error
results are still explicit limitations. A selected constant-format canonical
`fmt.Errorf` may construct a fresh ordinary error or a fresh single wrapped
error retaining the actual proved sampled cause. `errors.Unwrap` performs
the checked structural single-result method dispatch, including ordinary
absence and canonical error identities; arbitrary multi-wrap, malformed
wrap directives and broader error traversal are not admitted. An implicit
Error or String method must be a proved total direct callback: a checked
constant string return or the exact underlying-string receiver conversion
with actual receiver custody. Promoted methods and callbacks that would
require Go fmt's panic recovery remain unsupported. A direct ordinary
concrete call can now contribute its checked normal interface-result family
by actual result ordinal and sampled formal inputs. A separately proved
immediate callable result edge may likewise use the actual uniquely
dominating ordinary function reference, bound method or literal construction
and exact bound local target. Only identity/no-path concrete receiver values are admitted;
normal formal operands substitute while hidden receiver/capture state
remains unknown. Stored or unknown callable, dynamic dispatch and
constraint/receiver adaptation are not admitted by this proof. Only proved private
nonescaping symbol flow, ordinary boxes and the existing admitted native
error families participate. Bounded private local record-field flow also
tracks actual checked field ordinal paths, record snapshots and proved
local address aliases, with conservative joins. A checked finite by-value
record may also contribute its interface-leaf field family across an
actual direct or independently proved immediate callable result edge.
The analysis substitutes the actual sampled normal record argument leaf
and actual return ordinal/field path, following only checked private
record copies and stores. Named result records remain limited to
unescaped ordinary slots without defer or hidden ownership; unresolved
field values remain Unknown. No pointer/reference aggregate, arbitrary
captured field or projected Errorf wrap-operand permission is implied.
A separately authenticated
synchronous range callback may write an original direct function's named
interface result slot. The family analysis joins its zero value and every
checked reachable owner/callback store, using the actual lexical owner,
exclusive callback construction/use and complete slot-use census. It does
not infer a definite callback execution or final write. Unknown callback
inputs, escaping or unrelated captured storage, deferred result effects,
collection element flow, unknown indirect results, pointer parameters or
returns and unmodeled result/effect sources still refuse at the formatter
boundary rather than guess a dynamic family. An external import
without an actual covered provider still refuses; no arbitrary standard
library initialization is omitted. The limited canonical stock providers
also cover certified binary endian value methods, including their checked
constraint-bound pointer-to-value receiver projection at invocation, and the
selected canonical binary.Uvarint/Varint decoding operations, integer math/bits
counts and the actual word/fixed-width Len family, generic slices.Equal/EqualFunc, the selected strings.Reader
operations (including checked promoted actual receivers), canonical
bytes.Compare/Equal, and the explicit seeded math/rand owner
path (actual Source/Rand state, shared identity, selected methods only).
Global random state, arbitrary custom Source implementations, unrelated
stock APIs and full standard-library support remain outside this scope.
The admitted io provider now checks exact selected/compiled pure-stock
production inventory under the same actual frozen target and records
actual canonical io interface usage, including an interface assertion
without a native call. No general stock import or initialization waiver.
The current sequential-only profile may also use selected canonical stock
sync/atomic uint64 functions and actual projected Int64/Bool methods through
the same typed Place storage. Covered promoted Int64/Bool method values
retain the actual checked sampled declaring pointer and checked embedding
path; the provider does not project the ordinary receiver again. A covered
constraint-selected promoted method value uses the same concrete generic
selection proof, actual satisfying receiver type and original checked
constraint selection, but captures the actual type argument and projects
the checked canonical pointer on invocation. The source still
needs its actual direct stock import; promoted method expressions and
unproved dynamic or cross-package ownership remain outside this scope.
These are ordinary single-thread semantic operations, not concurrent
atomic memory-ordering support or a goroutine
runtime claim. The selected canonical `strconv.ParseUint` operation and
`*strconv.NumError` provider preserve the actual typed result/error ABI,
record field mutations, checked retained Error/Unwrap method values and
canonical ErrRange/ErrSyntax identity. The selected Reader and NumError
constraint-bound operations also use the actual checked native method site,
retaining the submitted receiver and projecting the checked declaring
pointer on invocation. Their existing import authorities remain required.
The selected unpromoted Error/Unwrap
methods can also use a proved actual source factory's explicit canonical
`*strconv.NumError` result type across a local package boundary. The
operation receipt retains the actual checked bound method and sampled
pointer, while the startup receipt names the declaring source package's
actual stock import edge rather than manufacturing a caller import.
Direct free functions, sentinels and other unproved native receiver
exposures retain their existing restrictions. Current ordinary positive
qualification covers a valid parse and explicit live exported record
operations, not parser-fault, implicit formatter or general strconv
behavior. The selected canonical `cmp.Less` and `cmp.Compare` operations
use their actual concrete generic scalar types and checked callable
signatures, including the Go NaN/signed-zero comparison order. A separate
no-work startup receipt may cover actual direct imports of an independently
authenticated pure stock package (currently `cmp`), including a type-only
import. It checks the complete selected physical source inventory and the
absence of package variables, init functions, foreign linkage and direct
dependencies; this receipt grants no other stock callable or global
operation. A real prepared stock initialization action separately
accounts for the selected `iter` private `new(int)` payload boxed into
`any` and retained in its private slot; actual selected dependency edges
schedule it before the first dependent source package. Checked canonical
`iter.Seq`/`Seq2` type uses may share the ordinary push callable ABI,
without admitting coroutine operations. Selected `strings.SplitSeq`
returns the actual shared stateful push callable (not an eager split),
and selected `slices.Collect` samples the actual synchronous iterator
with per-yield append under the existing explicit Go heap-growth profile.
Under the ordinary profile, an independently authenticated whole-use
receipt can admit a Collect result only when its capacity and spare
backing tail are not observable. The proof follows same-element private
slice headers, nil/length and length-bounded element access, range and
separately proved terminal aggregate formatting. It rejects capacity
queries, reslicing, append, address/escape and unknown observers. The
existing growth algorithm then uses authenticated selected target table
data as one valid capacity policy; this does not predict the native Go
compiler's default stack/heap capacity. The explicit heap profile and
its capacity-sensitive use remain unchanged.
Selected canonical `slices.SortFunc` uses the pinned Go comparator-driven
sorting algorithm on the actual live slice backing and samples operands
for each real comparator invocation before swapping actual elements. Its
native source and shared Go license are independently authenticated, and
its selected dependency uses the same real iter startup action. No
stable-sort, concurrent-visibility, or performance claim is implied.
`iter.Pull`/`Pull2`, unproved native operations and other unmodeled
startup/state remain unsupported. A separate positive receipt verifier can audit an
already successful ordinary author replay using its unchanged original
verifier, frozen source snapshot, independently selected native Go
metadata and physical stock source hashes. The selected positive case
supplies the exact expected receipt package path(s) and requires every
actual local direct-import edge, including type-only imports. This
metadata proof does not rerun the Go or Rust program, modify the original
historical verifier, or establish negative/failure behavior.

The command entry executes checked package initialization order, actual
prepared stock startup actions and original init functions before main. The first shared memory ABI targets Go linux/amd64. The typed front end
uses each actual checked source-file language version: Go 1.22 and later
refresh the appropriate declaration loop cells, earlier Go versions reuse
their original cell. Checked Go 1.21+ min/max sample the actual operands
in their typed evaluation order and preserve the selected integer, byte
string or floating-point semantics. The selected stock formatter and testing runtime use
the pinned Go 1.26.3 toolchain and source semantics. Observable growing-append capacity
requires the explicit existing pinned heap profile:

```sh
go2rust translate --backend typed-ir --source ./my-module --package . \
  --tests omit --append-profile go1.26.3-linux-amd64-v1-heap \
  --out ./new-rust-directory --postprocess none
```

The differential runner accepts the same optional append profile, using
the corresponding actual Go heap-oracle compiler flag. Without it, a
growing append operation is not silently lowered with an approximate
Rust growth rule. Growing append has a pinned heap-capacity profile; implementation-specific
capacity choices (such as string-to-slice conversion storage) are not a
universal pinned-capacity promise. Generic library initialization wrappers,
embedded data, foreign code, concurrency, and full Go panic/recover,
full standard library and full numeric formatting remain explicit
limitations. Checked Go 1.23+ synchronous function ranges with zero,
one or two yield values use an actual captured body callback, returning
true to continue or false for a local break. Checked labels within the
same lexical callback (including local goto and labeled loops/switch), and
break/continue to its own range label, retain the actual local control
frame. An ordinary early return inside a synchronous range callback
stores the checked return values in the original lexical function's typed
result slots and propagates a false continuation through the actual nested
iterators. The owner returns only after the iterator calls finish, preserving
ordinary iterator defers and the owner's named result cells through its own
deferred epilogue. Ordinary deferred calls in a synchronous range body
sample their actual arguments and callable at the source registration site
but register on the original lexical function's defer queue. Nested
synthetic callbacks share that owner without owning or draining the queue;
actual iterator calls keep their own deferred epilogues. The lexical owner
runs its accumulated LIFO calls after ordinary return (including an early
return through synchronous ranges). Cross-callback/nonlocal goto, labels
outside the current frame, escaping callback behavior and full panic/recover
control remain outside this scope. Ordinary deferred calls capture actual evaluated
arguments/callable and run LIFO on normal return or the distinct testing
Goexit control transfer; unnamed values are staged before LIFO and named
slots read afterward. Canonical deferred `clear`, `copy` and `delete` use
that same LIFO queue and the actual effect-only memory operations: the
headers and key/argument values are sampled at registration, but the
captured source backing is read at deferred copy execution. A checked
ordinary builtin call with a sole nonspread value-producing tuple argument
samples that tuple once before the same checked operand conversions, for
both immediate and admitted deferred operations. A separately proved
actual deferred canonical `fmt.Print`/`fmt.Println` site may retain a
fresh sampled pack of supported by-value scalars or nil and format it
only at normal LIFO execution. The planner binds the original deferred
site and actual stock instance, and no immediate provider receipt alone
grants that delayed operation. Mutable or forwarded packs, callback or
aggregate arguments, other deferred external providers, type/spread
forms beyond the existing scope and panic/recovery control remain
unsupported. The current positive qualification scope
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

## Original Go Test package route

```sh
go2rust translate --backend typed-ir --source ./my-module --package . \
  --tests unit --out ./new-rust-tests --postprocess none
cd ./new-rust-tests
cargo test --locked --offline --test original_go
```

The test route uses actual Go test-package metadata, not registered
fixture names. It type checks the actual augmented same-package and
external-test variants under one canonical logical Go package identity
each. Original production and `_test.go` source files retain separate
Rust counterparts. Every original checked Test declaration matching
Go's test convention and actual canonical `*testing.T` signature becomes
a concrete root. A custom TestMain, parallel tests, Examples, benchmarks
and fuzzing are not silently treated as ordinary unit tests.

Commands and original unit tests check the same dependency-first package
order before emitting initialization. Each source package initializes once
per binary, including the augmented same-package and external test variants.
When two source initializers can run in either order, the ordinary loader
reads the selected Go exports with the pinned SDK's `go tool nm`. It uses
the linker's task names, stock dependencies and separate runtime root to
determine which initializer runs first. This includes packages that only
forward a dependency. The compiler then checks the order against the
original source owners before writing Rust. A single dependency chain
already fixes the relative order and needs no export inspection.
Direct calls to checked stock `fmt` declarations used only in a command's
`main` can establish its import without making the command a test root.
For a direct command-only `os.Exit`, the same importer must already own
the pinned `fmt` dependency on `os`. Calls reachable from tests still face
the ordinary restrictions. A blank import or an unused helper alone cannot
authorize startup. Unproved dynamic calls and foreign initialization still
stop translation before publication.

The generated sequential Cargo test target has `harness = false`,
because the current single-thread Go runtime shares real package globals
and initialization across the original root order. Actual `testing.T`
state and synchronous Run callbacks share the common language/runtime
representation; discarding Run's bool result still invokes and records the
actual child. Ordinary test-local Cleanup callbacks are sampled at
registration and run LIFO after the body/defers and synchronous children,
including ordinary callbacks registered while cleaning up. Full Go
panic/recover and unmodeled cleanup control (such as running a child
during cleanup) remain outside this scope. Failures and skips retain
existing distinct Goexit/deferred control, not fake success.

The generic replay driver accepts `--tests unit`. It compares actual
native Go ordered root/subtest run and completion events with the
generated Rust harness's live Suite event ledger, including actual
original source/symbol bindings and direct rustc dependency receipts.
Raw testing-framework output and logs are retained; format/timing
decoration is not claimed byte-identical. Test roles, roots and the exact
stock testing provider profile are recorded separately.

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
receipts. It accepts arbitrary local command or original unit-test module paths,
with no compiler-side fixture matching:

```sh
python3 scripts/verify/verify-typed-ir.py --binary ./go2rust \
  --source ./my-module --package . --evidence ./new-evidence
```

### Bounded string repetition

For one ordinary source package on the pinned Linux amd64 profile, a
direct checked `strings.Repeat` can use a constant string and constant
nonnegative count. The compiler checks the selected SDK, call identity,
constant values and physical operands again before emission. Each count
and input is bounded by 1,048,576, with at most 1 MiB of repeated bytes
summed across selected instructions. The limit counts call sites once,
regardless of runtime loop iterations. Rust repeats the original bytes
at runtime, including NUL and invalid UTF-8.

Ordinary commands and original unit tests can use `strings.Index` on
runtime strings. It returns a byte offset, including for NUL and invalid
UTF-8. Units can combine it with bounded repetition and
`strings.ToLower`. Lowercasing uses the selected Go Unicode tables,
including replacements for invalid UTF-8. Each operation
requires its own selected source and checked call. The compiler rechecks
the original test declarations, target and SDK before publishing.
The unit path covers one source package. Sibling packages still require
a startup ordering proof. Other string operations are outside this
extension. The constant and direct-call limits apply to repetition.

### Checked string replacement

An ordinary Linux amd64 command or original unit suite in one source
package can use direct canonical `strings.Replace` and `strings.ReplaceAll`.
The compiler checks the pinned Go 1.26.3 source, including the selected
UTF-8 dependencies and the wrapper's exact delegation. It rechecks the
complete source-use census, the concrete target and operands in evaluation
order, and the replacement runtime asset before publishing. Function
values and other string operations still require their own authority.

Replacement matches literal byte sequences left to right without overlap.
Zero skips replacement, every negative count means unlimited, and an
empty pattern matches at the start and after each Go-decoded rune.
Malformed UTF-8 advances one byte and remains in the output. The Rust
runtime checks the result size before allocating the exact output buffer.
It uses the existing owned byte-string carrier, so returning an unchanged
result copies those bytes. Graphs without replacement emit no replacement
runtime module.

### Checked string whitespace trimming

Ordinary Linux amd64 commands and original unit suites in one source package
can call the canonical `strings.TrimSpace` directly. The compiler verifies the
selected Go 1.26.3 strings dependency closure and private initialization. It
checks the ASCII bitmap, Unicode White_Space property and both UTF-8 decoders
against the same pinned sources used by the archive lexical proof. The direct
call and its concrete string operand must rejoin the original source and IR
before emission. An explicit `string(data[lo:hi])` operand can use a checked
local byte-slice descriptor and sampled integer bounds. The existing slice
operation checks bounds before the string conversion copies the bytes.

The generated helper scans the two ends using Go rune decoding and returns
an owned copy of the retained byte range. Interior bytes, including malformed
UTF-8, are preserved exactly. The helper makes one copy of a nonempty result
and allocates nothing for an empty result. The ordinary byte-slice conversion
and any later string value copies retain their existing costs. This module
is emitted only for an active, checked `TrimSpace` call. Retained function
values and caller-supplied trim predicates require independent authority.

### Checked string splitting

Ordinary Linux amd64 commands and original unit suites in one source package
can call the canonical `strings.Split` directly. The compiler verifies the
selected Go 1.26.3 strings closure, the wrapper's exact `genSplit` delegation,
and the UTF-8 dependency. It binds the concrete `[]string` result and both
sampled operands to the original call. The final source and IR census is
rechecked before publication. The same unit graph can include direct
`strings.SplitN` calls when it has an active checked `Split` site and both
wrappers pass these checks.

Splitting uses the existing checked byte and rune paths. Nonempty separators
match exact bytes without overlap. An empty separator splits by Go-decoded
rune, preserving each byte of malformed UTF-8. The result uses ordinary Go
slice backing with exactly the resulting length and capacity, including a
nonnil empty slice when both inputs are empty. The Rust string carrier copies
each nonempty output field. Assignment of the slice still shares its backing.
Function values, `strings.SplitAfter`, and alternate loaders require independent
authority.

### Checked string joining

Ordinary Linux amd64 commands and original unit suites in one source package
can call the canonical Go 1.26.3 `strings.Join` directly. The compiler checks
the selected declaration, Builder dependencies, original argument producers
and source use census before publication. It accepts checked `[]string`
variables, nil, supported literals and subslices, including the slice
parameter of a local variadic function. Sampled slices retain their headers
while evaluating the separator. Mutations through another alias are visible
when the join reads the sampled backing.

Joining treats the elements and separator as bytes. It computes the pinned
64-bit length and overflow checks before appending any bytes, visits only
visible elements and reserves the output once. Nil and empty slices return
empty strings and a single element returns its bytes directly. Ordinary
slice backing is visited without cloning input strings. Existing projected
array locations can still take snapshots. The fatal length diagnostic
preserves the Go message and process status. General unwind and recovery
from Join overflow require separate qualification. Builder operations,
stored Join function values and alternate source profiles require their own
authority.

## Explicit local manually owned bodies (opt-in)

For an ordinary local command, an explicit manifest can name selected
receiverless nongeneric local Go declarations and their separate Rust
implementations. The original Go sources are still fully checked and
retained as the native reference; package imports and initialization
remain subject to the ordinary compiler's ownership rules. This is not
an automatic fallback on unsupported Go or a package recognizer.

```sh
go2rust translate --backend typed-ir --source ./my-module --package . \
  --tests omit --postprocess none --manual-adapters manual-adapters.json \
  --out ./new-rust-directory
```

The first `go2rust-manual-adapters/v1` manifest schema owns exact local
Go source and provided Rust file SHA-256, function declaration identity
and typed argument modes. Covered direct local bodies have only ordinary
value arguments/owned nonreference results or a borrowed read-only
visible byte-slice input. Actual formal sampling and the ordinary return
are preserved by the typed bridge in the original Go-file counterpart.
The Rust implementation has its own physical source and typed function
pointer ABI wrapper. The first profile rejects retained callables,
methods, generic or variadic manual declarations, named result slots,
external module admission, raw memory operations, original test modes,
append profiles and postprocessing of supplied Rust. A typed read-only
view is not a sandbox or proof of arbitrary Rust effects or behavior.

Only explicit opt-in output includes `go2rust-manual-adapters.json`,
with actual source/declaration/instance and wrapper/implementation hashes,
separate manual body and generated body/operation counts. A manual body
is not automatically generated Go body coverage. The separately qualified
ordinary manual replay retains the immutable original differential
verifier, supplies the explicit manifest on its actual copied source,
then independently checks exact manual source/ABI mapping and both Rust
physical dependency sets. Ordinary differential `RESULT.json` alone is
not sufficient; `MANUAL-RESULT.json` must also pass. No whole-source
transpilation or correctness claim follows from ABI-only compilation.

## Explicit local manual value initializers (v2 opt-in)

The `go2rust-manual-adapters/v2` schema additionally owns selected
local value initializers, not a complete package or its startup effects.
Its nonempty `initializers` list identifies each original checked package,
Go file and SHA-256, nonblank package variable, and separate Rust file and
SHA-256 (`package`, `go_file`, `go_sha256`, `variable`, `rust_file`,
`rust_sha256`). It may also contain ordinary v1-style body entries in
`adapters`. The v1 schema and its body-only replay remain unchanged.

The first initializer route requires a single actual checked global
variable and sole RHS: an immediately invoked no-argument source
function literal with one unnamed owned value result exactly matching
the variable's checked type. Imported or outer runtime value/callable
references and nested callable/concurrent or deferred source control
inside that replacement are outside this first scope. The affected
synthetic package initializer must lower to one straight-line entry
block with its ordinary return. All original checked source, package
imports, dependency-first startup and original `Info.InitOrder` rows
are retained, including ordinary and blank destinations. There is no
source-wide import, unsafe-layout, or other startup waiver.

The explicit supplied Rust code defines a safe no-argument function
returning the generated `Result0` ABI value. Only the selected RHS is
manually owned; its value-producing typed operation and the normal
Store of that single result occur at the actual original ordered row,
to the same original global Place. It remains ordinary live storage
for subsequent Go-derived initializers, functions and writes. The
original source counterpart (which may differ from the file containing
the package initializer function), generated typed wrapper and separate
supplied Rust implementation each remain physically linked. The v2
receipt distinguishes manually supplied initializer actions, mixed
package initializer owners, generated operations and body wrappers;
manual actions are not automatically generated Go source coverage.

For separate ordinary differential and v2 proof verification:

```sh
python3 scripts/verify/verify-typed-ir-manual-initializer.py \
  --binary ./go2rust --source ./my-module --package . \
  --manual-adapters manual-adapters.json --evidence ./new-evidence
```

The original ordinary differential remains unchanged. The isolated v2
verifier checks the actual generated owner and global symbols, original
source/owner counterpart and exact typed value/Store bridge, startup
call order, separate accounting and complete generated source dependency
custody in both Rust profiles. Both `RESULT.json` and the separate
`MANUAL-RESULT.json` must pass. The supplied Rust code is explicit trusted
behavior, not a sandbox or proof of equivalence for arbitrary source.

## Staged local interface demand and direct result-family proof

An actual direct interface invocation can make a local concrete method
body reachable before an outer native format sink needs evidence of its
returned interface values. The compiler first inventories actual typed
interface call sites and the same checked concrete graph. A provisional
inventory supplies only the actual local direct-interface demand roots;
it cannot grant native operations, stock imports, formatter domains or
emission. If new concrete instances or closure bodies appear, the
compiler lowers them and discards that inventory. Only a stable,
revalidated inventory completes the ordinary interface and formatter
proofs and prepares the real stock transaction. Full method-demand
expansion can discover additional roots and repeat the same process;
only the final stable transaction is bound and emitted.

The first direct dynamic result-family proof requires actual finite
sampled receiver types and exact checked local direct method targets,
ordinary sampled arguments and the corresponding concrete result
summaries. A program-wide set of boxed types is not a proof of a site's
actual receiver family. Unknown dynamic receivers, promoted or adapted
receivers, external method targets and unsupported callable/header
flows remain conservative refusals in this analysis. The proof does not
change runtime interface dispatch or provide an arbitrary callback or
source effect grant. Existing static callable, by-value record-family,
ordinary formatter, stock startup and explicit manual ownership proofs
remain separately required.

## Explicit mixed source dispositions for ordinary manual hybrid commands

The opt-in `go2rust-manual-adapters/v3` schema retains the exact
manual body and value-initializer ownership contracts above and adds a
nonempty explicit `omissions` list. Each omitted ordinary declaration
names its selected original package, physical Go file and digest,
function, receiver type (empty for a free function), and pointer
receiver flag. These entries are not code generation, source
rewrites, or automatic declarations of dead code.

For an ordinary command only, after the complete checked
instance/callable graph and dynamic method bindings are stable, the
compiler verifies all existing typed IR and manual bindings. The new
final proof classifies actual checked canonical unsafe source uses
as ordinary checked layout queries, actual manually owned source
regions, or exact explicitly omitted declarations with no reached
instance/capture/ref/dispatch. Active raw unsafe pointer types and
operations remain unsupported; all original source is still checked,
and every other import/startup obligation still applies. No body is
skipped on account of an omission request during graph expansion.
The separate `go2rust-manual-unsafe-regions.json` ledger reports this
classification and actual graph instance count, not automatically
translated declaration count. Omitted source receives no automatic
translation or manual implementation credit.

The independent first mixed-source replay uses the same original
v3 manifest bytes (one manual body and one actual selected
initializer), existing linked bridge accounting and ordered source
initializer proof. It additionally checks an independently parsed
qualified unsafe source syntax/member and original region census
against the actual compiler's checked ledger, the omitted symbol
absence in generated source and both real Cargo prerequisite sets:

```sh
python3 scripts/verify/verify-typed-ir-manual-unsafe-regions.py \
  --binary ./go2rust --source ./my-module --package . \
  --manual-adapters manual-adapters.json --evidence ./new-evidence
```

The separate syntax verifier first supports qualified unsafe imports;
it conservatively refuses syntax that cannot independently prove
the required coverage. The actual Go checker, not that syntax
utility, remains type and graph authority. The v1/v2 checks retain
their existing behavior. This is neither a raw-memory Rust adapter
nor a claim of arbitrary supplied-code semantic equivalence.

## Explicit source-checked closed external manual dependency

The separate ordinary command option `--external-manual-adapters`
selects an explicit source and Rust implementation manifest for a
closed external dependency. In this initial scope, there is one actual
selected external module/package, checked with the pinned Go target
and the same canonical source checker object used by the caller, with
an independent selected export signature check. The original local
source checker, source imports and concrete graph are retained.
External declarations are not materialized as local generated
functions or assigned fictitious local source counterparts.

The initial selected dependency must have no imports, local variable
initialization, explicit init, compiler directives or foreign
selected source; its independent complete startup receipt establishes
that specific no-local-work fact. Manual direct callable authority
is separate and binds the actual checked receiverless function,
sampled ordinary operands and results, selected caller and exact
physical source to the safe generated typed wrapper and explicit
Rust implementation. First ABI includes closed owned scalar/array
values and the same invocation-local readonly visible byte view.
Indirect calls, reference-bearing results, external nominal types,
runtime init effects and native/foreign dependency paths remain
unsupported in this initial scope. The first mode does not combine
with local manual manifests or arbitrary profile/test modes.

For the authored independent first positive, the pinned local
fixture layout constructs a deterministic file-only Go proxy archive.
The normal qualification seeds a fresh isolated module cache from
that proxy with the actual pinned Go tool; all actual native and
translation phases then run offline against the same exact archive,
selected source/module checksum/export metadata and copied source
snapshot. No public proxy, VCS lookup, replace directive, or
substitution for a real third-party module. Separate explicit
external source-startup, manual callable and emitted caller-byte
receipts, plus complete physical Cargo prerequisites, are verified by
the independent external replay. Existing ordinary and local manual
verification remain unchanged. This proves only the closed selected
source boundary, not arbitrary third-party package or startup support.

## Explicit external initialized-value capsule

The next opt-in external manifest schema, `go2rust-external-manual/v2`,
retains actual selected source/caller and Rust ABI ownership but
permits one actual private owned value initializer. The initial
qualified target shape is deliberately closed: one actual local
ordinary command package, its only direct import the selected
external dependency, and that external source package has no imports,
foreign sources, compiler directives or explicit init functions. This
restriction is needed because the existing local-only initialization
order does not prove arbitrary mixed local/external Go task ordering.
No other stock startup effect can interleave in this first state
scope. Broader mixed package scheduling requires a separate actual
dependency and effect ordering proof.

The source contract identifies the exact original checked private
Var, single InitOrder RHS, initialized owned scalar/fixed-array type
and explicitly supplied Rust initializer. The generated state owner
executes that real action once before the first actual importing
local package initializer, storing the actual owned result. Every
explicit supported observer is bound to the same canonical source
declaration and gets an invocation-only immutable reference to that
RootValue inside the typed Rust wrapper; the original checked Go
caller/formal/owned-result ABI and ordinary evaluated SSA inputs are
unchanged. The state-bearing receipt is distinct from a v1
no-local-work startup receipt.

The actual selected external source/export public ordinary free
functions are partitioned into explicit supported observers and
explicit unsupported observer declarations, with source identity and
reason. All live external callable symbols/sites in the final
translated outer graph must use the supported contract. This is not
a claim that a native implementation's unsupported internal
declaration can never be invoked, or that it was translated.
The first positive source capsule has no unrepresented startup
effects: its one actual owned initializer is represented; the
unselected observer API is separately disclosed, receives no
generated/implemented-function credit, and cannot cross the
selected outer IR.

The independent ordinary state replay verifies the same selected
physical external source and local file-only module/cache custody as
v1, actual native/Go-free Rust debug/release behavior, exact startup
root statement before the actual local InitOrder call, typed
initialized state ABI and local snapshot store, all selected caller
byte ranges and both complete physical dependency sets. Its separate
`EXTERNAL-VALUE-POSITIVE-PROOF.json` must pass in addition to the
ordinary differential. Existing v1 and local manual v1/v2/v3 routes
and independent verifier files remain unchanged.

## Explicit local-v3 and external state-v2 coexistence

The combined route is explicit only when both manifest options are
present in the same ordinary typed-IR command. The initial mixed scope
is one actual local main package; it has the same one actual closed
external initialized-value dependency and the canonical Go unsafe
pseudo-import used by a checked local v3 source disposition. The
external v1 closed-source and local earlier manifests do not gain a
coexistence grant, and other real dependencies or multiple local
packages remain outside this bounded scheduling proof.

The original checked local v3 body, initializer and no-live omission
receipts retain their own graph and source identities. The initialized
external provider retains its independent source, explicit supported and
unsupported observer, real startup state and sampled call ABI proof.
Both use the same actual fully bound program/graph. When the actual
original synthetic local initializer contains ordinary external call
sites alongside a manually owned original row, one actual normal
function render captures both the whole ordered row boundaries and the
external invocation byte ranges. Every intersecting external operation
belongs to the unique actual ordinary Info.InitOrder RHS containing its
original checked source call, not the selected manual RHS; the exact
instruction's emitted ranges agree with both receipts. The original
local Store and full source order, and the external owned-value action
before its dependent local InitOrder, remain actual generated work.

The separate authored mixed positive has exact two explicit manifests,
actual ordinary external state observations on opposite sides of a
local manual initializer, a local readonly owned-value body and one
explicit source omission. Its independently built local-file proxy and
selected source/cache proof use the same offline source authority as
previous external cases. The separate
`MANUAL-EXTERNAL-COEXISTENCE-PROOF.json` must qualify actual source,
startup, local v3 and external state receipts, their joint physical
initializer/call-site proof, both complete Rust prerequisite sets and
actual native/Go-free Rust debug/release output. All earlier ordinary
and independent proof cases remain unchanged. This is not yet a
multi-package or whole Go dependency startup claim.

## Dormant checked strings.ToLower source uses

An already active ordinary stock strings provider can prove an additional
direct `strings.ToLower` occurrence when its enclosing private ordinary Go
function is outside the physical graph. The proof starts with functions that
have no checked incoming references in the selected package. It extends to a
callee only after every incoming reference is a checked direct call from a
proved dormant body. The census includes the selected files, initializers and
unit test roots. Retained functions, nested or asynchronous calls, generic
declarations, cycles and missing checked facts cannot supply an edge.

The census authenticates the selected ToLower implementation and its Unicode
and UTF-8 dependencies, with the same checked Unicode client restrictions
as live case projection. The dormant census
grants no import ownership, runtime assets or emitted call. Before publication,
the compiler rechecks the exact sites, caller edges and physical SDK receipt.
