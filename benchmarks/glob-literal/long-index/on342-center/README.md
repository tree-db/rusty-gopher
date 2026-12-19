# Long strings.Index, qualified on the relocated compiler

The initial edge-only prototype optimized sparse inputs but could penalize
normal chained searches or long ranges of matching edge bytes. The final
compiler retains the ordinary scan for short inputs and for at most 512 valid
starts. A long search checks the first 16 positions as before. Afterward it
checks the first, last and center bytes before comparing the whole middle.
The first real byte match still wins, and a dense early burst of failed
prefilter matches falls back to the original scan at the next position.
Only the typed `strings.Index` adapter changes. No allocations,
unsafe reads, dependencies, or changes to the shared Split/Cut/bytes helpers.

## Native Go comparison on unchanged Go-Glob

These results use two actual compilers built from exact #342 and the final
candidate, not the edited-Rust prototypes. Single pinned AMD EPYC 9V74 CPU 8,
Go 1.26.3, Rust 1.93.1, 18 counterbalanced timed rounds, and separate allocator
runs. Independent medians are ns per public Go-Glob call. Ratios use the
median of the paired Rust new/old results for each round.

| Case | Native Go | Old Rust | New Rust | Paired new/old | Faster rounds |
|---|---:|---:|---:|---:|---:|
| Short, 25% misses | 83.6 | 157.3 | 161.4 | 1.012× | 6/18 |
| Short, all matches | 88.7 | 166.1 | 165.3 | 1.023× | 8/18 |
| 32 additional clauses | 957.0 | 1,395.6 | 1,378.4 | 0.999× | 10/18 |
| Literal only | 37.5 | 44.1 | 44.3 | 1.012× | 8/18 |
| Single wildcard | 3.7 | 5.9 | 5.9 | 1.014× | 8/18 |
| Invalid UTF-8 and NUL | 69.8 | 105.6 | 101.4 | 0.965× | 15/18 |
| 8 KiB sparse, late match | 231.9 | 21,678.9 | 4,917.9 | 0.225× | 18/18 |
| 8 KiB sparse, absent | 228.1 | 21,074.3 | 4,993.6 | 0.240× | 18/18 |
| 8 KiB, repeated matching edges but wrong center | 1,312.3 | 20,462.5 | 6,057.8 | 0.313× | 18/18 |

The three 8 KiB cases improved in every paired round (3.2–4.4× versus the old
generated code). Native Go is still faster. The ordinary controls ranged
from about 3.5% faster to 2.3% slower in paired medians, with no comparable
effect to the targeted long-input wins. Allocation events stayed 1/2/2
for Go/old Rust/new Rust, except 0/0/0 for the single wildcard. Workloads
are controlled, not a production distribution or a general performance claim.

[Raw samples](raw.csv), [summary](summary.csv), and
[compiler/source hashes](environment.json). The [earlier experiment](../README.md)
keeps its own measurements, with separate compiler hashes.

```sh
python3 -I benchmarks/glob-literal/run.py --before /before/go2rust \
  --after /after/go2rust --rounds 18 --cpu 8 --extended --out /tmp/glob-index
scripts/verify/verify-go-glob.sh /after/go2rust
scripts/verify/verify-byte-window-sharing.sh /after/go2rust
go test -p 1 ./internal/compiler
```

All four untouched Go-Glob tests and 28,449 byte-exact Go/Rust comparisons
passed in both Go-free Rust profiles. Each of three adapter graphs matched
4,535 observations per profile, including cases straddling the threshold,
long needles with few or no valid positions, a center mismatch after matching
edges, repeated matches, and malformed UTF-8/NUL. The generated benchmark
crate was byte-identical to the validated emitted-Rust experiment before
the benchmark-only Cargo feature and driver were added.
