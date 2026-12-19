# Go by Example: built-in range, bounded semantic replay

This is a qualification-only witness for the unchanged pinned Go by Example
command, not a compiler change and not a byte-for-byte cross-runtime promise
about unspecified map order. The old frozen row refused at the bare two-string
Printf in the first map range. The now-qualified Stdout Printf path and existing
built-in range emitters now qualify the unchanged lesson under the default
profile. This is one covered example, not a new language implementation.

`scripts/verify/verify-go-by-example-builtin-range.py` checks the upstream SHA-256 and Git blob,
and reuses the exact qualified Structs or Join binary rather than rebuilding a compiler.
The receipt distinguishes that binary's actual build source tree from the later
evidence-bearing merged tree with the same compiler sources. No input source
stays in the generated crate or its staging directory during Go-free Rust runs.

The eight output rows are checked in place: sum and selected slice index
are exact, the two key/value records may occur in either order within
their block, the separate two keys may occur in either order within the
next block, and the two string byte-offset/rune rows are exact. Repeated
or missing keys, mismatched values, displaced block boundaries, wrong rune
order and absent final newlines fail. There is no sorting of the output
and neither runtime has to happen upon every allowed order.

The second command deletes one other key and updates the remaining
not-yet-visited key after its first visit. Given the first key actually
visited, there is exactly one legal next key/value record and one final
map state. Original and control are sampled 16 times under Go, Go-free
Rust debug, and Go-free Rust release. All observations must independently
belong to the allowed trace set; observed alternatives are counted, not
equalized. Mutant oracle inputs check stale values and wrong membership.
This does not claim parity for inserting keys during iteration, repeated
deletion/reinsertion, concurrent access, or arbitrary map programs.

## Qualified result

[Exact receipt](../../oracle/go-by-example-builtin-range/proof/receipt.json),
[unmodified Go](../../oracle/go-by-example-builtin-range/proof/upstream/range-over-built-in-types.go.in),
and [complete generated Rust](../../oracle/go-by-example-builtin-range/proof/upstream/generated)
are archived with all 96 raw transcripts. The original passed all 16
executions under each of Go, Go-free Rust debug, and Go-free Rust release.
Go observed all four independent block-order combinations (12/1/2/1);
both Rust profiles consistently used the same legal `a/a` order.
The live control likewise passed 16 per profile, with Go exercising
all three alternatives (14/1/1) and Rust consistently choosing `a`.
The Rust samples do not establish that it produces all permitted orders.
The validator separately accepted all four legal synthetic block orders
and rejected all eight corrupt transcripts.

The [Join recheck](../../oracle/go-by-example-builtin-range/join-replay/receipt.json)
reran all 96 executions with the exact qualified Join binary on the new
base. Both recovered Rust crates' complete generated trees were
[byte-identical](../../oracle/go-by-example-builtin-range/join-replay/generated.sha256)
to the already archived crates, including the manifests. The fresh
[stdout digests](../../oracle/go-by-example-builtin-range/join-replay/stdout-transcripts.sha256)
describe independent observations, not a claim that Go repeated its
previous random orders.

The original is [Go by Example: Range over Built-in Types](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/range-over-built-in-types/range-over-built-in-types.go),
by Mark McGranaghan and Eli Bendersky, published under
[CC BY 3.0 Unported](https://creativecommons.org/licenses/by/3.0/);
see the [pinned attribution](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/README.md#license).
