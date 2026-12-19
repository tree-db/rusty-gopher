# Coverage baseline, not a throughput benchmark

Compiler commit [460e7d3](https://github.com/tree-db/rusty-gopher/commit/460e7d3b8735496367211d5933d6ebcbc498dd9e).
Unchanged [Go by Example](https://github.com/mmcgrana/gobyexample/tree/0383d41ee84bd75e07cd5603944af1613477f421), Linux/amd64 Go 1.26.3, Rust 1.93.1, default append profile. One executable (SHA-256 in summary.json) for all cases.

- **21/21** on the complete independently reviewed pure-command allowlist
  translated, compiled in native Rust debug and release, and matched native
  Go exit status and raw stdout and stderr. These were the commands qualified
  by this run, not a claim that only 21 of the full corpus work.
- Separately, `verify-test-only-command.sh` verified the two unchanged original
  roots TestIntMinBasic and TestIntMinTableDriven in Go and in both Rust modes
  (five named subtests). It caught its intentional mutant and passed nine
  refusal checks. BenchmarkIntMin was excluded, so it is **2/2 unit roots,
  1/1 test-bearing lesson**, not 2 more commands or a benchmark.
- `results.jsonl` has each source/manifest identity and Go/debug/release outcome
  hashes; `summary.json` lists the exact source and compiler pins. To replay
  use the two recipes in the parent README. Originally run with one isolated
  clone, one pinned compiler build, and the existing verifier; no unsafe
  file/network/process workloads involved. The previously known passing
  examples do not constitute new feature coverage.
