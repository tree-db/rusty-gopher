# Tidwall match production replay

[TreeDB's `go.sum`](https://github.com/tree-db/treedb/blob/22da88099fea4148bbf2580222b52508132bce8b/go.sum)
pins `github.com/tidwall/match v1.1.1` as an indirect dependency.
That version's one unchanged production file translates with the
existing compiler. The same module, original test file, and MIT notice
are retained with a four-file SHA-256 receipt. It is not a new lowering
or a claim that all downstream TreeDB uses compile.

The independent observer runs the four Go exports and the four native
generated Rust exports on **20,520** deterministic input records.
It compares the Boolean outputs of `Match`, `MatchLimit` and
`IsPattern` and the exact bytes of `Allowable` (including raw invalid
UTF-8). The inputs span plain text, Unicode, escaped and unescaped wildcards,
malformed byte sequences, and several recursion-budget settings.
Both Go-free debug and release profiles must agree. Changing the
generated wildcard classifier to return false demonstrates that the
observer notices a behavioral regression.

All eight original unit roots pass in native Go. They are **not**
translated tests: both `--tests unit-examples` and `--tests include
--bench-replay 7` refuse `math/rand` at `match_test.go:5:2` without
publishing a crate. The original randomized test uses package-global
`rand.Seed(time.Now().UnixNano())` and `rand.Read`; the translator's
local, explicitly seeded `*rand.Rand` support does not cover those APIs.
The recorded production replay does not claim original Rust test coverage,
timing or allocation parity.

Run with Go 1.26.3 Linux/amd64, Rust 1.93.1, and
`./scripts/verify/verify-tidwall-match.sh [go2rust]`. Set `TIDWALL_MATCH_OUTPUT` to a
new artifact directory to retain the complete generated Rust crate,
oracle example and Go/test-admission logs.
