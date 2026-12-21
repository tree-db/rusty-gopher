# TreeDB read-path dependency: signed decimal integers

[TreeDB 22da8809](https://github.com/tree-db/treedb/blob/22da88099fea4148bbf2580222b52508132bce8b/query/expr.go#L5231)
uses `jsonparser.ParseInt` in query expression evaluation. The same version's
[Mongo find planner](https://github.com/tree-db/treedb/blob/22da88099fea4148bbf2580222b52508132bce8b/protocol/mongo_gateway/find_planner.go#L1772)
also uses it. The [public wrapper](https://github.com/buger/jsonparser/blob/a69e7e01cd4ad67bdfd3ac2c080b9212af16f4b0/parser.go)
delegates to this exact `parseInt` leaf and distinguishes malformed input from
overflow. The replay is **not** a port of the wrapper, planner or JSON grammar.

The [input slice](../../../upstream/jsonparser-v112-decimal) contains two complete
upstream files, their original go.mod and MIT license from jsonparser v1.1.2 at
`a69e7e01cd4ad67bdfd3ac2c080b9212af16f4b0`. File digests are checked before
use. The original `TestBytesParseInt` runs unmodified in Go and in generated
native Rust debug and release. Three original benchmarks are explicitly outside
this unit replay. No compiler logic was changed.

## Independent discriminator

A separately compiled Go observer and a Rust consumer of the generated library
read the same hex-encoded inputs and emit the full (signed value, accepted,
overflow) tuple. A third observer uses Python arbitrary-precision integers on
the maximal decimal prefix. It does not reproduce the implementation's
threshold, multiply, or wrapping-add logic. Inputs cover all 256 one-byte
strings, a short Cartesian product, signed and unsigned boundaries, leading
zeroes and deterministic longer sequences. Both Rust profiles execute with
an empty PATH.

A selected subtlety: `18446744073709551615x` is malformed, not overflow; the
prefix fits uint64, and the trailing letter is examined before the final
signed-range check. In contrast `18446744073709551616x` overflows *before*
the letter. The leaf also accepts just `-` as zero; this is a fidelity
observation, not a claim about what JSON text a caller accepts.

Changing the generated unsigned multiply guard from `>` to `>=` leaves the
original unit test green. The independent comparison catches the distinct
results, including the first example above. In a separate control, changing
only the original test's expected value for input `1` to `2` must fail the
named translated test in both profiles and print the expected/observed
disagreement. This guards against reporting a passing but empty test body.
The 6,325-record corpus count and tape digest are pinned before replay.

## Replay

On Linux/amd64 with Go 1.26.3, Rust 1.93.1, Python 3.9+ and a C linker:

```sh
scratch=$(mktemp -d)
go build -p 1 -buildvcs=false -o "$scratch/go2rust" .
python3 -IB scripts/verify/jsonparser-decimal/verify.py \
  --binary "$scratch/go2rust" --out "$scratch/evidence"
```

The output directory must not exist. It contains original inputs, test-root
selection and mapping, the generated and mutated crate, build/run logs, input
tape, per-record outputs and summary. At compiler `9f23037c`, 6,325 unique
inputs agreed in both unchanged profiles; the mutant changed 48 outputs.
Reference result SHA-256:
`8e900e2204397b2a6f6947579ab8a6173479f717f0274572d1ae5b6b57b1bdd7`.
