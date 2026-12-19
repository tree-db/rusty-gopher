# Go by Example File Paths replay

Compiler commit: `b7849bf952aec6585703e672d970e0baa943a2e0`
Compiler tree: `1afc00837f521921d1ef0c790dd378456c729138`

Built with Go 1.26.3 Linux/amd64 v1; Rust 1.93.1, offline/locked, debug and release.
Cargo had no Go on PATH and its original Go build module was deleted.
Complete Rust output below was copied immediately from successful transpiler runs before Cargo.

Compiler binary SHA-256: `f4322dbdee733df1dcd9fb4573e865007f9c0bb1c6e0253315ded818def472af`

PASS (Go and Go-free Rust debug/release): unchanged File Paths; 34 unary and 1156 path pairs; 11 valid-Go boundaries

## Upstream attribution

[File Paths](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/file-paths/file-paths.go) is from Go by Example, copyright Mark McGranaghan, under the [Creative Commons Attribution 3.0 Unported license](https://creativecommons.org/licenses/by/3.0/). See the [upstream license notice](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/README.md#license). The Rust source under `original/` is generated from the unchanged example; the matrix is a separate Rusty Gopher control.

These captures attest to the isolated compiler named above. The integration
on the qualified Methods base retains the source and artifacts, but does not
claim a new combined-tree replay.

Later integration into the qualified Values tree explicitly fences the
adapter to stock Go 1.26.3 Linux/amd64 v1 and adds version/profile rejection
controls. These retained Rust files and receipts still come from the isolated
Go 1.26.3 replay named above; they do not attest to a run of the new compiler
or its revised profile manifest.
