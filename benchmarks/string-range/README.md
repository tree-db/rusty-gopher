# Go string range: identical inputs, native Go vs generated Rust

The Go range in the unchanged [sMetrics Hamming function](../../upstream/smetrics-39c47d93/hamming.go)
visits the **starting byte offset of each rune of its first argument**. At each
one it compares two bytes, not two decoded runes. For example, UTF-8 é and ê
differ only at byte 1, which this loop does not visit. A malformed prefix
advances one byte. Swapping the arguments can change the result. A raw byte
zip, a Unicode string conversion, or silently skipping invalid bytes is wrong.

The iterator change avoids computing a rune value when the Go loop requests
only an index. On ASCII it advances one byte; it validates a 2–4-byte
sequence before advancing and visits each malformed byte. The second change
borrows a plain local string at the instant of an ordinary local loop-index
read rather than incrementing/decrementing its reference count every time.
The loop still keeps a snapshot for iteration. The body keeps reading its
**current** string, even when it has rebound that variable or modified its
index. Computed indexes and special storage keep their existing lowering.
Neither change depends on the package name.

## Measurements

Median ns per public Hamming call. Preparations and compilation excluded;
read-only pairs created once before timing. Rust receives cloned pair handles
as required by the generated API. Eight measured counterbalanced rounds,
300,000 calls per process, one pinned Xeon Platinum 8573C core:

| First string | Go | Generated originally | Offset iterator only | Both fixes |
|---|---:|---:|---:|---:|
| 16-byte ASCII | 25.9 | 133.5 | 60.0 | 41.4 |
| 128-byte ASCII | 174.5 | 954.3 | 404.9 | 279.5 |
| 128-byte valid UTF-8 | 227.6 | 605.3 | 455.0 | 371.3 |
| 128-byte malformed | 609.7 | 1153.6 | 721.3 | 523.9 |

The generated 128-byte ASCII case took about one third of its original
time; it still took 1.6× as long as Go. The malformed case was close enough
to Go across directions and runs that we would **not** claim a win over Go.
[All 12 conditions including reversed input](recorded/summary.csv),
[process-level samples](recorded/raw.csv), [machine and compiler identities](recorded/environment.json).
Both measurement sets used compiler binaries built on the #130 base; their
exact hashes are in the environment files. On the #132 pgx-fix base we
rebuilt all three compiler revisions and regenerated the complete benchmark
crates (including driver, manifests and Cargo files): baseline, iterator
only and both fixes were each byte-identical to the version actually timed.
This is an output-identity check, not a new timed run on the #132 base. An earlier three-lane
measurement is archived separately in [base130/](recorded/base130/).
This is string-distance performance, not general compiler parity.

## Reproduce

Build each go2rust compiler from its named checkout using Go 1.26.3:
`CGO_ENABLED=0 go build -p 1 -trimpath -buildvcs=false -o /path/to/compiler .`.
Use a host with Rust 1.93.1 and Linux CPU-affinity support.

```sh
python3 benchmarks/string-range/run.py --before /path/to/before \
  --offsets-only /path/to/iterator-commit --after /path/to/both \
  --rounds 8 --calls 300000 --out /tmp/hamming-fresh
```

Omit the optional iterator compiler for an ordinary two-revision comparison.
All compilers read the same private copy of the pinned, hash-verified Go
inputs; shared pair files supply identical inputs. Before timing, the
harness compares every output individually on 131,846 cases, including all
one-/two-byte first strings, asymmetric and malformed pairs, and unequal
lengths. A timed checksum must also agree. All raw times, driver sources,
full translated Rust and the input corpora remain in the new output
directory. There is no timing-based pass/fail gate.

Run `./verify-string-index-range.sh` for snapshot/rebinding, negative/bounds,
and invalid-UTF-8 cases in both generated string storage layouts. It
also checks the raw-byte negative control. `./verify-smetrics.sh` replays
all seven original Go tests in Rust debug/release, 4,096 whole-package
differential inputs per profile, and the original mutation/refusal controls.
The checked-in [complete generated crate](../../generated/smetrics-index-range/)
contains all fourteen Go file counterparts (including the tests).
