# Bounded reusable CPU workers

The two inputs are independent Go library witnesses: a wrapping recurrence
and a two-accumulator parity branch. Each starts two workers, reuses them for
a second batch, and writes its sole result per job into a fixed array by ID.
The TSV is an independent integer model, not native measurements.

Admission covers a single closed production library file from the proven Go
1.26.3 profile, with a single stock `sync` import and a single exported entry.
The Go compiler must resolve the actual fresh channels, WaitGroup, worker,
scalar helper and fields in the protocol. Only the proved worker and its
unobservable private result record are replaced by the typed queue adapter.
Extra public constants and types are refused, not dropped. The original helper
is emitted through the usual Go scalar lowering, and the usual file/manifest
path is retained. Readable layout, library dependency graphs, general
goroutines and the original sleeping Worker Pools adapter are not widened.

The coordinator submits every affine ID `b*K+j` once. A worker returns one
scalar for that ID, and the coordinator drains exactly K distinct results and
stores them by ID. Before the next phase, both queues have drained: every job
was taken and every result consumed. Therefore capacity at least K suffices
for each finite phase using the existing checked queue. `close(jobs)` happens
after the last drain even for zero jobs, wakes all idle workers, and the
scoped threads join before the result array is returned. If OS thread creation
fails before submission, the adapter closes the still-empty job queue before
the join during unwinding; the source assertion covers this ordering without
trying to exhaust OS resources. No output can observe
job completion order or queue state. Bounds are 1–8 workers, 1–8 phases and
0–128 jobs per phase, with capacity K–128. The scalar proof caps static AST
nodes (including folded values and shift operands), worst-case statement and
expression visits per job, and the aggregate worst case over all jobs.

## Qualification

From repo root with Go 1.26.3 Linux/amd64 and Rust 1.93.1 on PATH:

```sh
go test ./internal/compiler -run 'Test(BoundedCPUJob|ProveReusableCPU|BindFixedCPU|FixedCPUPool)'
go build -o /tmp/go2rust-fixed-cpu .
python3 scripts/verify/verify-fixed-cpu-pool.py /tmp/go2rust-fixed-cpu
```

Optionally pass `--before /path/to/pre-adapter-go2rust` to establish the two
originals' exact prior import refusal, and `--receipt /new/path.json` to retain
source, tool, executable and observation hashes. An inherited custom
`GOCACHEPROG` requires explicit `--allow-go-cache-prog`. The checker tests unchanged
recurrence and parity, renamed parity, zero jobs, one worker/job/phase,
and four workers across eight phases, repeating each call 32 times and
matching native Go output to Go-free Rust debug and release with the Go
source removed. The proofs check stable exact generation for both original
witnesses and the unchanged checked queue's bytes. Refusal cases cover
early/extra sends/results, early close, send-after-close, wrong IDs/handles,
effects, one-short/overlimit capacity, public declarations, expression/total
cost, and a non-default Go build profile. They must exit 2 with no crate and
are never executed; some would panic or deadlock.

No timing, fresh-vs-reuse comparison, generic concurrency claim, or result
from compilation is supplied with the source-only handoff. The actual native
runner and focused unit tests are required before treating this as verified.
