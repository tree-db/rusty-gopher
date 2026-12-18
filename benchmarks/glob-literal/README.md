# Literal arguments without temporary Go strings

Calls to the real Go standard library `strings.HasPrefix`, `HasSuffix`
and `Split` can read a constant affix/separator directly as bytes. Even if
the constant is a folded expression or contains invalid UTF-8, it is an
immutable byte sequence and the callee does not retain it. The compiler
still evaluates the source string once. A dynamic affix or separator
continues to use the existing native adapter. Both paths share exactly the
same split implementation, including empty separator/rune behavior.
This does not change the general Go string representation or string equality.

On the unchanged upstream [Go-Glob](../../upstream/go-glob-51a8f68/glob.go)
public matcher, the previous compiler created temporary owned Rust strings
at each of these three calls. Here are all measured workload shapes:

| Pattern/subject | Native Go ns | Generated before ns | Generated after ns | Rust allocator events before → after |
|---|---:|---:|---:|---:|
| Short, 25% misses | 127.6 | 364.5 | 248.1 | 11 → 5 |
| Short, all matches | 119.9 | 350.5 | 249.3 | 11 → 5 |
| 32 additional clauses, 25% misses | 1491.0 | 2089.2 | 1942.3 | 11 → 5 |
| Literal pattern (no wildcard) | 51.5 | 145.2 | 121.1 | 7 → 5 |
| Single wildcard (early return) | 5.5 | 59.1 | 55.4 | 3 → 3 |
| Wildcard with invalid UTF-8 and NUL | 94.8 | 261.5 | 169.0 | 11 → 5 |

The mixed wildcard path took about 32% less time, but is still about 1.9×
native Go. The long case saves the same six allocation events without the
same percentage time gain. Go allocates once on nontrivial cases, zero for
the single wildcard. The single wildcard returns before the new code: no
allocation improvement, and its small timing difference is not a claim.

## Replay

Build both compilers as separate Go 1.26.3 Linux/amd64 binaries; use
Rust 1.93.1 on a machine with CPU-affinity support. Example:

```sh
python3 -I benchmarks/glob-literal/run.py --before /path/to/previous \
  --after /path/to/candidate --rounds 12 --out /tmp/glob-paired
```

Both binaries and native Go consume one validated copy of the same
upstream source. Workload building takes place before timing. Ordinary
timed Rust binaries do not contain the allocator counter; event counts
come from separate instrumentation. The same pinned CPU runs all lanes,
with alternating permutations and a discarded warmup per condition.
Every checksum must match; there is no elapsed-time cutoff.
[Per-process samples](recorded/raw.csv), [summaries](recorded/summary.csv),
and [toolchain and exact measured compiler hashes](recorded/environment.json)
are checked in. A subsequent formatting-only compiler cleanup was checked
for byte identity of the entire benchmark crate and driver.

`./verify-go-glob.sh` replays all four unchanged originals in Go and
Go-free Rust, 28,449 byte-exact comparisons/profile, constant and dynamic
separator checks, short-circuit behavior and negative controls. As before,
the original benchmark is not claimed as a Rust unit test; the paired
harness above uses a consumed result for every timed call.
