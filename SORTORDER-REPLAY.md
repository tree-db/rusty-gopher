# Natural-sort production, unchanged Go module

[`fvbommel/sortorder` at edc3fa94](https://github.com/fvbommel/sortorder/tree/edc3fa94c108b5d9a4ee8931e2920aea61647c87)
compares text containing numbers, for example `a2` before `a10`, with exact
handling of leading zeros, arbitrarily long digit runs, and raw Go string bytes.
The input is the original module, including both Go production files (one
is package documentation) and the original test file. No files were
edited to get a translation. See the
[source pins](upstream/sortorder-edc3fa9/SOURCE.md) and
[complete generated crate](generated/sortorder).

Run with Go 1.26.3 Linux amd64/v1 and Rust 1.93.1:

```sh
./verify-sortorder-production.sh
```

The verifier can use a prebuilt compiler via `SORTORDER_COMPILER`; an
optional positional pre-feature compiler must atomically refuse the
actual call at `natsort.go:59:12` before generating anything. An optional
`SORTORDER_CHECK_CURRENT_TEST_LIMIT=1` also checks the measured limitation
of the current original-test translation (not a production requirement).

The compiler now accepts exact builtin `byte`/`uint8` instantiations of
standard `cmp.Compare`. It uses Rust unsigned ordering, including above
127, and stages both Go operands once without allocating a wrapper.
Already-supported signed Go int and raw-byte string comparisons are
unchanged. Named underlying types and floats are not newly supported.
The ordering proof also inspects a wrapped call across files: if it
cannot preserve the Go-observed ordering of a call and an earlier
arithmetic trap, translation stops rather than changing stdout.

- **Native production:** all five public APIs (two functions and
  `Natural.Len`, `Natural.Less`, `Natural.Swap`), 71,936 nominal and 2,048
  held-out input pairs in Go-free Rust debug and release. Every result
  matches the actual pinned Go package, including slice-backed mutation,
  nonzero slice offset, self-swap, equal strings, invalid UTF-8, embedded
  zero bytes, and long digit runs. Both output trees are byte-identical
  to the saved Cargo crate.
- **Native adapter:** all 65,536 unsigned byte pairs agree, explicit
  instantiations use builtin `byte` and `uint8`, a same-named local package
  keeps its original behavior, and effectful arguments run once in order.
  Five separate Go-valid exclusion cases fail atomically.
- **Original tests in Go only:** all four tests and three subtests pass
  unchanged. Current translation with `--tests unit-examples` stops at
  the original file's `math/rand` benchmark support import before emitting
  tests. This does not claim a native port of the original test suite
  or measure sorting performance.
