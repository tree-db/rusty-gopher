# Paired single-core worker-pool run

Rendered by the actual Rusty Gopher compiler from [hosted run 50555367240](https://github.com/tree-db/rusty-gopher/actions/runs/50555367240). Source candidate `d47df107e3368d6f2c69356f2dd6fd8424216a11`, Go 1.26.3, release Rust 1.93.1. The runner could not verify a four-core quota, so all measurements use the same single allowed CPU; there is no multicore claim. Four balanced rounds and three samples per configuration gave 144 timing rows. Each complete ordered output matched a separate model; the independently recomputed medians and paired ratios agree with `summary.json`.

Each sample starts four workers either once per phase for eight phases (fresh) or once across those phases (reused). All times are microseconds per eight phases, excluding process startup and correctness checking.

| Work | Go fresh | Go reused | Generated Rust fresh | Generated Rust reused |
| --- | ---: | ---: | ---: | ---: |
| Idle | 8.38 | 1.09 | 1,028.15 | 146.15 |
| Fine, 512 jobs | 60.50 | 44.45 | 1,571.16 | 1,621.60 |
| Coarse, 64 jobs | 88.30 | 80.14 | 1,284.73 | 455.72 |

Reuse helps startup and the coarse workload, but did not help the fine workload on this run. Do not infer which handoff costs dominate without a separate profile. This is informational; correctness does not require speed parity. The four data files are the unmodified numeric/source-hash artifact payload. See the parent benchmark README for replay.
