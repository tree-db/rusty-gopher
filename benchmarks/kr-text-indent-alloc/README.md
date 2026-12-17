# Allocation diagnostic: kr/text IndentBytes

A 4 KiB input (256 lines of 15 letters plus newline) is passed to
`IndentBytes` with prefix `"> "`. Each executable runs three warmed blocks
of 200 iterations. Both drivers compare the entire output to the expected
4,608 bytes outside the measured interval. The native tools are pinned to Go
1.26.3 (Linux/amd64 v1, heap/no-inline) and Rust 1.93.1 (release).

| Implementation | Allocation calls per operation in each block |
| --- | ---: |
| Original Go | 13 |
| Generated Rust before | 4,122 |
| Generated Rust after | 26 |

The Rust-to-Rust change removes exactly 4,096 temporary allocations per
operation: the per-byte `append(res, c)` no longer creates a heap vector.
The byte output and the Go capacity/growth profile are unchanged. Rust's
counter includes calls to `System.alloc`, `alloc_zeroed` and `realloc`;
the Go driver uses `testing.AllocsPerRun`. These are allocation counts for one
function, not general memory, throughput, or latency claims.

Build the compiler from the revision immediately before the singleton append
change into a separate binary, then invoke this script on the optimized branch.
An optional second argument uses an already-built optimized compiler.

```sh
# Run the first command from a checkout before the singleton-append change.
go build -buildvcs=false -o /tmp/go2rust-before .
# Run the second command from the optimized checkout.
./benchmarks/kr-text-indent-alloc/replay.sh /tmp/go2rust-before
```

The script uses the original `kr/text` files checked into this repository,
the exact selection/profile from `verify-kr-text.sh`, and no Go or network at
Rust execution time. See [observed counters](observed.tsv) and the
[correctness replay](../../verify-single-append.sh).
