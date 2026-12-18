# Stock Go UTF-8 production replay

Rusty Gopher translates all of the unmodified Go 1.26.3
[`unicode/utf8/utf8.go`](upstream/go-stock-utf8/unicode/utf8/utf8.go)
file into [one Rust counterpart](generated/go-stock-utf8/src/ported/unicode/utf8/utf8.rs).
The [complete generated Cargo crate](generated/go-stock-utf8) includes all
15 public functions and four public constants. It uses no substitute
`unicode/utf8` implementation. In particular, the compiler emits both
instantiations of the original generic `word` helper for byte slices and strings,
the original keyed-table decoder, and the optimized validity loops.

```sh
./verify-stock-utf8.sh
```

The verifier uses Go 1.26.3 (Linux amd64 v1) and Rust 1.93.1. It checks the
three unchanged archived Go files against the installed source and regenerates
the entire Rust crate twice. Both copies must match the archive byte for byte.
An optional positional argument supplies an already built `go2rust`. Set
`STOCK_UTF8_REPLAY_OUT` to a new directory to retain both input tapes, the Go
and Rust output tapes, and the original test and mutation receipts. The repo
stores the reproducible inputs as a generator plus hashes, not the large tapes.

| Independent public API inputs | Nominal | Disjoint holdout |
| --- | ---: | ---: |
| Nil/empty and raw-byte slices and strings, valid and malformed sequences, decoder widths, counts and validity across suffix boundaries | 71,015 | 2,304 |
| Rune and capacity combinations, encoding replacement, append output and retained backing-store aliases | 4,218 | 909 |
| Short `EncodeRune` buffers, whether they trap and what bytes remain | 6 | 0 |
| **Byte-exact results in each Rust profile** | **75,239** | **3,213** |

The nominal inputs include every one- and two-byte sequence and valid,
truncated, overlong, and out-of-range four-byte encodings. They distinguish
a genuine U+FFFD code point from an invalid byte, and compare the width in
an empty buffer with the width in malformed input. The independently
built [Go and Rust callers](oracle/stock-utf8) exercise the original package
and the generated library respectively. The native debug and release
executables run offline with no Go on PATH. Both match the Go oracle on all
78,452 output rows. The same caller catches a mutation that rejects the
maximum valid scalar U+10FFFF. Slice capacity is qualified only for the pinned
Go heap profile (`-gcflags=all=-d=variablemakethreshold=0`); no speed or
allocation-count claim is made.

All 15 original unit tests and 16 original Examples pass **in Go only**.
The 33 original benchmarks are inventoried, not executed. The original
Rust-test translation request still refuses before writing any crate at
[`utf8_test.go:492`](upstream/go-stock-utf8/unicode/utf8/utf8_test.go#L492):
`external test init is not lowered`. The comparison above is independent
production qualification, not native replay of those original tests.
