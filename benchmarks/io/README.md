# Slice I/O copy benchmark

This measures the unchanged Go 1.26.3 `saferio` and `slicereader` packages and
their generated Rust, not storage hardware or a database. Input is a
pre-built resident byte image. Both binaries perform the same API operations
and must match bytes processed, input digest, output witness and final
buffer digest on every sample. Final digests and input generation are outside
the stopwatch; the record parser folds a small witness into its timed loop.

## Measured change: paired Rust release builds

| Workload | Previous median (range) | Candidate median (range) | Median change | Allocations |
| --- | ---: | ---: | ---: | --- |
| Chunked 24 MiB + 4 KiB ReadDataAt | 18.47 ms (16.02–22.97) | 11.91 ms (10.48–19.58) | −35.5% | 92.43 → 44.42 MiB/op |
| Randomized 4 KiB ReadDataAt | 474 ns (450–980) | 425 ns (387–445) | −10.4% | 8,240 → 4,144 B/op |
| Read to a reusable 64 KiB buffer | 5.74 µs (5.35–8.53) | 3.72 µs (3.37–4.85) | −35.1% | One 64 KiB temporary per call → none in steady state |
| LE/ULEB128/readonly string record | 154.7 ns (148.8–283.6) | 136.8 ns (126.0–161.3) | −11.6% | 3 → 2 heap allocations/record |

Seven warm samples per variant in alternating order, Xeon Platinum 8573C,
Linux/amd64, one pinned CPU, Rust 1.93.1 release defaults. The previous
compiler is `48c21fc`; the candidate changes the shared copy/append runtime
and the readonly byte-string copy only. The 4 KiB timing was less stable
across runs than its allocation reduction. Rust remains materially slower
than Go at short record parsing; this avoids one copy, not Go's borrowed
zero-copy representation. No disk, syscall, protocol, or end-to-end claim.

### Go controls, run separately

The portable Go oracle uses Go 1.26.3, GOAMD64=v1, one CPU,
`GOMAXPROCS=1`, `GOGC=100` and `-d=variablemakethreshold=0` (the repository's
heap-profile comparator). The seven-sample pinned Go vs unmodified Go
build control matched results: 8.75 vs 7.70 ms extent, 831 vs 870 ns page,
4.33 vs 4.18 µs bulk, and 12.9 vs 12.4 ns per record. These timings are from
different runs than the paired Rust improvements above.

## Run it yourself

Use Linux amd64, Go 1.26.3, Rust and Cargo. Pick a CPU allowed by the machine,
and a scratch directory that does not yet exist. From the repo root at this
commit:

    bash benchmarks/io/prepare.sh HEAD^ HEAD /tmp/rusty-io-bench
    cd /tmp/rusty-io-bench
    python3 measure.py --cpu 0 --samples 7 --out go-vs-rust
    python3 measure-go-default.py --cpu 0 --samples 7
    python3 measure.py --cpu 0 --samples 7 --variant=-after --out rust-before-after

When starting from a later checkout, substitute the two explicit commit IDs.
The setup compiles both archived generated SDK packages without changing their
source; the only additions are the separate Rust driver and its feature flags.
Measurements provide CSV rows and summary files. [Recorded rows](results/)
include sample 0 (discarded preflight) and separate allocation rows; the
reported medians use samples 1–7. Rust allocation counting is
a separate opt-in build, not part of the timing sample. Go reports allocation
counts outside its stopwatch. Reuse binaries and vary the interleaved samples
rather than comparing single fastest numbers. The Go executable also accepts
`-cpu` and `-heap` for separate profiling runs. Example:

    taskset -c 0 env GOMAXPROCS=1 ./bin/go-stock -workload extent -count 80 -cpu extent.cpu
    go tool pprof -top ./bin/go-stock extent.cpu

The Go extent sample was dominated by memmove and zeroing; the bulk profile
was essentially memmove. The short Go record batch is too brief to infer a
CPU breakdown from that sample. Rust allocation measurements are from the
counting driver, not a sampled Rust CPU profile.

Correctness is gated separately by `verify-copy-ownership.sh` for both overlap
directions, disjoint stores, nil/empty, non-Copy string elements and preserving
alias identity when append grows. The full saferio and slicereader qualifiers
retain their original Go files, cursor/panic and all-output comparisons, plus
deliberate lost-write and wrong-string/unsafe controls.
