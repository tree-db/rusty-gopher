# Actual-emitter concurrent atomic baseline

The unmodified Go by Example **Atomic Counters** lesson starts 50 Go
goroutines, each making 1,000 sequentially consistent updates to one
shared integer. The actual generated Rust starts 50 scoped **OS threads**,
each executing real atomic instructions on the same word. The unchanged
lesson and each constant-width control translated and matched exactly when
executed. No handwritten Rust runtime was substituted for these comparisons.

| Case | One core Go / Rust | Four cores Go / Rust |
|---|---:|---:|
| Process-only, zero workers | 0.949 / 0.997 ms | 1.643 / 1.364 ms |
| 50 starts, zero atomic work | 1.339 / 3.558 ms | 1.524 / 4.211 ms |
| Fine, 64 × 256 updates | 1.150 / 3.402 ms | 1.594 / 4.313 ms |
| Coarse, 4 × 4,096 updates | 0.837 / 1.061 ms | 1.424 / 1.545 ms |
| Serial, 1 × 4,096 updates | 0.861 / 0.995 ms | 1.247 / 1.125 ms |
| Unmodified lesson, 50 × 1,000 updates | 1.373 / 3.161 ms | 1.845 / 4.216 ms |

On four cores the unchanged lesson uses **2.313 / 5.746 ms** of total
child CPU (Go / Rust), and **18 / 90.5** median voluntary process context
switches. On the same mask at identical total update count, the fine
variant uses **1.657 / 5.325 ms** CPU and **17 / 67.5** voluntary switches;
the coarse variant uses **1.468 / 1.698 ms** CPU and **15 / 15** voluntary
switches. These are OS context switches, not Go goroutine scheduling
events. The raw 720 rows are in [raw.csv](raw.csv); medians and paired
ratios are in [summary.csv](summary.csv).

**Interpretation.** The zero-work start control and the fixed-total
controls show that mapping fine-grained goroutines to individual native
threads is expensive on this workload. Coarsening identical work leaves
far less of a difference. These are process-inclusive results; no
startup-time subtraction or intrinsic per-thread cost is inferred.
All workers intentionally update **one contended atomic cache line**.
This is not a generic multicore conclusion, a CPU-heavy work result, or
a steady-state queue/pool reuse measurement.

## Measurement and replay

Ordinary native Go 1.26.3, Linux/amd64-v1, CGO off, compared to actual
Go-free Rust 1.93.1 release. AMD EPYC 9V74 host, one reported CPU/core ID
8 versus four distinct reported IDs 5–8, with Go GOMAXPROCS=1 or 4. Both
arms inherit identical affinity. Python reads child wall time
(`posix_spawn` through `wait4`), CPU (user + system) and process switches.
The measured program itself does not run a subprocess. Its result includes
process launch, worker launches, final one-line stdout and teardown. For
each mask/case, 30 alternating-order Go/Rust pairs checked child status
and exact stdout. A distinct fresh Cargo target and distinct Rust
executable digest are enforced per case.

Actual compiler SHA256
`326227cbea18b860056fdc67f709337364190551d3b8beb68fedc855c9f7a2c2`,
source tree `8ef34bebdb5fbe83f8db01bf5ef5c80facbc14e8`. It has the same
concurrency lowering as its main parent; the then-active RaBitQ change
does not target these files. All timed inputs are in `sources/`.
The Rust kernels in `emitted/` are the actual emitted files, not edited.
Per-case receipts pin all corresponding generated Rust inputs and both
native executable hashes. For an atomic case:

1. Create a temporary Go module using `sources/atomic.go.mod.in` as
   `go.mod` and its `sources/<case>.go.in` as `main.go`. Set
   `GOENV=off GOWORK=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0`;
   leave GOFLAGS/GOEXPERIMENT empty. Build its native Go executable with
   `go build -p 1 -buildvcs=false -o <go binary> .`.
2. Run `go2rust translate --source <Go module> --package . --tests omit
   --postprocess none --out <fresh output>`. Compare
   `src/ported/main.rs` to the included `emitted/<case>.main.rs.in`.
   Build Go-free `cargo build --offline --locked --release` in its own
   fresh Cargo target. Do not reuse a target across different same-named
   generated crates. This would invalidate a case even if two stdout
   checks expected the same numeric output.
3. Materialize the expected single line from `outputs.tsv` with a final
   newline, verify its listed SHA256, then run:
   `python3 measure_atomic.py --go <go binary> --rust <rust binary>
   --expected <case.expected> --single 8 --multi 5,6,7,8 --rounds 30
   --tmp <workspace-temp> --out <new raw.csv>`.
   Choose equivalent available distinct cores before replaying.

## Actual CPU-worker boundary

The unchanged Worker Pools lesson still translates. Its whole-command
matcher specifically requires stock `time.Sleep`, validated stdout
messages, and a multiply-by-constant result. Two bounded counterfactual
sources preserve its channel/worker shape while replacing the sleep
with actual CPU work. Both refuse atomically: keeping the time import
fails at `main.go:8:2` (only stock fmt is admitted in the fallback);
removing it still fails at `main.go:33:2` (unsupported control flow or
potential channel escape). Exact diagnostics and inputs are recorded.
No CPU-worker timing or handwritten replacement is counted.

## Upstream attribution

The Atomic Counters and Worker Pools examples (including the expressly
labelled constant or CPU variants and machine-generated Rust adaptations)
derive from [Go by Example at 0383d41ee84bd75e07cd5603944af1613477f421](https://github.com/mmcgrana/gobyexample/tree/0383d41ee84bd75e07cd5603944af1613477f421/examples),
copyright Mark McGranaghan, [CC BY 3.0 Unported](https://creativecommons.org/licenses/by/3.0/).
The stock source files here are byte-exact upstream; fixture variants are
not upstream examples.
