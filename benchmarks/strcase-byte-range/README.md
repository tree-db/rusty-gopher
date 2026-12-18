# Range directly over an immutable Go string's bytes

Rusty Gopher used to materialize a temporary slice for every
`for i, b := range []byte(s)`, even when the body never holds the slice.
For a plain local or parameter of exactly builtin string type the compiler
now captures the immutable string once and enumerates its raw bytes. There
is no copy of the underlying byte buffer, no new slice header allocation,
and no dynamic mutable slice borrow for each index. This is a byte range,
not a Unicode decode. Reassigning the Go variable mid-loop doesn't change
the captured string. Other conversion sources still follow the general path.

**Measured workload.** Unmodified strcase v0.1.0 ToCamel and ToSnake on
64 seeded byte strings per size; the timed loop consumes length and both
endpoints of each result. Full output parity is validated separately.
12 warm rotated, CPU-pinned timing rounds and separate allocation processes.
Go is a reference, not the before compiler. Environment, checksums, exact
compiler digests, individual samples (no threshold) in observed/.

| case | Original Go ns | Former Rust ns | New Rust ns | Former → new allocs per call |
| --- | ---: | ---: | ---: | ---: |
| Camel 12 B | 175 | 240 | 195 | 7.0 → 5.0 |
| Snake 12 B | 292 | 374 | 259 | 5 → 3 |
| Camel 128 B | 1,275 | 1,095 | 940 | 7.0 → 5.0 |
| Snake 128 B | 2,388 | 2,264 | 2,090 | 6 → 4 |
| Camel 4 KiB | 36,048 | 34,876 | 26,622 | 7.0 → 5.0 |
| Snake 4 KiB | 80,468 | 67,095 | 64,845 | 6 → 4 |
| Camel mixed/malformed | 1,040 | 962 | 675 | 7.0 → 5.0 |

For the nonempty workloads there are **two fewer allocations** per call.
The 4 KiB Snake timing is not a supported win: the median within-round
after/before ratio was 1.012 and only 5/12 rounds favored the change.
Other nonempty workloads had paired ratios 0.755–0.917 and 8–12/12
faster rounds. The empty bypass still allocates once on both Rust builds.
This does not remove other copies/allocations from the case converter.

Replay from root:

    bash verify-strcase-v010.sh
    bash verify-immutable-byte-range.sh
    python3 benchmarks/strcase-byte-range/run.py --before /path/to/old/go2rust --after /path/to/new/go2rust --cpu 0 --rounds 12 --out /new/path
    python3 benchmarks/tools/check_paired.py --app-plan benchmarks/strcase-byte-range/verification-plan.json benchmarks/strcase-byte-range/observed

The checked-in probe covers a source rebound mid-loop, malformed bytes, NUL,
byte-vs-rune positions, assignment form, empty inputs, labeled control flow
and a non-variable fallback. Package replay checks the ten original tests
and exact outputs of all nine real functions, including malformed strings.
