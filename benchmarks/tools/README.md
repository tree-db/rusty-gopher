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
