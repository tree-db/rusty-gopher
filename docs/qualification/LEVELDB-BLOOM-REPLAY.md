# Original Go LevelDB Bloom filter

The entire unchanged [Go LevelDB Bloom package](https://github.com/golang/leveldb/tree/259d9253d71996b7778a3efb4144fe4892342b18/bloom)
now translates deterministically. This covers its real on-disk encoding,
including the C++ compatibility vectors, not a hand-written Rust implementation
or a port of the LevelDB engine.

| Original Go file | Full generated Rust counterpart |
|---|---|
| [bloom.go](../../upstream/leveldb-bloom/bloom/bloom.go) | [bloom.rs](../../generated/leveldb-bloom/src/ported/bloom/bloom.rs) |
| [bloom_test.go](../../upstream/leveldb-bloom/bloom/bloom_test.go) | [bloom_test.rs](../../generated/leveldb-bloom/src/ported/bloom/bloom_test.rs) |

All three original unit roots run: C++-compatible bit masks and hash vectors,
no false negatives for inserted keys, and the upstream false-positive budget.
There are no original benchmarks or examples in this selection. The local
`go.mod` is only a module wrapper for the original pre-module repository.

## Reproduce

```sh
# Go 1.26.3, Rust 1.93.1, Linux amd64 v1, Python 3
bash scripts/verify/verify-leveldb-bloom.sh

# To use the generated code without Go:
cargo test --manifest-path generated/leveldb-bloom/Cargo.toml --locked --offline --lib
```

The verifier checks file hashes, regenerates twice, and compares to the
checked-in Rust byte-for-byte. It deletes the copied Go source and removes
Go from PATH before Rust tests. Both Rust debug and release must match:

- 4,096 differential inputs across all public operations, including raw filter
  bytes and policy name, hit/miss bits, malformed or future-encoded filters,
  slice length/capacity, and changes to the entire caller-owned output
  backing buffer. Cases exercise buffer reuse as well as growth. Output SHA-256:
  `99508e60b1b9f09837968ed8bb3a12a1af7b2963603ec1c66ff70deec0a0ba80`.
- 16,416 raw binary64-to-uint32 inputs (thresholds, NaNs and infinities
  included) and one combined observation of five named-slice cases and two
  safely ordered snapshots. The verifier checks Go's actual `CVTTSD2SIQ`
  instruction in a separate pinned native witness.
- The unmodified original small-filter test fails when the generated stored
  probe count is deliberately zeroed. The compiler refuses potentially
  observable dynamic string-to-byte capacity, both directly and through a
  resolved method, and ambiguous evaluation order in a cast-enabled graph.
- A conversion such as `string(Named(b)) + mutate(b)` reads backing bytes,
  unlike a named slice header conversion. The pinned Go witness observes
  the mutation first. The compiler refuses that mixed expression,
  including nested and call-argument forms, instead of emitting a Rust
  read-before-mutation. Staging the snapshot in its own statement or as
  an earlier call's required argument remains supported and matches Go.

## What the compiler added

1. Direct conversions between a selected non-generic named slice and another
   slice with identical element type are header-only. Length, capacity, nil
   and backing aliasing survive; named byte slices can separately be copied
   into an immutable Go string without UTF-8 normalization.
2. Dynamic `uint32(float64)` follows the pinned Go target's low-32-bit
   result of a truncated signed 64-bit conversion, returning zero for the
   machine's invalid result. Rust's native saturating float-to-uint cast by
   itself would not match Go here. Other new unsigned widths are not claimed.
3. For a direct named-slice method receiving a dynamic byte conversion, reuse
   the existing checked contents-only proof on the exact byte argument
   and every reachable helper. Cap-observing forms, escaping aliases and
   dynamic dispatch are not admitted by this proof.

No performance claim, Go runtime, Rust dependency, or host-trig opt-in is
required.
