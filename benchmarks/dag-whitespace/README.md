# DAG whitespace scaling

A source-to-source lowering of ordinary Go string slicing originally
allocated a new buffer for the entire visible suffix. The stock DAG grammar
scanner advances the suffix one byte at a time, so on a long space prefix
that did quadratic copying. The change attaches bounds to immutable,
reference-counted bytes. The scanner itself and its generated Rust are
unchanged.

This compares compiler commits `809ba69babafb3421e3257e713ca62cae9e7ca20`
and `910c98412a05a725c3866041ac2b56563bbf6412` using fresh translations
of the four unchanged Go 1.26.3 `internal/dag` files. Measured code is the
release Rust `Parse` call (not input construction, checked graph traversal,
compilation, process startup, or parsing versus stock Go). Inputs have a
prefix of ASCII spaces followed by `NONE < a; a < b; b < c;`. Every trial
checks the same labels and edge behavior.

| Leading spaces | Parent median | Shared view median | Parent allocated | Shared view allocated |
| ---: | ---: | ---: | ---: | ---: |
| 0 | 32.2 µs | 30.5 µs | 8,776 B | 8,619 B |
| 50,000 | 39.0 ms | 1.63 ms | 1.26 GB | 2.01 MB |
| 100,000 | 159.2 ms | 3.14 ms | 5.01 GB | 4.01 MB |
| 200,000 | 728.5 ms | 7.73 ms | 20.02 GB | 8.01 MB |
| 400,000 | 2,669.6 ms | 13.60 ms | 80.04 GB | 16.01 MB |

Times come from eight warm AB/BA pairs per size on one pinned logical CPU
of an Intel Xeon Platinum 8573C, Linux amd64, Rust 1.93.1. Allocated means
**cumulative requested bytes**, measured by a separate release build with a
counting allocator, not residency or peak memory. These values were identical
in two allocator observations per cell. The remaining allocator traffic is
linear, not eliminated. A small surviving view can keep the original input
allocation alive; the cumulative totals do not measure that lifetime.
The zero-space control is not evidence of an ordinary-case speedup.

Replay using stock Go 1.26.3, Rust 1.93.1, Python 3, and two clean local
checkouts. Put the new receipt directory outside those checkouts:

```sh
bash benchmarks/dag-whitespace/replay.sh /path/to/809ba69-checkout /path/to/new-receipt
```

The directory contains the raw paired times, independent allocation counts,
and exact revisions/toolchain. The timing itself is not a pass/fail gate.
Correctness replays are described in [DAG-REPLAY.md](../../DAG-REPLAY.md).
