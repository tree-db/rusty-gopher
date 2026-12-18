# pgx wire reader: a single backing-store borrow per endian word

This times the real Go source for pgx's Reader and its before/after generated
Rust. Each call constructs a reader, reads the declared number of words from
one of 32 precomputed byte slices (each starts at offset one), and calls
Finish. A distinct seven-byte input checks the error path. No new pgx adapter
or special hash implementation is involved. The compiler's endian read now
checks the slice length and borrows its byte window once, instead of checking
and borrowing the same backing store again for each input byte. Writes and
reader allocation policy are unchanged.

| Work per call | Go ns | Generated before ns | After ns | Median within-round after / before | Rounds faster / 12 |
|---|---:|---:|---:|---:|---:|
| one 16-bit word |15.73|117.40|76.67|0.938|8|
| one 32-bit word |16.54|84.76|84.20|0.914|8|
| one 64-bit word |12.51|77.51|64.78|0.853|11|
| 16 × 64-bit words |123.24|692.85|502.14|0.700|10|
| 128 × 64-bit words |1091.14|5773.30|4094.17|0.720|11|
| truncated 64-bit word |848.95|618.19|619.07|1.094|4|

The first three time columns are medians of each lane separately; taking
the median ratio *within* rounds helps distinguish machine noise from a
consistent change. The clearer win is in the repeated complete reads.
There is **no speed win claimed for truncated input**; the paired estimate
is slower on this run despite nearly identical individual medians. Successful
generated calls still allocate once per reader (Go: zero). Truncation does
not enter the optimized endian routine.

Use Go 1.26.3 linux/amd64 and Rust 1.93.1 release; build immutable before
and after compiler binaries, then run
`python3 benchmarks/pgio-reads/run.py --before /path/to/before --after /path/to/after --out /empty/output --cpu 0 --rounds 12`
from the repo. The harness checks the pinned source before copying it once
for all three builds. The measured process order is counterbalanced on one
core; timing and allocation counts use separate processes and binaries for
Rust. See recorded/ for toolchain, CPU, compiler and source digests,
270 process measurements and medians. verification-plan.json is a separately
declared workload grid, not inferred from timing output. This is a local wire
decoder benchmark, not an end-to-end PostgreSQL benchmark.
