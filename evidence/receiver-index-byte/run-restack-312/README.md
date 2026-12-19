# Restacked PR #312 paired validation

The source tree under test is `f29e868386898aa20679942659a0b811a3a6749a` (local source commit `2cf9274a2e7d2f7840a1b9f37280bec6ed802358`). The baseline tree is `e159fb599ac2821dabb7cdd752fc37f0658ffb62`, the same tree as hosted baseline `3e3d4b27893d9e8e6c11a52a6ee52c7aa93ea8a9`. Compiler executable SHA-256 and source manifest are in environment.json. This validation was generated outside both source trees.

Pinned CPU 7, rotating lane order after untimed warmup, separate allocation process, Go and Rust versions in environment.json. The host is a VM; there is no claim of exclusive hardware. The figures below are nanoseconds per *batch*.

| Packed strings | Native Go | Old Rust | New Rust | New Rust paired wins | Paired median speedup |
| --- | ---: | ---: | ---: | ---: | ---: |
| packed-64 | 881.813 | 2668.026 | 2434.853 | 11/12 | 8.9% |
| packed-512 | 5994.629 | 19114.147 | 18178.496 | 8/12 | 4.4% |

No allocation change: **0 / 1 / 1** events per reader batch for Go / old Rust / new Rust. Adjacent timing controls are in raw.csv and summary.csv; this is not a broad performance claim.

Semantic replay: 663,553 stock Go, generated Rust debug and Go-free release rows exactly match (`1cf8eb296ff37ccce0a3e231ffeeb028cb67d4480e8147237ab0e971fdf45902`); all 23 unchanged pgx tests pass, along with 4,096 wire/read rows and 61 staged-order rows per profile.
