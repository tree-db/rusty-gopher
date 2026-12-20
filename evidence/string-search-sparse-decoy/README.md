# Isolated false lead in a long string search

Same-run Go 1.26.3, before and after generated Rust 1.93.1 release, 11 rotated trials on pinned CPU 7. Timings below are median ns/op; allocation counts came from separate binaries. See [raw trials](raw.csv), [summary](summary.csv), and [run metadata](run.json). Baseline source was 95e8482c2b4988de2e2e181b002f6d1e46a12c41; the candidate source differs by the attached bounded search change, independent of subsequent integration merges.

| Workload | Native Go | Before Rust | After Rust |
|---|---:|---:|---:|
| 8 KiB, early false lead then a sparse tail | 414.27 | 2257.19 | 513.38 |
| Early sparse true match | 155.95 | 163.48 | 122.79 |
| Near retry | 173.13 | 187.10 | 192.62 |
| Late match | 391.73 | 488.31 | 475.09 |
| Long absent | 248.38 | 316.12 | 347.45 |
| Dense interior | 13972.01 | 29776.93 | 28529.47 |

The targeted false-lead case won 11/11 times, with median within-round Rust speedup of 4.43×. Allocation counts and checksums were unchanged. Near-retry and long-absent shifts are visible, noisy controls, not wins; native Go was still faster on the target in this run. No general search-throughput claim.

The generated Rust scans the entire first candidate block before skipping a separately verified lead-free gap. A direct byte reference checks order, malformed bytes, false leads, and first-match boundaries. The unchanged Go-Glob tests and differential runner also qualify the generated crate. The updated benchmark cases are under `benchmarks/glob-literal/`. Raw CSV SHA-256: `5b41d96a3addc28d180db115ee6b5fcdeae72f8dbda2256b8a984d8d8e0341db`.
