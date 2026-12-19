# Go by Example Arrays: unchanged native replay

The complete, unchanged
[Arrays lesson](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/arrays/arrays.go)
from the fixed 85-lesson cohort now translates on the default profile.
Pinned Go and Go-free Rust debug/release exited zero and printed the same
nine lines, including spaces. The baseline refused the first `fmt.Println`
of a `[5]int` at line 17. The new route also lowers the nested `[2][3]int`
construction and indexed writes later in the original.

The [complete unmodified Rust export](../../generated/go-by-example-arrays)
and [exact receipt](evidence.json) are checked in. The six earlier passing
cohort members independently reproduced their exact native verdicts and
stdout hashes. The other members were not re-audited.

The admitted layout is a bounded array of builtin `int`, including nested
owned values and zero-length rows. Nested indexed reads/writes are scoped
to direct owned locals and inert integer operands; this does not guess how
mutating calls interact with bounds checks. Typed, direct `fmt.Println`
statements stage actual operands before rendering the arrays with Go's
brackets and spaces. The independent control covers sparse and zero values,
three dimensions, signed extrema, whole-array/row copies and lexical call
order. A dynamic nested index reaches the same pre-panic stdout in Go and
Rust (exit 2 and 101 respectively; no claim about panic text). Build outputs
and runtime stderr were kept separate. Seven Go-valid controls fail closed.

Replay with Go 1.26.3 and Rust 1.93.1 on Linux/amd64:

    ./verify-go-by-example-arrays.sh /path/to/go2rust /path/to/pinned/arrays.go

An optional third argument retains the generated crate and normalized
runtime receipts in a new local directory.

## Attribution

“Go by Example: Arrays” is part of Go by Example by Mark McGranaghan and
Eli Bendersky. The [pinned upstream notice](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/README.md#license)
attributes copyright to Mark McGranaghan and licenses the work under
[CC BY 3.0 Unported](https://creativecommons.org/licenses/by/3.0/).
The Rust crate is a generated translation of the lesson; the original Go
file is not redistributed here.
