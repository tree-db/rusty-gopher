# Fixed CPU-pool benchmark (informational)

This measures the deterministic, bounded fixed worker pool introduced in
[#352](https://github.com/tree-db/rusty-gopher/pull/352). It is **not** a
correctness gate, a scheduler change, or a benchmark of general goroutines.

Each timed sample performs eight phases with four configured workers. **Fresh**
calls the actual single-phase Run eight times; **reused** calls the actual
eight-phase Run once. The same real Go pool template produces both: only its
phase count differs. The recurrence uses job ID masked by K−1 within each
nonempty phase, so the same logical seed is evaluated in each corresponding
phase even though reused returns absolute IDs. Both drivers flatten the complete
arrays in order and validate each indexed answer against a separate Python
integer model, after the clock stops. Idle has no jobs but still starts, closes
and joins the worker pool.

| Workload | Jobs per phase | Recurrence iterations per job |
|---|---:|---:|
| Idle | 0 | 0 |
| Fine | 64 | 7 |
| Coarse | 8 | 900 |

The compiler actually translates every Go library. The verifier checks the
source-to-file manifest, shared Queue bytes, scoped OS worker start, and call
to the ordinarily emitted scalar helper. It links separate **Go-free Rust
release** callers to the unmodified generated crates, built offline with no
new dependencies. Each has a distinct build target. The Go callers build and
run the same source library from the fixed Go profile. Nothing here substitutes
handwritten Rust pool or kernel code; only the measurement callers are written
separately.

A sample starts just before calling Run (or the eight fresh Run calls) and
stops after collecting the flattened array. It therefore includes real
worker start, queue work, close and join, as well as returning/copying the
result arrays. It is not a pure thread-start or arithmetic measurement; the
different returned array sizes and wrappers are part of the end-to-end
comparison. It excludes process startup, warmups, correctness comparisons
and reporting. Every case runs with one and four CPU affinity masks on the
same four distinct physical cores on one socket. Worker count stays at four
and the Go baseline uses GOMAXPROCS=1 or 4 respectively. Pinning does not
guarantee an idle host or sufficient CPU quota. Use an otherwise quiet
runner with four available physical cores and sufficient cgroup quota; keep
the recorded topology and do not generalize timings to a different host.

The four language/protocol orderings are counterbalanced within each block of
four rounds. Raw rows are timed observations, not process-total elapsed time.
Summary timings are medians of per-round medians; ratios use the matched
round, never unpaired timing archives. Idle is a control, not something to
subtract from real workloads. Opt-in Go CPU profiles are drawn from the same
native executables in separate untimed coarse runs, after all measurements;
their sample totals do not enter the paired summaries.

## Reproduce on a sufficiently provisioned Linux/amd64 runner

Place Go 1.26.3, Rust 1.93.1 and ordinary system linker tools on PATH; reserve
four same-socket physical cores and set TMPDIR to a scratch directory with
room for temporary Go and Rust builds. For #352 specifically, build the
compiler from clean commit b843564fe03850bcf6a33ba98eed6f248a0a6f9c. If
the benchmark script is not present at that commit, run this script from its
own repo checkout against that same compiler executable. The runner verifies
and archives its executable SHA256; the source commit is operator-provided,
not inferred from the hash.

    python3 -IB benchmarks/fixed-cpu-pool/bench.py --self-test

    python3 -IB benchmarks/fixed-cpu-pool/bench.py \
      --compiler /absolute/path/to/go2rust \
      --compiler-sha256 "$(sha256sum /absolute/path/to/go2rust | cut -d' ' -f1)" \
      --cpus 5,6,7,8 --out /new/evidence/directory

Use actual allowed physical indices instead of the example. Add --profile-go
for the separate Go CPU profile. The evidence directory contains inputs.json,
six actual emitted trees and matched source witnesses, raw.tsv, optional pprof
profiles/tops, and a summary.json completion marker. No output or timings are
checked in from the source-only staging. Required CI remains unchanged.

## Hosted informational run

The separate Informational fixed CPU pool benchmark workflow has paths for
this directory and its own workflow, and can also be run manually. It sets the
Rust 1.93.1 selection explicitly before resolving rustup's shim, then checks
the real isolated rustc and Cargo binaries; the runner's default is not used.
It builds one pinned Go compiler and runs four counterbalanced rounds, three timed samples
and one warmup per observation. The timing sweep after native builds has a
60-second wall deadline. If four distinct physical cores on one socket are
not exposed, the visible CPU quota is below four, or cgroup v2 CPU quota
cannot be verified, automatic mode reports one-core results and an explicit
four-core skip reason. An explicit four-core request refuses in those cases.
The runner resolves the process's cgroup against /proc/self/mountinfo and
reads cpu.max up to the widest matching visible mount root. The [kernel
documentation](https://docs.kernel.org/admin-guide/cgroup-v2.html#cpu-interface-files)
defines cpu.max only on non-root cgroups. At mount root /, ENOENT is recorded
as not applicable only at a genuine unified root with an available v2 CPU
controller and absent cgroup.type. A delegated or namespace root does not
qualify. CPU membership in v1, unavailable v2 CPU or a missing non-root
quota file keeps the quota unresolved; this benchmark does not infer v1 limits. The
receipt does not invent a max/period value for the genuine root. Hardware or
quota constraints outside the visible hierarchy are not inferred.

Hosted uploads are limited to raw.tsv, summary.json, inputs.json and
equality.tsv. The last records each native process's independently parsed
indexed result digest and number of iterations verified in that process.
Before upload, the verifier checks every expected Go/Rust and fresh/reused
pair, all samples, the digest and the declared CPU matrix. No binaries,
generated crates, profiles or caches are uploaded. This is a separate
non-required benchmark workflow and does not modify the required CI.
