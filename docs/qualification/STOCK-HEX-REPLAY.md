# Stock Go 1.26.3 `encoding/hex` production replay

The deterministic compiler translates the entire original
[encoding/hex/hex.go](https://github.com/golang/go/blob/go1.26.3/src/encoding/hex/hex.go)
to [one Rust counterpart](../../generated/go-stock-hex/src/ported/encoding/hex/hex.rs).
All 12 original public functions are present, plus the internal streamed
Reader, Writer and WriteCloser implementations. None of the original input
is patched, and no `encoding/hex` package substitution is used.

```sh
./scripts/verify/verify-stock-hex.sh
```

The verifier reads the pinned installed Go 1.26.3 sources (Linux amd64 v1)
without changing them. Rust 1.93.1 debug and release run offline under a
tool-only PATH without Go, after the independent Go controls have been
removed. Two independent translations must match the full
[source-only Cargo archive](../../generated/go-stock-hex) byte for byte.

| Independent differential inputs | Count |
| --- | ---: |
| Encode, Decode, append capacities and retained aliases, in-place Decode, string conversions and Dump | 760 |
| Every byte payload in the original InvalidByteError method, plus its actual error identity on invalid input | 256 |
| Incremental encode/decode, partial streams, odd EOF, sticky short-write failures and dumper close/hold behavior | 160 |
| Signed-limit inputs to EncodedLen and DecodedLen | 10 |
| **Exact matching rows per Rust profile** | **1,186** |

The independent Rust binary calls the generated library; its source and the
Go oracle are tracked under [oracle/stock-hex](../../oracle/stock-hex). A private
mutation of the generated encoder must give a different tape without changing
the count. The tape also records the observable capacity of returned byte
slices, under the pinned Go heap-allocation profile.

The test driver validates additional generic source controls for exact builtin
integer `%#U` (including Unicode printability and signed widening), distinct
nominal byte-error payloads, aliased Builder writes/reservation and retained
snapshots, and live byte reads through safe ranges. It checks argument effects
before Grow and nil-receiver panics. Unsupported width and precision,
custom Formatter dispatch, value-copied Builder and Builder.Cap, invalidated
range keys and headers, side-effecting calls, and exposing spare string-to-byte
capacity through writes, escaping forwards, address, re-slicing or return
are refused without a partial Rust crate. A forced length-3 Go conversion with
capacity 8 guards against accepting a real capacity mismatch. A two-hop local
forward whose only consumer is `len` now matches in both languages; a
neighboring forward that really observes Go capacity 32 remains refused. Named byte
errors and direct read-only byte consumers activate the sibling evaluation
order checks before emission. Mixing either new route with an earlier trap
is rejected if it would move that trap ahead of a later call with observable
effects. An earlier call whose own argument can trap is still evaluated in
the original order.

The original package's 12 unit tests and six Examples pass in actual Go.
The four benchmark roots are enumerated but not executed. This is **not**
a port of the full original test suite: unfiltered `--tests unit-examples`
still refuses appending to a shared private byte fixture in `hex_test.go:51`.
The separate [stock Hex unit replay](STOCK-HEX-UNITS-REPLAY.md)
qualifies six original semantic tests without claiming the omitted roots.
This production replay makes no throughput or allocator-capacity claim for
`strings.Builder.Grow`.
