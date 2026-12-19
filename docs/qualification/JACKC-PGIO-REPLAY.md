# PostgreSQL wire integer codec: original Go and native Rust replay

The unchanged original package is `jackc/pgio` at `8d9c2a3d`. The replay
verifies its complete canonical file tree and maps all three active Go files,
including `doc.go` and the unchanged test source. All nine original tests run
in Go and Go-free Rust debug/release, under the qualified Go 1.26.3 linux/amd64
heap-capacity profile. Both Rust builds contain the generated package,
with no call to Go or the original sources.

The one language addition is test-only `reflect.DeepEqual` for two statically
identical unnamed `[]byte` values. It compares live borrowed byte windows
after staging both arguments, preserving nil versus nonnil empty. No boxed
interface, named-slice check, capacity comparison, or full reflection is
implied. The ordinary evaluation-order and dynamic string-to-byte capacity
fences apply even in another selected file or reachable function.

The independent 4,096-case wire oracle compares all seven exports. It records
wire bytes, signed conversion, result nilness/length/capacity, original
backing mutations, and short-input panic outcomes. Original tests catch an
intentionally broken 16-bit writer rather than merely compiling.
The three original tests with “DoesNotAllocate” in their names prove that
the resulting bytes appear in the existing backing store. They do not
measure total temporary allocations; no allocation- or performance-parity
claim is made.

The current `pgx/internal/pgio` is a different package; it is **not** covered
by this qualification. Its first measured compiler blocker on this base is
assignment through the slice-to-array pointer cast in its writer.
Run `./scripts/verify/verify-jackc-pgio.sh` with Go 1.26.3 and Rust 1.93.1.
