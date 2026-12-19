# Original x/net QUIC wire encoding tests

The same [golang.org/x/net v0.40.0 sources](https://go.googlesource.com/net/+/refs/tags/v0.40.0/internal/quic/quicwire)
are translated without edits. The module identity, one production file,
one unit-test file, module metadata and original notices are pinned. The
compiler generates both file counterparts, and all ten original
test roots run in Go and in Go-free Rust debug and release. No test
selection, compiler code, network transport, or benchmark changes
are needed for this qualification.

The separate replay calls all ten exported functions from the stock
Go package and generated Rust. It compares 4,096 deterministic rows
per Rust profile for the four QUIC integer widths, truncation of encoded
values, exact bytes and consumed lengths, fixed-width byte order, prefix
preservation, backing-buffer growth for this pinned Go heap profile,
and two views whose bytes must change when the original buffer is
mutated. One deliberately broken generated decoder is caught by the
unchanged original tests. The replay is not a claim about a complete
QUIC implementation, throughput, or allocation parity.

```sh
./scripts/verify/verify-xnet-quicwire.sh [compiler]
```

Toolchain: Go 1.26.3 Linux/amd64 v1 with the pinned heap-capacity
profile, and Rust 1.93.1. Set `QUICWIRE_OUTPUT` to copy the complete
generated Cargo sources and oracle example apart from temporary builds.
