# Private, read-only split results

Use a plain Rust vector for a proven private `strings.Split` result rather
than placing that vector behind an extra shared mutable wrapper. The
compiler identifies the actual stock function, one new local, a nonempty
constant separator, and typed uses consisting only of `len` or checked
element reads. With an alias, reassignment, mutation, capacity observation,
escape, or other unproved use, it keeps the ordinary Go slice representation.
The split, bounds, and index evaluation are unchanged. Returned string
elements continue to own the source backing they need.

The unchanged Go-Glob matcher exercises the optimization. In fresh output
from the compiler, only its ported `glob.rs` and shared `go_std.rs` golden
change; the Word search implementation from #345 is byte-identical, including
its dense-decoy fallback. This is not a search-algorithm change.

## Matched native replay

Go 1.26.3 and Rust 1.93.1 on one AMD EPYC 9V74 logical core, 18 counterbalanced
rounds. The Word-only Rust and Go comparators are the exact retained #345
release binaries, with their original pinned Go inputs and dense-interior
driver. All six orderings repeat three times; issued workload checksums match
both the comparator and the earlier #345 results. Allocator counting runs
separately from timing. These are medians of each lane, with an additional
median of within-round Rust ratios.

| Workload | Go | Word-only Rust | Word + private Split Rust | Paired new/old |
| --- | ---: | ---: | ---: | ---: |
| Mixed | 81.41 ns | 165.14 ns | 107.26 ns | 0.663 |
| All matches | 77.86 ns | 161.76 ns | 106.00 ns | 0.657 |
| 32 more clauses | 919.29 ns | 1,383.16 ns | 1,105.25 ns | 0.800 |
| Literal | 36.66 ns | 44.06 ns | 29.00 ns | 0.670 |
| Raw bytes | 65.30 ns | 103.49 ns | 65.74 ns | 0.638 |
| Wildcard only | 4.33 ns | 5.92 ns | 6.10 ns | 1.065 |
| 8 KiB late match | 0.242 µs | 1.498 µs | 1.440 µs | 0.975 |
| 8 KiB absent | 0.215 µs | 1.353 µs | 1.274 µs | 0.952 |
| 8 KiB repeated edges | 1.232 µs | 2.434 µs | 2.386 µs | 0.976 |
| 8 KiB dense wrong interior | 12.609 µs | 24.964 µs | 24.602 µs | 1.025 |

Mixed was faster in every pair, with one fewer Rust allocation (Go/old/new:
1/2/1) in all cases that split. Wildcard-only has no Split call and no
allocation in any lane; it was slightly slower (about 0.19 ns difference
between lane medians). Dense wrong interior is flat in this comparison,
not an improvement to long searching. Other programs and machine layouts
are not covered by these figures.

[Raw rounds](observed/raw.csv), [lane medians](observed/summary.csv),
[paired effects](observed/effects.csv), and [exact source/tool/binary
provenance](observed/environment.json) are retained. To reproduce the same
benchmarks with both compiler binaries:

```sh
python3 -I benchmarks/glob-literal/run.py --before WORD_COMPILER \
  --after SPLIT_COMPILER --out /new/results --extended --scale 2 --rounds 18 --cpu 8
bash scripts/verify/verify-private-string-split.sh WORD_COMPILER SPLIT_COMPILER
bash scripts/verify/verify-go-glob.sh SPLIT_COMPILER
```

Qualification on the exact new compiler includes all four unchanged
Go-Glob originals and 28,449 Go/Rust matches in each Rust profile;
1,032 independent malformed/valid-byte Split rows and bounds failures in
both profiles on both compiler versions; the unchanged Go by Example
String Functions lesson (also identical fresh emitted bytes to Word-only);
three shared-window graphs with 4,535 matches each per Rust profile; and
all five unchanged Word-index differential tests in both profiles. Separate
compiler-package test compilation was not repeated under the shared disk
limit.
