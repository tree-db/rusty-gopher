# Command-Line Arguments and Range over Iterators

Both unchanged [Go by Example originals at 0383d41e](https://github.com/mmcgrana/gobyexample/tree/0383d41ee84bd75e07cd5603944af1613477f421/examples)
match stock Go 1.26.3 Linux/amd64 in Go-free Rust debug/release on the
default profile. Original blob IDs and raw SHA-256 are in
`upstream-pins.json`. Only package `main` was compiled for the exact
compiler identified in this directory. Complete emitted Rust, output
bytes and verification receipts are included.

- **Command-Line Arguments** reproduces the original using caller
  argument zero, a whitespace-bearing argument, an empty argument,
  and malformed UTF-8. The alias control proves shared element
  reads/writes. Three scope cases refuse without emitting: escaped
  argv header address, header rebinding, and the opt-in heap append
  profile. This is bounded Unix argv, not environment variables.
- **Range over Iterators** covers the entire original: a linked-list
  iterator, stock `slices.Collect`, SplitSeq, and a lazy Fibonacci
  producer with early exit. Independent controls cover aliasing,
  integer wrapping, and early control flow. Six compiling Go cases
  refuse atomically. The preceding compiler rejects the original at
  line 88 with `generic function values are not lowered`, as
  asserted by the matching old-binary check. The renamed lazy witness also matches Go
  and both Rust profiles; only method identifiers change. The preceding
  argv/iterator compiler rejects this witness at its eager linked-list
  name gate, so both refusal baselines are recorded separately.
