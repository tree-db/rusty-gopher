# Reading a pgx CString without copying the rest of the message

pgx's unchanged Reader.CString calls bytes.IndexByte on the unread suffix, returns a view up to the first NUL, and advances the cursor. The old Rust helper copied that whole suffix to a Vec before searching. The new helper searches the same visible bytes under a scoped read-only borrow and returns an integer, so neither a borrow nor a new buffer escapes. The search still visits every necessary byte up to the first match, or all bytes if it is missing. It does not make all delimiter searches constant-time.

On one message containing 512 eight-byte fields, the wire input is only 4,608 bytes. The old helper copied 4,608 bytes on its first call, 4,599 on its second, down to 9 on its last: 1,181,952 bytes. The separate Rust allocator probe measured exactly that difference: **1,182,032 → 80 requested bytes**. The one remaining allocation occurs when constructing the reader; returning an encoded field still returns a view.

| Message shape | Go µs | Rust before → after µs | Rust allocation events | Rust requested bytes before → after | Paired time ratio; faster rounds |
|---|---:|---:|---:|---:|---:|
| One 8-byte field | 0.043 | 0.233 → 0.174 | 2 → 1 | 89 → 80 | 0.788; 11/12 |
| One 4,096-byte field | 0.319 | 6.112 → 4.850 | 2 → 1 | 4,177 → 80 | 0.914; 10/12 |
| One 8-byte field, 8 KiB untouched tail | 0.023 | 0.353 → 0.131 | 2 → 1 | 8,281 → 80 | 0.348; 12/12 |
| 64 eight-byte fields | 2.211 | 9.318 → 5.099 | 65 → 1 | 18,800 → 80 | 0.730; 12/12 |
| 512 eight-byte fields | 20.572 | 92.315 → 40.920 | 513 → 1 | 1,182,032 → 80 | 0.400; 12/12 |
| Missing NUL in 4,097 bytes | 1.305 | 6.068 → 3.953 | ~9 → ~8 | 4,453 → 356 | 0.822; 10/12 |
| Re-read after that failure | 1.177 | 7.946 → 4.684 | ~9 → ~8 | 4,453 → 356 | 0.843; 9/12 |

Go is still faster in every timing cell. The 12 per-language medians and the paired median ratios are distinct summaries; do not divide or multiply them to reconstruct results. Counters were kept out of timed Rust binaries. No throughput or size claim for all pgx, SQL, networking, or a database. The error path legitimately allocates to construct its error, and the second read sees the sticky error instead of searching again.

Each call parses an offset view into a prebuilt message, constructs the real reader, consumes the returned lengths and first/last bytes, and checks the remaining count (and expected nil or error). Native Go and both generated versions use one file-hash-verified copy of the unchanged pinned dependency and produce identical workload checksums. The compiler still evaluates all Go arguments before the helper borrows; a needle expression that writes through an alias is visible to the search. A missing match returns -1 without looking beyond the view.

Build the qualified Go 1.26.3 / Rust 1.93.1 Linux/amd64 baseline and candidate compilers and run:

```sh
python3 -IB benchmarks/pgio-cstrings/run.py --before /absolute/base --after /absolute/candidate --out /new/run --rounds 12
python3 -IB benchmarks/tools/check_paired.py /new/run --app-plan benchmarks/pgio-cstrings/verification-plan.json
python3 -IB benchmarks/pgio-cstrings/requested_bytes.py --run /new/run --out /new/requested-bytes
./verify-index-byte-borrow.sh /absolute/candidate
./verify-jackc-pgx-store.sh /absolute/candidate
```

The [original timing and event counts](observed/raw.csv) use alternating lane order and one pinned CPU. The separate [requested-byte run](allocated-bytes/raw.csv) is six alternating Rust-only rounds, counting alloc/alloc_zeroed requested sizes and realloc's new size. It is not peak or retained memory. The shared adapter is included in many generated packages; mechanical golden updates do not assert a performance change in code that never calls it. The only actual checked-in generated callers found in this revision are pgx, strictjson and txtar.
