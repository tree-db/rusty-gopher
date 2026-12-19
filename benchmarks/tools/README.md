# Offline paired-benchmark receipt check

`python3 -I benchmarks/tools/check_paired.py benchmarks/pgio-append/recorded`
reconciles raw per-process data to the published summaries. This is a fast,
read-only check of the numbers, not a repeat run or a performance gate.

Go/Rust pgx append, sMetrics Hamming and int-append/TreeDB bitmap receipts
have different grids and units. Their adapters declare the expected workloads
instead of inferring them from files that may have lost rows. The common
verifier independently checks complete rounds, lane ordering, checksums,
iteration counts, units, three-decimal medians, consistent compiler lanes
and syntactically valid binary digests. Supply more than one directory to
audit several at once. Use the explicit `--initial-int-grid` flag only for
the superseded int-append pilot, not for its current four-density/trial grid.
No tool can authenticate the input binaries or physical timings from CSV
alone; rerun the pinned harness for that.

`python3 -I benchmarks/tools/test_check_paired.py` exercises a real pgx
receipt and nine mutations, including dropping an entire workload from
both raw and summary. There is no prescribed maximum slower/faster ratio.

For an additional `app,case,mode` harness, supply its independent plan:

```sh
python3 -IB benchmarks/tools/check_paired.py \
  --app-plan benchmarks/glob-literal/verification-plan.json benchmarks/glob-literal/recorded
python3 -IB benchmarks/tools/test_app_plan.py
```

A plan declares the source manifest digest, each timed workload and its
iteration count, and the separate fixed allocation count. `scaled_time` is
true for the standard runner (including its minimum of 100) and false for
an explicitly fixed schedule. Store and review the plan alongside the
benchmark driver, not inside the raw receipt. A forged plan and forged
matching measurements are not authentication; this is an independent
consistency check, not evidence a benchmark was executed.

### Paired effect sizes, not another gate

Add `--paired-effects` to an existing checker invocation for machine-readable JSON.
For every workload it compares **after with before in the same round**: how
many rounds were lower, higher or tied, and the median per-iteration change. The source iteration column (such as
`calls` or `ops`) identifies the original denominator; an operation can itself be a batch.
Time rows also report the median of the individual after/before ratios, not a
ratio of two independently reported medians. Counts use the difference in
allocator events per original iteration, so that zero to zero is well-defined. No effect-size
threshold, claim of significance, or cross-benchmark ranking is implied.
The Go and intermediate lanes do not enter the effect calculation but must
still pass the same full validation. Invalid inputs emit no partial JSON.

```sh
python3 -IB benchmarks/tools/check_paired.py --paired-effects \
  --app-plan benchmarks/glob-literal/verification-plan.json benchmarks/glob-literal/recorded
python3 -IB benchmarks/tools/test_paired_effects.py
```

For an opt-in cross-workload run on one source-verified compiler pair, see [the sweep quickstart and frozen plan](../suites/README.md). This is not a CI timing gate.
