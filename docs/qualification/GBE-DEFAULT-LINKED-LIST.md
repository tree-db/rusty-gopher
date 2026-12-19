# Default profile: print-only linked integer list

The unchanged [Go by Example Generics lesson](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/generics/generics.go)
already has [qualified explicit heap-profile evidence](../../evidence/go-by-example/generics-linked-list/README.md).
This is a proposed additional profile for the same lesson, not an additional
unique lesson or arbitrary generic linked-list support.

The existing typed proof for local `List[int]` headers, shallow copying and
the exact `Push`/`AllElements` algorithm remains required. Without a heap
profile, every retained `AllElements` result must be the direct final
argument of a statement-level stock `fmt.Println`, with at most one
preceding builtin-string constant. Parentheses are transparent. The
materialized slice is private to that statement and cannot be inspected for
capacity, resliced, stored, passed elsewhere, or even used with `len`.
Strings with a distinct defined type are outside this stdout proof. The
native path preserves order and the empty slice's nilness without
implementing Go's spare capacity. The opt-in heap profile and lazy iterator
path retain their existing implementations.

The verifier runs the untouched original in both profiles and checks a
separate shared-link default positive and type-checked negative consumers.
Default Go builds omit the special append flag. Generated Rust builds and
runs after the input Go source is removed and with no Go on PATH. Output
parity is scoped to writable standard streams. See the historical evidence
for source attribution. Native qualification of the new default path is
required before counting it as a default pass.

    python3 -I scripts/verify/verify-generic-linked-int-list.py /path/to/go2rust /path/to/pinned-gobyexample /new/receipt
