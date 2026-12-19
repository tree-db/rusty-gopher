# Readable control flow: qualified output

This extends the opt-in readable layout (no default change). The complete
emitted source trees are included for the original Go by Example
[For lesson](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/for/for.go)
and the [conditional scope oracle](../../oracle/readable-if-layout/main.go.in).
These outputs use no postprocessor. The source manifest maps `for.go` to
`src/ported/for.rs`, and the Rust layout manifest names its module `for_`.

- `verify-readable-integer-range.sh` compares the untouched lesson and a
  dynamic-bound fixture against Go in both layouts in Rust debug and release.
  The typed emitter preserves one-time evaluation, range assignment,
  shadowing, and negative signed bounds. It still refuses `uintptr`.
- `verify-readable-if-layout.sh` removes exactly five wrapper pairs in its
  fixture, preserves all non-brace lines, and matches 163 Go output lines in
  both Rust profiles. Go initializer scope and lexical branch scopes stay.
- The existing naming and loop-control checks passed on the same build, as
  did the mixed-package determinism check in `acceptance.json` and compiler
  `go vet .` and `go test -count=1 .`. Legacy output was byte-identical in
  the baseline checks; unsupported readable output fails before publication.

Toolchains: Go 1.26.3 linux/amd64 and Rust 1.93.1; Rust builds and runs did
not have Go in PATH. No performance claim.
