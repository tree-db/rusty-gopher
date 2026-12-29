# Consume a selected initialized Go library from Rust

Rusty Gopher's ordinary typed-IR backend can emit a **Rust library crate**, not just a translated command. This is an explicit selected-API mode for a checked local Go package. It is not a general-purpose Go FFI or a promise that every package can be translated.

Use the supported Go 1.26.3, Linux amd64 and Rust 1.93.1 profile. The compiler checks the selected package, reachable local dependencies and package initialization before emitting the Rust crate. Unsupported shapes or effects are refused instead of exposing a guessed public API.

## Run the original tests with the library

Production and original tests use separate Go package graphs. When
independent packages can observe each other's initializers, each graph
uses the task names in its own Go exports to order ready packages.
For example, the final path segment `a.b` sorts before `a-b` after Go
encodes the dot. A dependency with no task cannot delay its importer.

Before publishing a crate, the compiler repeats package selection and
checks the selected paths, source bytes, module files and startup order.
It also compares Go file names and content in the participating directories
before and after selection, including test files in unit mode. Keep the
input tree stable until the command exits. These checks cannot lock out
an editor writing after the last check.

For a local package with the ordinary function exports listed below, use
`--tests unit` to include its original tests. To use two libraries in one
Cargo project, supply `--crate-name auto` for distinct Go import paths or
give each library a [distinct explicit name](../START-HERE.md#use-two-translated-libraries-in-one-cargo-project).
For example, a library with a supported exported `Read() int` can use

```sh
./go2rust translate --source "$module" --package . --backend typed-ir \
  --initialized-library-export Read --tests unit --postprocess none \
  --crate-name auto --out "$fresh"
(cd "$fresh" && cargo test --test original_go --locked --offline &&
  cargo test --test original_go --locked --offline --release)
```

The production session, manifest and IR are the same as for the corresponding
`--tests omit` translation. The separate `unit/` tree contains the augmented
package, external tests, source manifest and original root receipt. Cargo
compiles it only for the explicit test target. Its initializers run once in
the test process and cannot change the session in an external client.
Both graphs must agree on all production files in shared packages. Naming
a crate preserves ordinary build flags. The compiler repeats Go file selection
before publishing a named or tested library, including any external tests
selected in unit mode. Test-only declarations cannot be selected as
exports. Resource handles and selected failure reports retain their separate
production-only invocations.

Run `python3 -IB scripts/verify/verify-typed-library-tests.py ./go2rust`
to check two same-basename dependencies, original test linkage, copied
input, session isolation and poisoning against the pinned profile.

## Choose the public API

Use `translate --backend typed-ir --package ./path --tests omit --postprocess none`, pick explicit exported names below, and choose a new output directory. `--tests omit` does not claim that original Go tests passed in Rust. `--postprocess none` emits the checked crate without running Cargo.

The ordinary function-export selectors may be repeated for distinct receiverless, fixed-arity, nongeneric exported functions:

| Selector | Generated Rust method on `GoLibrarySession` |
| --- | --- |
| `--initialized-library-export Name` | `call_Name`: fixed supported scalar parameters/results |
| `--initialized-library-byte-snapshot-export Name` | `snapshot_Name`: scalar parameters, one owned byte result |
| `--initialized-library-byte-input-export Name` | `copy_in_Name`, or `copy_in_snapshot_Name` for a single owned byte result |
| `--initialized-library-byte-error-export Name` | `byte_error_Name`, or `copy_in_byte_error_Name` with copied byte parameters |

The scalar public boundary is Go `bool`, `int`, `uint`, and fixed-width signed/unsigned integers (including aliases of these basic types). On this selected 64-bit profile, Go `int` is represented by Rust `i64`. Named types with different identities, floating point, arbitrary structs, interfaces, pointers, and strings are not admitted through these scalar selectors. Internal Go types are subject to the compiler's separate checked lowering rules.

For one local concrete pointer resource, use a **separate** resource selection rather than mixing it with function exports:

| Selector | Generated Rust method |
| --- | --- |
| `--initialized-library-resource-factory Name` | `GoLibrarySession::open_Name`, returning `Option<GoLibraryHandle<'_>>` |
| `--initialized-library-resource-method Name` | `call_Name` or `snapshot_Name` on the handle |
| `--initialized-library-resource-byte-input-method Name` | `copy_in_Name` or `copy_in_snapshot_Name` on the handle |
| `--initialized-library-resource-byte-error-method Name` | `byte_error_Name` or `copy_in_byte_error_Name` on the handle |

Select exactly one exported scalar-parameter factory returning one unnamed pointer to an exported, local, nongeneric struct type. Repeat receiver selectors for distinct exported, direct pointer receiver methods with the checked supported argument and unnamed result shapes. The factory's nil pointer maps to `None`; this factory selector does not expose an error result or copied byte/string factory inputs. Pointer handles and ordinary function exports are different crate selection modes.

## Example: a local mailbox

The [complete Go source](../tooling/ci/testdata/initialized-library-public-guide/mailbox.go) contains an initialized version counter, an explicit pointer factory, byte storage and a checked error singleton. Its public signatures are:

```go
func Open(seed int) *Mailbox
func (m *Mailbox) Version() int
func (m *Mailbox) Store(value []byte) int
func (m *Mailbox) Snapshot() []byte
func (m *Mailbox) Read(partial bool) ([]byte, error)
func (m *Mailbox) Close() bool
```

From the Rusty Gopher repository root, build and translate the example into a fresh temporary directory:

```sh
work="$(mktemp -d)"
go build -buildvcs=false -o "$work/go2rust" .
"$work/go2rust" translate \
  --source "$PWD/tooling/ci/testdata/initialized-library-public-guide" \
  --package . --backend typed-ir --tests omit --postprocess none \
  --initialized-library-resource-factory Open \
  --initialized-library-resource-method Version \
  --initialized-library-resource-method Snapshot \
  --initialized-library-resource-method Close \
  --initialized-library-resource-byte-input-method Store \
  --initialized-library-resource-byte-error-method Read \
  --out "$work/library"
```

Make a separate consumer crate with a local dependency on the emitted crate. The generated Rust dependency package is `go2rust-output`; use `go2rust_output` when importing it.

```sh
mkdir -p "$work/consumer/src"
cat > "$work/consumer/Cargo.toml" <<'TOML'
[package]
name = "mailbox-consumer"
version = "0.0.0"
edition = "2021"

[dependencies]
go2rust-output = { path = "../library" }
TOML
cp tooling/ci/testdata/initialized-library-public-guide/consumer.rs "$work/consumer/src/main.rs"
(cd "$work/consumer" &&
  cargo generate-lockfile --offline &&
  cargo run --locked --offline)
```

The [complete external Rust consumer](../tooling/ci/testdata/initialized-library-public-guide/consumer.rs) uses only the generated public API. The essential calling pattern is:

```rust
use go2rust_output::GoLibrarySession;

let mut session = GoLibrarySession::initialize().expect("fresh session");
let mut mailbox = session.open_Open(2).expect("mailbox");
assert_eq!(mailbox.call_Version(), 11); // actual checked Go initialization
mailbox.copy_in_Store(Some(&[0, 255, 53]));
let held = mailbox.snapshot_Snapshot().expect("stored bytes");
let (bytes, error) = mailbox.byte_error_Read(true);
assert_eq!(bytes.as_deref(), Some(held.as_slice()));
assert_eq!(error.expect("partial value").variable, "Missing");
assert!(mailbox.call_Close());
```

The maintained example compares a fresh native Go reference with an external, offline Rust consumer using this public crate. It exercises the initialized version, nil and nonnil empty byte values, caller and owned-result mutations, a simultaneous partial byte value and error, and explicit close behavior.

## Diagnose several selected scalar exports

For receiverless scalar exports only, add a fresh diagnostic report path to the normal translation command. For example, substitute the path and exported names from your own local Go package:

```sh
work="$(mktemp -d)"
go2rust translate \
  --source /path/to/go/module --package ./lib \
  --backend typed-ir --tests omit --postprocess none \
  --initialized-library-export First \
  --initialized-library-export Second \
  --diagnostic-scope selected --diagnostics "$work/refusals.json" \
  --out "$work/library"
```

Both output paths must be fresh. This diagnostic mode does not apply to byte exports, resource selectors or manual maintenance. When the combined selection succeeds, the normal complete Rust crate is emitted and no failure report is created. If translation is refused, the original structured error on stderr and exit status are preserved, and no partial crate is published. On the supported Linux amd64 host, with checked stable source, effective Go profile and an available report-publication facility, the compiler also writes a `go2rust-initialized-library-diagnostics/v1` JSON failure report. If independent diagnostic evidence or safe report publication cannot be established, the report may be unavailable while the ordinary failure is preserved. If the exclusive report link succeeded but the requested pathname cannot be reverified, the compiler reports that distinct outcome and leaves the uncertain path untouched.

The report records the original combined failure separately from independently checked single-export rows. A source-stage report can have `combined_stage: "source"`, the actual `requested_exports` and `original_failure`, and an empty `exports` array: no independent per-export probes ran, so inspect `original_failure` instead. In `exports[].status`:

| Status | Meaning |
| --- | --- |
| `selection_refused` | This export could not be selected. |
| `selected_graph_refused` | Its independent selected graph failed preparation. |
| `selected_emit_refused` | Its independent in-memory Rust emission was refused. |
| `selected_emission_checked` | Its independent in-memory emission succeeded; the combined selection may still fail. |

Read the optional `source` and `failure_owner` identities, source locations and `observed_relation` alongside the original failure. A same-declaration or checked direct-source-callee observation can guide where to inspect next; it is not a complete dependency graph or proof of the cause. An unlocated failure may have no owner or relation. No diagnostic row compiles or executes a Rust consumer, grants a manual override, or promises that unsupported functions can be replaced automatically.

## Ownership and execution guarantees

- **Session and initialization.** `GoLibrarySession::initialize() -> Option<Self>` claims initialization once in the process, executes the checked Go package initialization in generated Rust, and refuses a second attempt. The session is neither `Send` nor `Sync`. A panic during initialization has no retry guarantee. A panic during a generated public call leaves the session poisoned; do not try to resume it.
- **Byte inputs.** Each selected plain or aliased `[]byte` parameter is passed as `Option<&[u8]>`. `None` represents a nil Go slice, `Some(&[])` a nonnil empty slice. Each nonnil input is independently copied before the original call. Even if the caller passes the same buffer twice, the boundary does not expose Go slice aliasing, capacity, or mutations back to the caller.
- **Byte outputs.** `Option<Vec<u8>>` is a Rust-owned snapshot. `None` represents nil, `Some(Vec::new())` nonnil empty. Mutating an owned result does not mutate the Go backing slice; later Go mutations do not change an earlier Rust snapshot. This is not a Go slice header or capacity guarantee.
- **Error outcomes.** A supported byte/error pair maps to `(Option<Vec<u8>>, Option<GoLibraryErrorClass>)`, not Rust `Result`. The value and error are independent; neither is discarded if both occur. The error class names the actual checked initialized singleton by package and variable, not message similarity. Canonical nil error maps to `None`. Arbitrary dynamic errors, typed nil errors, mutation of returned singleton identity, and unproved error flows are not admitted. Receiverless byte/error selected exports have a checked direct path or bounded compositional path; receiver byte/error methods use the direct proof. Do not assume every mix of independently supported exports is accepted.
- **Resource handles.** `GoLibraryHandle<'_>` mutably borrows its session. Its Go pointer carrier is private and is not a raw Rust pointer, cloneable public handle, or unique-Go-alias guarantee. The handle cannot outlive the session, and dropping it releases the Rust borrow without implicitly calling Go `Close`. Select and invoke the actual explicit close method when required by the Go API.

This boundary is deliberately ordinary and sequential. The selected checked graph controls admission of local dependencies and supported canonical standard-library operations (for example, bounded `bytes` comparisons and initialized `errors` identity). It does not grant arbitrary stock-package startup or dependencies, indirect function values, deferred execution, concurrency, dynamic interface effects, or arbitrary resource operations. A CLI error is an unsupported selected scope, not permission to use an unchecked replacement.

Inspect `go2rust-initialized-library.json` and the emitted mode-specific receipts (resource, byte snapshot/input, or byte/error result) for the actual selected source and public boundary. Receipt emission by itself is not an executed parity claim; compile and test your own external consumer.
