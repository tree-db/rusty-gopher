# Go by Example Closures replay

Compiler commit: `5f68e1d91e1c98301f8e97352171e245fc3b5f12`
Compiler tree: `c23b3a2d503714f6ab9d621143df099dddd6d350`

Built with Go 1.26.3 Linux/amd64 v1; Rust 1.93.1, offline/locked, debug and release.
Cargo had no Go on PATH and its original Go build module was deleted.
Complete Rust output below was copied immediately from successful transpiler runs before Cargo.

Compiler binary SHA-256: `51505edcabdf32ca72252d982d3ea5b02a31ddc55a925d46486f8c37e08c5ab3`

PASS: 2 Go-free Rust debug and release exact stdout replays; 18 explicit valid-Go refusals

## Provenance and scope

[Closures](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/closures/closures.go) is from Go by Example, copyright Mark McGranaghan, under the [Creative Commons Attribution 3.0 Unported license](https://creativecommons.org/licenses/by/3.0/). See the [upstream license notice](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/README.md#license). The Rust source under `upstream/` is generated from the unchanged example; the alias and integer-overflow fixture is a separate Rusty Gopher control.

These captures are from the independently tested compiler identified above. Bringing them onto the Arrays base does not claim a combined compiler replay.
