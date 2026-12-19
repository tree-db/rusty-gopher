# Native `slices.Grow` with exact profiled capacity

The compiler lowers direct calls to the real Go `slices.Grow` for supported
builtin scalar slices, including supported named slices and inferred or
explicit generic arguments. It is not general generic-function translation.

Run the compiler with `--append-profile go1.26.3-linux-amd64-v1-heap` (or its
`-noinline` variant). The receipt fingerprints Go 1.26.3's `slices/slices.go`
and references the existing pinned allocator/append profile. Arbitrary Go
versions, profiles, compiler debug overrides, record/pointer slice elements,
and first-class generic function values are not admitted.

- With enough spare capacity, the result keeps the original header and
  aliases its backing, with no destination allocation. The original nil or
  non-nil empty state is preserved if no growth is requested.
- If new capacity is needed, the operation allocates a distinct backing,
  **copies every accessible old element up to cap, including beyond len**,
  zeroes the new tail, and returns the old length. It uses the existing Go
  growth classes and Go element widths, including scanned string storage.
  Only the new buffer and its ownership metadata are allocated; there is no
  temporary zero buffer. This is not a claim about Go-equivalent allocation
  counts or physical OOM behavior.
- The arguments finish before allocation, checks, or borrowing the backing.
  Negative requests and absurd sizes panic; ambiguous sibling-call/trap or
  unproved string-to-byte capacity combinations reject without publishing.

## Unchanged upstream witness, independent replay, and coverage impact

The complete stock [Go `ExampleGrow` declaration and expected output](../../upstream/go-slices-grow/official/example_test.go)
is isolated verbatim from the official examples file, with only the test
package wrapper and necessary imports supplied. It is not the entire
`slices` package. Its [archived Rust counterpart](../../generated/go-slices-grow/src/ported/official/example_test.rs)
checks the same output in native Rust. The real stock `TestGrow` and
`ExampleGrow` also run in the original Go package from the toolchain;
`testing.AllocsPerRun` is not transplanted to Rust.

Run `bash scripts/verify/verify-slices-grow.sh` with the pinned Go and Rust 1.93.1. It runs
that stock example in Go-free Rust debug and release, and compares 3,288
rows from an independent cyclic alias and backing-mutation sweep against
stock Go under **both** the standard heap and no-inline heap profiles. The
rows report len, cap, nilness, and backing digests before and after writing
in both directions. Corpus includes offset/capped views, all relevant scalar
widths, string scanning classes, nil/empty, enough/insufficient capacity,
and allocation-class/page boundaries. Digest for both profiles and build
modes: `457f3ab2545c9e31ae5b384afc135ff0456e6dcc3244470f50fee1068a6527f5`.
A native translated supplemental test checks exact hidden-slot values and
argument effects; deleting the hidden-slot copy makes it fail.

All four unchanged standard-library production roots below now get past the
previous first diagnostic at `slices.Grow`. **They still do not produce a
native crate.** Their next diagnostics with the same profile are:

| Go package | Next blocker |
|---|---|
| `encoding/base32` | `copy(e.encode[:], encoder)` with a string source, line 68 |
| `encoding/base64` | `internal/byteorder`, line 9; granting that existing explicit dependency advances to `copy` from a string, line 71 |
| `encoding/binary` | unsupported `reflect` import, line 28 |
| `encoding/hex` | Go `%#U` formatting on error path, line 73 |

[String-to-byte slice copy](STRING-COPY-REPLAY.md) later clears the first
base32 and base64 blockers in the table. Replays of both whole packages
then reached their pointer-valued package initializers.

Set `GROW_BENCH=1` for optional matched-checksum reuse and growth loops.
They include caller access/updates and allocation where needed, and are only
directional observations. Rust allocation counts and Go parity are not gates.
