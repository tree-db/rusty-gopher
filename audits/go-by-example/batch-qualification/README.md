# Shared batch qualification

One replay on the default profile verified the unchanged Arrays, Errors
and Maps lessons in a batch. The exact existing Maps compiler had
executable SHA-256
`200187e3ea4e231345df3a913483549aa0ee26438d94addbf8fd5b1137da77e6`.
This executable came from compiler source tree
`de65871494ba2ac4a5f8d30689b87ae1174085ec`; the runner did not rebuild it.

The batch used the indexed snapshot of Go by Example at
`0383d41ee84bd75e07cd5603944af1613477f421`. The receipt checks the original
Git blob and raw SHA-256 for each selected lesson and verifies the
85-file Go inventory. See the summary for the compiler/toolchain and the
JSONL for each program's actual outputs and generated-file hashes.
All three originals matched Go with exit 0 and byte-identical stdout
and stderr in both Go-free native Rust debug and release. The full
emitted crates and all raw nine program transcripts are included.
The two-way shard planner selected Arrays and Maps for shard 1/2
of the sorted Arrays / Errors / Maps selection, without tool execution.

This verifies the shared runner on three already supported lessons, not
new example coverage or the entire pure allowlist. No timings here are
benchmarks.
