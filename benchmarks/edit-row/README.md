# Edit distance: borrow read-only headers instead of cloning them

This is the unchanged public `agnivade/levenshtein.ComputeDistance` from
v1.0.2, not the compiler running faster and not a new approximation to the
algorithm. Generated Rust used to retain and release a reference-counted
slice header on **five reads in the innermost loop**: three accesses to the
integer work row and one to each decoded input. The Go code doesn't require
a header copy there. The new code borrows the header; the Rust backing type,
bounds checks, malformed UTF-8 decoder, and actual algorithm are unchanged.

The compiler already identifies local counted integer indices and knows
which rune slices have only private, read-only uses. For the second group
we only consume the proof on an index built from a local integer, optionally
minus a constant. Indices that call out or read a global keep the original
clone. No pointer tricks, unsafe indexing, Unicode specialization, or
call-by-name replacement of this library.

**Combined change, timed directly.** Real elapsed time per full call, in µs
(median across 18 interleaved, single-CPU processes). The paired ratio is
the median of *within-round* candidate/baseline, which is why it may not
equal the ratio of the displayed unpaired medians.

| Input | Go | Before | After | Paired ratio | Faster rounds |
|--|--:|--:|--:|--:|--:|
| ASCII 32×32 | 4.00 | 24.29 | 13.40 | 0.564 | 17/18 |
| ASCII 128×128 | 55.44 | 358.32 | 181.15 | 0.548 | 18/18 |
| ASCII 256×256 | 369.32 | 2089.41 | 1203.48 | 0.534 | 18/18 |
| Raw, including malformed bytes, 128×128 | 78.75 | 435.62 | 251.37 | 0.572 | 18/18 |

Allocations did not change: a 128×128 call still uses 16 in generated Rust
vs 3 in Go. The Rust version remains about 3.3× slower for that input.
The equal/nonempty and empty cases skip the edited loop; treat their
changes as control noise. Numbers on this shared virtual host vary
substantially across runs. These are not general string-library speedups.

There are separate attribution measurements: on 128×128 the row-only
change gave paired ratio 0.690 (9/9 faster), and borrowing the runes on
top gave 0.811 (11/12). The headline above is a third, independent
comparison of the unmodified base and both changes, **not the product**.
The complete generated benchmark crates at the corresponding endpoints of
the three runs were compared byte-for-byte.

- [Direct evidence](observed-combined/raw.csv)
- [Work-row-only evidence](observed-row/raw.csv)
- [Incremental rune evidence](observed-runes/raw.csv)
- [Source/test replay](../../LEVENSHTEIN-V102-REPLAY.md)

Replay with the pinned toolchain using two compiled compiler executables:

```sh
python3 benchmarks/edit-row/run.py --before /path/to/baseline-go2rust \
  --after /path/to/candidate-go2rust --out /new/results --rounds 18 --scale .8
```

The harness verifies one input snapshot, feeds it to Go and both
compilers, requires matching distance sums, and counts allocations in
separate processes. Inputs are prepared outside the measured loop.

The figures above apply to the exact compiler pairs in the saved receipts.
They were measured before integrating this change onto the separately merged
endian-read and named-map work. They are not a new timing run on the
combined compiler.
