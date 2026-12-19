# Levenshtein sequential row cursor: paired benchmark evidence

Rusty Gopher's #181 changes only the proven Levenshtein dynamic-programming row loop: a private fixed-length integer vector, read by one forward iterator and written into the other row. It does not change the edit-distance algorithm, the Go source, or the equal/empty bypasses. See the checked-in generated crate at generated/levenshtein-v102 and the compiler's adjacent-row proof tests for the implementation.

## What was measured

One pinned Linux/amd64 CPU, eight frozen 96-input workloads, 18 alternating matched blocks per workload. Each block invokes unchanged native Go, old emitted Rust, and new emitted Rust, using identical input and expected answer checks. Rust release wall-clock medians are shown separately from allocations and CPU counters. Times are per distance calculation.

| Workload | Native Go | Old Rust | New Rust | Paired new/old |
|---|---:|---:|---:|---:|
| 32×32 ASCII | 2.073 µs | 1.271 µs | 1.138 µs | 0.852 |
| 128×128 ASCII | 27.07 µs | 20.56 µs | 16.38 µs | 0.852 |
| Skewed lengths | 25.87 µs | 14.54 µs | 13.11 µs | 0.898 |
| Malformed UTF-8 | 32.46 µs | 23.70 µs | 17.83 µs | 0.752 |
| Unicode | 19.15 µs | 12.66 µs | 10.49 µs | 0.819 |
| Tiny mixed | 71.30 ns | 54.83 ns | 53.72 ns | 1.035 |
| Equal bypass | 9.57 ns | 14.20 ns | 12.23 ns | 0.927 |
| Empty bypass | 72.06 ns | 11.65 ns | 11.71 ns | 1.002 |

The last column is the median of block ratios, not a ratio of column medians. Tiny mixed was inconclusive: new Rust won 7/18 matched blocks. Equal/empty bypasses do not exercise this optimization. Isolated Rust allocation counts did not change. These numbers concern this library, not overall transpiler speed or TreeDB. Raw receipts retain the historical timings; a rerun measures the current machine, not the same event.

Actual timing used the #179 compiler and the adjacent-row candidate on #179. Exact #180/#181 qualification showed byte-identical timed Rust sources and build metadata. The optional untimed standard-library call-site audit sidecar only changed to reflect the later All/Values adapter registry entries; there was no live call-site or executable change. The repository references in endpoints.json identify the old #179 tree and the merged #181 tree that reproduce those program bytes. runner.txt and plan.json identify the measured runner, toolchains, and original binary hashes. No separate timing rerun on #181 is claimed.

## Verify and reproduce

The entire measured Rust source for both arms is materialized from pinned Git objects with per-file SHA-256 checks. The optional heap ABI is independently recorded and reconstructible; timing here uses default ABI. Use a non-shallow checkout containing the pinned commits. From the repository root:

    bench=benchmarks/edit-row/adjacent-cursor
    scratch=$(mktemp -d)
    (cd "$bench" && sha256sum -c SHA256SUMS)
    python3 -I "$bench/audit-timing.py" "$bench"
    python3 -I "$bench/materialize-endpoints.py" --repo . --out "$scratch/default"
    python3 -I "$bench/materialize-endpoints.py" --repo . --abi heap --out "$scratch/heap"

The offline audit independently recomputes every expected answer checksum and verifies all 432 paired timing records plus 48 isolated allocation records and their aggregate. Both complete Rust crates, unchanged Go source, pinned test inputs, expected answers, and original compiler/replay drivers are available through the recipe. scope/ records original Go and native Rust suite outcomes, cursor and refusal checks, and exact endpoint comparison. The differential tape of 68,368 inputs can be regenerated from the checked-in oracle/levenshtein/cases.py; the current oracle verification script checks its reference output.

To build fresh native Go and Rust drivers from the verified source, with the pinned toolchains in PATH and physical CPU index 7 available, then run the same benchmark without changing historical results:

    bash "$bench/replay.sh" . "$scratch/paired"

The scope/verify-emitter.sh script is an optional source-shape replay using two already-built exact go2rust compiler executables, a complete checkout, and the tracked proof test as its fixture source. See its usage for arguments. There is no timing gate.
