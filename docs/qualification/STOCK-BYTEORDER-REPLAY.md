# Stock Go internal/byteorder production replay

This is the complete, unmodified Go 1.26.3 `internal/byteorder/byteorder.go`, translated file for file. The saved Rust crate implements all 18 functions: 16-, 32- and 64-bit little- and big-endian reads, writes and appends. There is no replacement codec or Go dependency in the Rust runtime.

Run `./scripts/verify/verify-stock-byteorder.sh` with Go 1.26.3 Linux/amd64 v1 and Rust 1.93.1. An optional first argument is a built Rusty Gopher compiler. `STOCK_BYTEORDER_ARCHIVE` saves the complete generated Rust and raw replay receipts. The verifier hashes the original source, compares repeated output, and builds an independent Go caller with a private overlay that does not alter the installed toolchain.

The Go oracle and Go-free Rust debug/release replays agree on 3,090 rows per profile. Of those, 3,072 cover both byte orders at all three widths, with varied offsets, raw backing bytes, slice aliasing and append capacities. Eighteen paired short-window rows check that both read and write panic and the failed write leaves the entire backing unchanged. Two deliberately broken native builds detect a reversed read and a short write that still panics but partially changes memory. The transcript SHA-256 is `aded418176d45c3ef2356deb53e891f5800002c3b7c6d23d62b8a02b6106dd69`.

The parity comparison uses the pinned heap profile and its Go flag `-gcflags=all=-d=variablemakethreshold=0`. The original package has no Go test files; this is independent caller replay, not native execution of original tests. It checks behavior, not performance. The package is a reusable dependency for codecs such as `encoding/base64`, not evidence that those whole packages already translate.
