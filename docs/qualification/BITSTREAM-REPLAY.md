# Untouched Go bitstreams and shared byte views

[Upstream dgryski/go-bitstream](https://github.com/dgryski/go-bitstream/tree/3522498ce2c8ea06df73e55df58edfbfb33cfdd6)
is stored as the unchanged production/test pair and MIT license in
`upstream/go-bitstream`. The upstream ref had no module file. The local
`go.mod` is only a replay wrapper. The [Rust implementation](../../generated/bitstream/src/ported/bitstream.rs)
and [upstream tests in Rust](../../generated/bitstream/src/ported/bitstream_test.rs)
are generated automatically, with no dependency on Go at runtime.

```sh
cd generated/bitstream
cargo test --offline --locked
cargo test --offline --locked --release
```

From the compiler repository root with Go 1.26.3 Linux/amd64 v1 and Rust
1.93.1:

```sh
bash scripts/verify/verify-bitstream.sh
bash scripts/verify/verify-leaf-io-array.sh
bash scripts/verify/verify-live-buffer-proof.sh
bash scripts/verify/verify-buffer-import-graph.sh
bash scripts/verify/verify-live-buffer-wordwrap-mix.sh
```

Both Rust modes replay the six unmodified tests and match 708 records
covering bit boundaries, reserve/grow/slide capacities, mutable aliases,
simultaneous read count and EOF, and old versus new interface receivers.
The actual Bytes backing can be mutated before the next buffer change;
a capacity-preserving snapshot mutant fails that check. A broken
bit writer fails the unmodified test. Valid but unsequenced operand
shapes are refused, not silently reordered. No timing comparison is
claimed. The I/O rebind scope requires leaf-owned local dynamic
receivers so the compiler does not create uncollectable ownership cycles.

The live-buffer proof exercises escaping Go slice capacities (not an
inlined read-only constant), direct and helper-mediated capacity refusal,
explicit copy and byte-only positive paths, and the enclosing order of
concrete, boxed and helper-mediated writes. A literal-nil input is writable;
an unrelated nonnil shared seed is still outside the writable graph.

The import-graph replay checks inferred receivers in separate packages and
files, with the constructor emitted both before and after callers. It
also checks the alias, capacity, order and profile boundaries, and verifies
that omitted tests and an unrelated method called Bytes do not install
the runtime.

The WordWrap integration replay independently checks live capacities for
Rune writes, resets, exact concrete transfers (including self-transfer),
zero buffer handles and freshly reserved capacities. The older terminal
owned path can coexist separately; an unsupported dual-use variable still
rejects.
