# Compare two borrowed byte windows for a proved ASCII string reduction

The unchanged sMetrics Hamming function ranges over the starting byte
positions of runes of its first string, compares the bytes at those positions,
and increments a private integer. It does **not** compare decoded runes or
all raw bytes in arbitrary strings. The emitter recognizes this exact
type-checked loop over ordinary by-value builtin string parameters. If the
first string is ASCII and the visible byte lengths match, compare borrowed
bytes and add the count once, using wrapping Go int arithmetic. The second
string need not be ASCII. A malformed or multibyte first string, or unequal
lengths, keeps the byte-identical old loop with its original bounds checks
and first-string-dependent offsets. The current output/storage ABIs do not
change. No named strings, addresses, captures, temporary receivers,
computed indices, effectful loop bodies or generic specializations qualify.

Before measuring, use the pinned Go1.26.3/Rust1.93.1 toolchain:

    python3 -I -B scripts/verify/verify-string-mismatch-range.py OLD NEW FRESH_RECEIPT

This validates byte-exact changed output at original Hamming, runs the
original public API through pinned Go and both native Rust versions, and
drops the ASCII guard in a deliberate failing mutant. Include the existing
seven upstream-unit replay (`verify-smetrics.sh NEW` after updating only
actual emitted snapshot bytes) and the old range/index proof replay
(`verify-string-index-range.sh NEW`). No runtime test was run at source
staging. The typed proof table is `TestStringMismatchRangeProof`.

First matched measure should reuse the original driver:

    python3 -I -B benchmarks/string-range/run.py --before OLD --after NEW \
       --cpu PIN --rounds 12 --calls 300000 --out FRESH_BENCH

The existing runner has 131,846 authentic original-API comparisons before
timing and tests ASCII, valid UTF-8 and malformed direction controls at
16/128 bytes. A historical matched receipt reported 25.941/41.449 ns at
16 ASCII bytes and 174.497/279.505 ns at 128 (Go/Rust after the earlier two
range fixes). Treat those as historical opportunity evidence, not the
current old lane. Archive the same-host current before/after numbers,
including fallback controls and regressions. No allocation saving or timing
improvement is asserted here.
