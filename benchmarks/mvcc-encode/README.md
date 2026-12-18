# TreeDB MVCC: the fixed namespace prefix was allocating twice per append

At TreeDB revision `ef5b689e700fb691bec07e7f472feca7be443453`,
`AppendNamespaceLower` appends a nine-byte, package-level array to the
destination. The original generated code copied the Rust array into a new
Vec and allocated shared Go slice storage, only to immediately copy those
nine bytes into the destination. The optimized compiler takes the ordinary
fixed-array value **once** after evaluating the destination and passes it
straight to the existing append implementation. No shared ownership is
borrowed across user code. It applies to full views of package-level byte
arrays of length 0 through 64, not arbitrary slices or partial views.

The Go and generated Rust harnesses invoke the real public package API.
Inputs are 32 preconstructed, varying keys. Destination views start at a
nonzero offset with an initial byte and either spare capacity or none.
The zero-timestamp error returns before writing. Timing and allocator counts
use separate processes; each median is from the respective lane. Ratios
compare before/after within the same counterbalanced round.

| Public operation | Go ns | Before ns | After ns | Paired after/before | Generated allocations: before → after |
|---|---:|---:|---:|---:|---:|
| AppendNamespaceLower, room |6.59|47.13|39.48|0.814 (14/16 faster)|2 → 0|
| AppendNamespaceLower, growth |52.71|102.16|78.02|0.739 (16/16)|4 → 2|
| Append, empty key, room |13.79|193.12|181.51|0.939 (13/16)|4 → 2|
| Append, 8-byte key, room |40.01|348.70|348.08|0.984 (9/16)|4 → 2|
| Append, 64-byte key, room |201.01|1445.69|1468.41|0.987 (8/16)|4 → 2|
| Append, 8-byte key, growth |91.12|412.09|389.65|0.921 (11/16)|6 → 4|
| Append, invalid zero timestamp |6.46|32.89|30.67|1.000 (8/16)|unchanged (near zero)|

**Takeaway:** the public prefix operation is faster and makes two fewer
allocations. The complete successful key encoder also makes two fewer
allocations, not a strong wall-time win on ordinary 8/64-byte keys.
The remaining timestamp array and byte-at-a-time escaping are different
costs. This is not a TreeDB read/write throughput claim. The Go benchmark
is compiled from the original source with its authentic go.mod and go.sum,
not an imitation of the encoding.

**Reproduce.** With Go 1.26.3 linux/amd64, Rust 1.93.1, and an available
CPU number (0 here), use
`python3 benchmarks/mvcc-encode/run.py --before /path/to/before --after /path/to/after --cpu 0 --rounds 16 --out /new/output`.
The loader checks all files against the pinned TreeDB manifest and uses one
frozen copy for every compiler. The measured candidate used an equivalent
compiler build before formatting-only cleanup; its whole generated workload
crate was separately compared byte for byte with the final compiler's.
`recorded/` includes the raw checksums, process order, medians, and exact
CPU/compiler digests. `verification-plan.json` is independent of those
outputs. Reproduce the compiler's narrower semantic controls with
`./verify-static-byte-append.sh /path/to/compiler`.

[Follow-up: eliminating the timestamp scratch allocation, including a directly timed combined comparison.](WORD-SCRATCH.md)

[Measured removing redundant slice-header clones in the escape loop](BYTE-LOOP.md).
