# CPU profile of the #343 8 KiB late match

Pinned target: merged #343, `1bd216032fba89405939df2bec80b2d7e326095a`.
The unchanged [Go-Glob workload](../main.go.in) searches for `*needle*`
after 8,192 `a` bytes, with a trailing `-` on every fourth call. All
calls match in this case. Nothing in the Go source was edited.

On Linux/amd64, the exact release binary from the #343 benchmark was
sampled in two separate runs through the benchmark entry point. Each
run called Go-Glob 700,000 times, and reported checksum 700,000.
The preload sampler used a 701,009 ns per-thread CPU timer on CPU 0; it
did not modify the release executable. The sampler logs instruction
offsets from its loaded PIE base. Its overhead is not included in any
reported wall-clock benchmark. There were 2,080 samples including 22
outside the executable. 2,003 landed at offsets 0x185b3 and 0x185c1
in the scalar first-byte loop of `strings_index_long` (96.3%).
This is statistical attribution, not instruction-retirement data.
The Go binary's `indexbytebody` contains SSE2 and AVX2 comparison
blocks; the static Go binary was not sampled by this preload tool.

## Prototype comparison

Go 1.26.3, Rust 1.93.1 release, fixed AMD EPYC CPU 8, GOMAXPROCS=1.
The prototype is the checked-in benchmark's generated Rust with only
the runtime scan changed; this table is **not** an exact later
compiler-head replay. Twelve paired rounds in every case used all six
orders of the three binaries, twice. Every checksum was checked.

| Benchmark | Go | #343 | Eight-byte prototype |
|---|---:|---:|---:|
| 8 KiB late match | 0.230 μs | 5.133 μs | 1.385 μs |
| 8 KiB miss | 0.187 μs | 4.936 μs | 1.356 μs |
| 8 KiB repeated endpoints, wrong center | 1.295 μs | 6.410 μs | 2.468 μs |
| 32 adjacent clauses | 941 ns | 1,407 ns | 1,421 ns |
| Ordinary mixed | 80 ns | 163 ns | 170 ns |

The block filter won 12/12 pairings for each 8 KiB case. The ordinary
controls are not claimed faster; the search block is not entered on
those inputs. A high-density wrong-interior case that passes all three
probes is an additional release control, distinct from the wrong-center
case in this table.

To reproduce the sampling of an existing release executable on a pinned
allowed CPU from Linux x86-64 (the measured executable and its source
revision should be recorded before the run):

```sh
cc -shared -fPIC -O2 cpu_samples.c -o cpu_samples.so
taskset -c 0 env LD_PRELOAD="$PWD/cpu_samples.so" /path/to/after-time long-late 700000 time
objdump -dC /path/to/after-time
```

The printed workload checksum must equal 700000. Profile offsets and
the exact Rust binary checksum are not stable across relinking.

## Actual compiler-emitted replay

The recorded [18-round extended replay](compiler-replay/summary.csv)
used the compiler with the source-template change against the #343
compiler. The Go source and Rust harness are common across both
compilers. A dense-interior control extends the driver (and changes its
linked binary relative to the historical timings above). All checksums
matched. Native Go, #343-generated Rust, and candidate-generated Rust
respectively:

| Benchmark | Go | #343 | Candidate |
|---|---:|---:|---:|
| 8 KiB late match | 0.232 μs | 2.626 μs | 1.368 μs |
| 8 KiB miss | 0.223 μs | 2.534 μs | 1.333 μs |
| 8 KiB wrong center | 1.271 μs | 6.156 μs | 2.392 μs |
| 8 KiB collisions passing all three byte probes | 12.223 μs | 34.419 μs | 23.821 μs |
| Ordinary mixed | 86.1 ns | 164.1 ns | 168.6 ns |

This does not change allocation counts. The four unchanged Go-Glob
tests and 28,449 byte-exact observations pass in Go-free debug/release
Rust with the actual compiler and its freshly emitted output matches
the updated golden. The dedicated block-search replay adds 24,000
seeded cases and explicit tests of boundary, high-bit, dense fallback,
and earliest-match behavior.
