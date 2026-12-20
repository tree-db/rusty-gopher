# Exact real-compiler Varint Go/current/candidate paired evidence

Baseline compiler current main 27a4758ba9c03c88b5a1d36f09f1d9926679fe37. After compiler exact same source + patch b0c8e6ea95af678a29c858b0e30d610d07ba71b9052ffc5c8729cbb2f41d333a, no manually edited Rust in these timed lanes. Full release Rust output freshly emitted from pinned unchanged Go; harness source separate. Compiler after SHA-256 `0e33bcf76abd36eb69abb2ec4342550f033b755db989d515cf63622d62e0387a`; before `f5c4a42e40c3369b629b0cd4d7ebca56cf42972fda44fb8a8ba5d7a5f3caf880`. [Raw samples](local-27a4758.tsv). The recurring hosted job qualifies exact checkout correctness, fresh counterparts, and optimization eligibility without any before compiler. For a paired run, explicitly enable `historical_paired` on workflow dispatch. It compares the exact selected checkout against the same immutable historical unoptimized compiler (27a4758), rejects an already optimized baseline, and builds native Go from the pinned Varint sources on that same runner. It is a historical-reference comparison, not an attribution of every performance difference in a future compiler. Existing benchmark inputs, rounds and raw measurements are unchanged. Same pinned core5 AMD EPYC 9V74 host, GOMAXPROCS=1 Linux amd64 v1 Go1.26.3/Rust 1.93.1, 18 randomized permutation-balanced paired rounds, one excluded warmup triple, 1.6M calls per slice case, 700k per unchanged stream case. Inputs are fixed live slice data with checksum on value, consumed length and exact error singleton identity; stream outputs use live values. Raw SHA aba789116b08b96e67fbeccd15b174db3d32a4d9e7a7593f7e507083a4df7c8b. No allocator claim: this is a CPU experiment.

| Case | Go ns | Current Rust ns | Candidate Rust ns | Median paired candidate/current | Faster |
|---|---:|---:|---:|---:|---:|
| 1 byte | 2.57 | 8.97 | 5.97 | .670 | 18/18 |
| 2 bytes | 4.47 | 9.50 | 6.48 | .707 | 18/18 |
| 5 bytes | 6.58 | 12.51 | 7.48 | .608 | 18/18 |
| 9 bytes | 11.09 | 19.59 | 11.22 | .566 | 18/18 |
| underflow | 12.01 | 17.05 | 10.63 | .619 | 18/18 |
| nonminimal | 10.50 | 12.54 | 8.83 | .676 | 17/18 |
| overflow | 17.50 | 22.25 | 12.34 | .563 | 18/18 |
| clipped offset | 7.15 | 15.49 | 8.19 | .562 | 18/18 |
| unchanged stream 1 | 4.76 | 7.21 | 7.74 | 1.031 | 7/18 |
| unchanged stream 5 | 16.80 | 30.35 | 26.05 | 1.003 | 9/18 |

Go still faster at one, two, five bytes, the clipped offset, and both streaming controls; nine-byte is effectively close in this run. Do not read the separate stream 5 medians as a real improvement: the primary comparison is matched within a cycle, median ratio 1.003. No broad engine or language speedup claim.

