# Pre-size the private buffers for string-to-rune conversions

**What changed:** A proven private `[]rune(s)` used to collect an iterator with
an unknown length. The backing vector kept growing. ASCII has exactly one
rune per byte: the native iterator allocates once for its exact length.
For valid non-ASCII text the compiler runtime counts Unicode scalars before
allocating. If the text is malformed it retains a substantial known-valid
prefix (at least 16 bytes), and decodes the tail with the unchanged Go
decoder. A small suffix reserves at most 16 extra rune slots; a long tail
reserves only a lower bound, not a rune for every byte. The existing
non-escape proof makes the internal backing capacity unobservable; nilness,
scalar values, bounds, and the Go per-malformed-byte rule don't change.
There is no change to the general public slice representation.

**Where it matters:** real `agnivade/levenshtein.ComputeDistance`, long
input versus one character, makes conversion a material part of a public
operation. Distinct input pairs are prepared outside the timer, and every
Go/Rust output sum must match. These candidate/base elapsed ratios are
medians *within* 14 pinned process rounds; values below 1 are faster.
Allocations count successful allocations/reallocations per complete call.

| Workload (long input vs 1 byte) | Generated µs before → after | Native Go µs | Generated allocs | Paired ratio |
|--|--:|--:|--:|--:|
| ASCII, 32 bytes | 0.88 → 0.45 | 0.22 | 9 → 6 | 0.522 |
| ASCII, 512 bytes | 14.32 → 6.98 | 4.83 | 13 → 6 | 0.450 |
| ASCII, 4096 bytes | 88.08 → 38.56 | 35.27 | 16 → 6 | 0.449 |
| Valid three-byte UTF-8, 510 bytes | 5.10 → 3.34 | 3.95 | 12 → 6 | 0.691 |
| Valid four-byte UTF-8, 512 bytes | 3.84 → 2.32 | 3.46 | 11 → 6 | 0.641 |
| Invalid byte near start and every eight | 13.56 → 12.30 | 6.32 | 13 → 13 | 0.937 |
| Last byte of three-byte text invalid | 6.32 → 5.41 | 5.57 | 12 → 6 | 0.829 |
| Middle of three-byte text invalid | 7.02 → 5.69 | 5.01 | 12 → 7 | 0.804 |

**The design we rejected:** validating the whole string then restarting the
old decoder from byte zero when validation failed hurt the late-malformed
three-byte workload: 1.167× the original time, worse in 12/14 rounds, with
no allocation saving. Reusing the valid prefix changed that same test to
0.829× and six fewer allocations, faster in 9/14. Keep the late-error
and midpoint cases in the harness.

The normal balanced-input benchmark is a separate control: its nested edit
loop can dominate conversion. For the balanced 128×128 case we measured
174→148 µs (paired ratio 0.843, 11/12 faster) and 16→6 allocations;
native Go was 60 µs and 3 allocations. Equal and empty pairs bypass the
changed conversion entirely.

[Final raw data](observed-final/raw.csv) ·
[Rejected implementation's raw data](observed-rejected/raw.csv) ·
[Balanced control](observed-balanced/raw.csv).

Replay: `python3 benchmarks/edit-decode/run.py --before BASE --after CANDIDATE
--out /new/results --rounds 14 --scale .6`. To compare individual Unicode
scalars (including every two-byte input, truncated prefixes and 15/16/17-byte
transition cases), run `./verify-private-rune-buffer.sh CANDIDATE`.
