# All original modern pgx pgio tests, without capturing closures

The unchanged pgx package at the existing
[verified original snapshot](../../upstream/jackc-pgx-pgio-e2af963/SOURCE.md)
now translates its three production files and **all 23 original tests**
(14 read, 9 write). Both test files are selected in the full qualification.
Selecting only the read file reaches the existing omitted-only import
initialization fence: the compiler does not prove the write file's otherwise
unobserved dependency safe to drop. No original roots in the full suite
are omitted.

The missing compiler operation was not an escaping closure or general map
with function values. The two actual reader tests range directly over a map
literal whose string keys are constants and whose unary callback bodies
only use their input and already-modelled package operations. The native
emitter qualifies bounded noncapturing literal rosters in actual unit roots.
They become a fixed inline Rust array of key/function-pointer pairs. Callback
values can only be directly called in that range body, never assigned or
passed on. Pointer receiver state and returned Go errors use the existing
Rust representations. A map stored in a variable, captured environment, and
escaping callbacks keep refusing before any output.

Source order is used only after a narrow typed isolation check. Each
iteration creates its own mutable storage and cannot access outer locals
other than its own testing handle for direct Error/Errorf calls. Same-package
called helpers and methods are inspected transitively, with only named
standard error and endian primitives admitted; mutable global access,
unknown calls, custom diagnostic dispatch, and early loop exits are outside
this proof. Each row can independently make the test fail; the patch does
not emulate Go's randomized traversal or reproduce the order of failure
diagnostics. Two verified negatives are an early exit that observes varying
first keys and an all-entries test whose shared byte buffer depends on the
last writer. Both refuse before emitting Rust, alongside the transitive
global write control. The preflight uses physical test filenames even
under Go line directives. An unrelated direct local string-to-byte
conversion can coexist if every use of its typed slice binding is
builtin length; forwarding through an alias or callback still refuses.

Run `./scripts/verify/verify-jackc-pgx-store.sh` on Go 1.26.3 / Rust 1.93.1 Linux/amd64.
This verifies every original source hash and manifest root, original Go
tests, deterministic Go-free Rust debug and release tests, and 4,096
wire/reader plus 61 store-order comparisons in each Rust profile. A
wrong-success reader callback must fail the original wrong-length test.

See the [paired pgx append benchmark](../../benchmarks/pgio-append/README.md) for generated Rust vs Go and before/after allocation measurements.
