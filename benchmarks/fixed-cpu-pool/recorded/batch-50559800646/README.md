# Private fixed worker-pool submission batching

[Hosted run 50559800646](https://github.com/tree-db/rusty-gopher/actions/runs/50559800646) measured the exact proposed compiler 9db43f57 on a pinned single CPU, with Go 1.26.3 and Rust 1.93.1, rotating native Go, baseline Rust and batched Rust. Same sources and full indexed results across arms. The original idle generated code is byte-identical. A separate required run checked one and multiple workers, both phases, all refusal controls, and the unchanged Worker Pools emission.

Fresh and reused are different worker lifetimes, not a subtraction. Times per five-sample observation of one run are summarized as the median of per-round medians. There are 720 independent recorded observations, five per arm per round, 12 rounds each. The summary was recomputed from the raw table. Fine workload, 512 short jobs per reported sample:

| Worker lifetime | Native Go | Baseline Rust | Batched Rust | Paired prior/new |
| --- | ---: | ---: | ---: | ---: |
| Fresh | 56.39 µs | 1,202.17 µs | 1,110.53 µs | 1.09× |
| Reused | 42.66 µs | 1,209.67 µs | 284.90 µs | 4.28× |

Batched reused Rust won all 12 within-round comparisons, but remains slower than Go. Idle is a noise/control because emission is unchanged; no multi-core or general goroutine-performance claims. This optimization is for the proved private phase shape, not a new runtime dependency or general channel batching.
