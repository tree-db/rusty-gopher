# Checked byte search through a private mark window

Unmodified sMetrics Jaro searches from the low to the high inclusive index,
skips positions that are already marked, then tests the two raw string
bytes. Match stores still use the original emitter. The new compiler path
checks that all visited mark and right-string indices would be in range and
that the left byte is valid. On success it reads that left byte once and
finds the first unmarked equal byte in zipped native slices. The right
string may contain arbitrary bytes, including malformed UTF-8. This is the
existing greedy search, not a score approximation or a different tie rule.

The typed proof requires the already-established private owned bool vector,
ordinary nonaddressed Go variables, an inclusive integer for loop with a
plain positive increment, and no work before the hit except those reads.
Only the existing typed private mark store, a direct capture of the winning
index into an ordinary int, or scalar increment may precede the terminal
unlabeled break on a hit. The normal loop emits first and remains the
fallback on any invalid window, unknown form, or type/representation
mismatch. In particular, a late bad index need not panic if a match occurs
first, and a bad byte access can be masked by a mark. Every temporarily
borrowed view is released before a success-body store. There is no unchecked
access, changed allocation policy, or new code admission.

The matched pre-change Go 1.26.3 / generated Rust 1.93.1 baseline observed
the largest gap on the no-match workload: Jaro 12.734 / 18.187 µs and
Jaro–Winkler 12.055 / 18.150 µs, two allocation events per call in each
lane. This is a mechanism to test against that gap, not a measured gain.

Qualification after building the approved baseline and candidate:

1. Run `./scripts/verify/verify-marked-byte-search.sh OLD NEW` for range, masked/late bounds,
   raw byte, alias and first-hit mutation controls.
2. Emit the pinned untouched sMetrics in test and production modes;
   exact changed production file expected: `jaro.rs` only. Refresh
   `generated/smetrics-index-range/src/ported/jaro.rs` **from the
   exact candidate**, preserving the ordinary checked snapshots. Run
   `./scripts/verify/verify-smetrics.sh NEW` for all seven original tests and 4,096
   differential rows per Go-free Rust debug/release profile. Also retain
   the existing bool-vector verifier and unchanged selection receipts.
3. Run the existing matched Jaro/Jaro–Winkler harness from
   `benchmarks/jaro-marks` using `--before OLD --after NEW --extended`,
   with matching native Go reference, raw timed/counting processes and
   no timing gate. Report short/partial/raw controls alongside no-match.
