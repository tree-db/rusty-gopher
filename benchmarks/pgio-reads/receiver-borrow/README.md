# pgio Reader: borrow the receiver and byte window once

Pinned pgx pgio fixture e2af963, manifest
6b5e83a8a8c3341bfafe608d8499964ac24de31ac90f583188c97cccaf2717f3.
Baseline compiler source tree c96a851473f16709ee346f5c1d98a1974ebc28f4
(commit 1374cd4527e71f637cd2b2c3dc0f94a0c729a3b8); candidate compiler source
commit 6a916e30dac63af10bb768a415a5f4862f739033, tree
5c9ea41fe902ee1ebfb356043b38e20517723ba4. Compiler binary SHA-256 values,
toolchains (Go 1.26.3, Rust 1.93.1), and CPU are in
[environment.json](environment.json).

| Workload (per call) | Go ns | Before Rust ns | After Rust ns | Median paired after/before [IQR] | After faster |
|---|---:|---:|---:|---:|---:|
| u16-1 | 8.234 | 41.340 | 37.113 | 0.885 [0.813, 0.922] | 11/12 |
| u32-1 | 8.354 | 40.491 | 37.185 | 0.936 [0.854, 0.967] | 9/12 |
| u64-1 | 8.447 | 41.464 | 35.989 | 0.859 [0.773, 0.903] | 10/12 |
| u64-16 | 73.500 | 304.847 | 249.674 | 0.805 [0.731, 0.855] | 12/12 |
| u64-128 | 568.110 | 2272.573 | 1735.090 | 0.737 [0.698, 0.985] | 10/12 |
| short | 343.159 | 249.412 | 255.710 | 1.027 [0.974, 1.078] | 5/12 |

Complete reads improve, strongest for repeated work: 16-word calls
improved in all 12 pairs, 128-word calls in 10/12. Generated 128-word
reads remain roughly 3.1× the native Go time. The short-input path
did not show an improvement. Allocation counting was a separate pass:
successful calls 0/1/1 events per Go/old Rust/new Rust call, truncated
2.003/10.001/10.001; no Rust-vs-Rust reduction.

Twelve time rounds cycle all six orders twice, preceded by a discarded
warmup. Three separate instrumented allocation rounds. Each lane used
the same pinned CPU, workload and checksums. The median ratio and IQR
are from the paired rounds, not from the separate lane medians. Raw data
contains 270 measurements. The Go benchmark executable omitted only
-trimpath from the frozen benchmark runner: the local cache would
otherwise rebuild 26 standard packages. Heap profile, fixtures, original
protocol, counts and timer are unchanged. Do not compare absolutes to the
older host run or use it as an end-to-end Postgres measurement.

All 23 unchanged Go tests passed; debug and release passed all 23
without Go in PATH for both Rust compilers. All five actual Go/before
Rust/after Rust applications agreed on each of 48 controlled rows,
including live writes and three separate failure classes. Only three
statements in generated read.rs changed across the 18-file golden;
writes, tests, manifest and runtime are unchanged. The measured
production outputs match the correctness outputs after removing exactly
the benchmark-only entrypoint and allocator-count feature suffix.
The separate broad wire/order replay and compiler-internal test suite
were not run in this targeted check.

Build the two indicated compiler source trees on Linux/amd64 with
GOENV=off GOWORK=off GOTOOLCHAIN=local, empty GOFLAGS/GOEXPERIMENT,
GOAMD64=v1 CGO_ENABLED=0, and go build -p 1 -trimpath -buildvcs=false.
For the focused correctness run use verify-receiver-endian-window.sh
with the before and after compilers. For the broader store run use
verify-jackc-pgx-store.sh with the candidate compiler.

Replay the timing with a clean output directory:

    python3 -I benchmarks/pgio-reads/receiver-borrow/replay.py \
      --before /path/to/before --after /path/to/after --out /fresh/results \
      --cpu 0 --rounds 12 --scale 1.0

The replay verifies the harness and runs a private copy with the
documented Go-build flag change.
