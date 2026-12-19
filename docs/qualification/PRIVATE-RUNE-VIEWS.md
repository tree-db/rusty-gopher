# Length-bounded local rune views

The compiler already translated a string converted to a local `[]rune`
when no caller could observe how Go chose its backing capacity. This
extends that proof to privately bound views of the same slice: an omitted
upper bound, `len` of the exact same header, or that length minus a
nonnegative integer. The integer can be a nonnegative constant or a
checked `for i := 0; i < len(...); i++` index in the body, with no other
writes or alias to the typed variable. That loop cannot increment past
the largest possible `int`, so its index cannot wrap below zero.

The proof uses the current length, not the original conversion's length
or another slice's length. Remaining lower/ordering/bounds checks use
the normal slice lowering. The private header restriction remains:
no escaped slice, addressed or written rune, capacity observation,
three-index reslice, or unproved high bound. Native Rust preserves aliasing
for the allowed views without copying rune contents.

## Real proof: agnivade/levenshtein v1.2.0

The [unchanged selected root package](../../upstream/levenshtein-v120/SOURCE.md)
uses live reslices to remove a shared prefix and suffix before computing
edit distance. Before this change, translation stops at its first
string-to-rune conversion. This verifier runs both original units in pinned Go and validates native
production independently. The original current unit roots are qualified
by the separate [benchmark-only import replay](BENCHMARK-ONLY-IMPORTS.md).

Run with Go 1.26.3 and Rust 1.93.1 on Linux amd64 v1:

```sh
./scripts/verify/verify-private-rune-views.sh
# Optional: existing parent directory, absent output path.
RUNE_VIEW_EVIDENCE=/tmp/rune-view-replay ./scripts/verify/verify-private-rune-views.sh
```

The script checks canonical package blobs and exact source-to-Rust
manifest, regenerates Rust twice, runs both original tests in Go, and
compares 4,096 independent results in each Go-free Rust profile. Cases
include shared Unicode prefixes/suffixes, raw malformed UTF-8, unequal
lengths, and input lengths around the upstream 16-bit row limit. A
separate native unit exercises view-to-view binding and catches six
unproved capacity paths before output. Dropping the generated first
input's leading trim changes actual oracle rows. These are correctness
runs, not a performance claim or blanket support for rune slice mutation.
