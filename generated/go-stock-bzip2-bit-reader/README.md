# Original stock Bzip2 bit reader, named-file replay

The unchanged Go 1.26.3 file [compress/bzip2/bit_reader.go](https://github.com/golang/go/blob/go1.26.3/src/compress/bzip2/bit_reader.go)
is copied verbatim into a named build next to two separately written witness
files. Its SHA256 is `a6e3de57d8795861d22833c5e77406cc353976d85a5072ae79cf8a5ee327daa7`.
The three originals used as input and their corresponding generated Rust paths
are recorded in the complete generated manifest; only `bit_reader.go` is
stock Bzip2 source. See the repository's [Go license](../../licenses/go-1.26.3/LICENSE)
and [patent grant](../../licenses/go-1.26.3/PATENTS).

- Compiler source: `f6ffb1ce6497d19b09003c9e92e5dbea358d8eb2`,
  tree `579d45c421d32e72164c6ed3f470c4cb7f408280`.
- Compiler SHA256: `fba7b3cd7ac2fc450ed5aa8d9fc7afa5a39400d968dc128a1e1a4cea607af32c`.
- Exact eight-row native Go, Go-free Rust debug/release transcript SHA256:
  `60068a7eb903fd21c49d0b7343357baa71e5eb9593db3b746d361a21854b5ea8`.
  Additional standalone native comparison covers nine unsigned-width cases,
  shared pointer alias effects, real nil trap, and five separate refusal cases.

Reproduce with Go 1.26.3/Rust 1.93.1:
`bash verify-reader-byte-capability.sh COMPILER NEW_OUTPUT --stock`
and `bash verify-unsigned-pointer-compound.sh COMPILER NEW_OUTPUT`.
The named production subset exercises the intact `newBitReader`, `ReadBits`
(and its actual `ReadBits64` implementation), and `Err` with a changing
short source, actual preferred ReadByte, multiple sources and EOF/error
sentinels that retain their Go behavior. The separate capability fixture
also detects a deliberate callback mutation with the fallback untouched.

No whole stock Bzip2 package or original stock test suite is claimed. Full
Bzip2 still refuses the owner-bearing aggregate store at `bzip2.go:48`;
LZW still refuses its retained method function field at `reader.go:52`.
