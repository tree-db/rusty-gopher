# Go by Example: built-in range, bounded semantic replay

This is a qualification-only witness for the unchanged pinned Go by Example
command, not a compiler change and not a byte-for-byte cross-runtime promise
about unspecified map order. The old frozen row refused at the bare two-string
Printf in the first map range. The now-qualified Stdout Printf path and existing
built-in range emitters are the candidate. Do not count this lesson as admitted
until the full native replay completes.

`verify-go-by-example-builtin-range.py` checks the upstream SHA-256 and Git blob,
and reuses the exact merged-Structs-qualified binary rather than rebuilding it.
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

The original is [Go by Example: Range over Built-in Types](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/range-over-built-in-types/range-over-built-in-types.go),
by Mark McGranaghan and Eli Bendersky, published under
[CC BY 3.0 Unported](https://creativecommons.org/licenses/by/3.0/);
see the [pinned attribution](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/README.md#license).
