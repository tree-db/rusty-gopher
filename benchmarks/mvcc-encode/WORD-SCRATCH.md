# The timestamp does not need heap-backed slice storage

Once the namespace prefix is fixed, the two allocations left in a
spare-capacity TreeDB MVCC key encode are the temporary `[8]byte` timestamp
word. Its sole purpose in the original Go is holding a big-endian timestamp,
then appending its eight bytes to the output. The compiler now keeps such a
word in one stack cell. It checks the **typed bindings**, exact width, order,
scope and use count: a declaration, a standard BigEndian/LittleEndian
PutUint16/32/64, and an append of the complete array into its destination
in the same straight-line block. A retained alias or any other use, a short
array, a partial view or an effectful value expression takes the ordinary
shared-slice path. Go's append implementation and growth policy are reused.

**Incremental result, adding only the timestamp change:** the generated
complete encoder goes from 2 to 0 allocations when the caller supplies
space, 4 to 2 on a forced grow. For an empty key, median time falls from
202.38 to 176.75 ns; an 8-byte key went 369.86 to 352.29 ns, a 64-byte
key 1462.85 to 1450.13 ns. Zero-timestamp and namespace-only controls do
not pass through the timestamp store. Their paired timings vary (zero-error
ratio 1.196, despite unchanged allocation counts); do not infer a fast
error path from this change. Full 16-round paired results, including those
controls: [incremental raw data](recorded-word-bench/raw.csv).

**Both changes, directly measured.** This is a separate 18-round run,
unmodified pre-prefix compiler versus the final compiler, not multiplied
speedups from earlier runs. Each row is the same public API and input in Go
and both generated Rust versions. Nanoseconds are per call; the paired
ratio is the median of the individual within-round after/before ratios.

| Work | Native Go ns | Old generated ns | New generated ns | Paired ratio (rounds faster) | Generated allocations |
|---|---:|---:|---:|---:|---:|
| Namespace prefix, room |5.83|45.80|36.30|0.751 (18/18)|2 → 0|
| Namespace prefix, growth |55.28|99.56|76.96|0.773 (16/18)|4 → 2|
| Encode empty key, room |14.94|191.07|160.03|0.833 (17/18)|4 → 0|
| Encode 8-byte key, room |35.77|407.04|340.42|0.819 (16/18)|4 → 0|
| Encode 64-byte key, room |213.33|1532.80|1511.93|0.981 (10/18)|4 → 0|
| Encode 8-byte key, growth |105.53|389.68|371.94|0.973 (11/18)|6 → 2|
| Invalid zero timestamp |6.15|26.42|27.36|1.052 (8/18)|unchanged (near zero)|

The important win is four unnecessary allocation events removed per
preallocated successful encode. **Matching Go's zero allocation count
doesn't match its speed**; on eight-byte keys Go is still roughly 9.5×
faster here. The 64-byte test shows why allocation count alone cannot
explain all the time. Process rows, checksums, source/compiler identities
and independent per-case counts: [direct comparison](recorded-word-combined/).
Both incremental and combined runs used the exact driver documented in
[README](README.md), on one pinned core; neither is a database benchmark.

Replay compiler proof accept/refusals with `go test -run TestExactEndianTempShape ./internal/compiler`.
`./verify-endian-word-temp.sh /path/to/go2rust` tests all six combinations
of byte order and width, forced growth, spare capacity, backing aliases
and an intentional short write; the Go and two native Rust oracles must
agree on every byte, length, capacity, nil state, and panic occurrence.

[Separate seven-round composition replay with exact commit and raw receipts.](COMPOSED-REPLAY.md)
