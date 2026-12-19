# Unchanged TreeDB RaBitQ production

This complete crate derives from both original production files of
`internal/rabitq` at [TreeDB 22da88099fea4148bbf2580222b52508132bce8b](https://github.com/tree-db/treedb/tree/22da88099fea4148bbf2580222b52508132bce8b/internal/rabitq).
No Go inputs were rewritten. The manifest records exact Go hashes and
file-to-file outputs. See TreeDB's [MIT notice](https://github.com/tree-db/treedb/blob/22da88099fea4148bbf2580222b52508132bce8b/LICENSE)
and this crate's Go notices for the generated formatting runtime.

- Compiler source `8dbfc71fb6ccb2899d59b2d616821afdf12c272a` (tree
  `73427e60922c1b2fde99498cf770389f2fe8caba`), exact binary SHA256
  `1ac1ad06e7bbf6fd29aa51710af1e3fe56a970f13e39b9193cfbd3fd7f0f5fb4`.
- Go 1.26.3 and Rust 1.93.1, Linux/amd64-v1, explicit
  `go1.26.3-linux-amd64-v1-heap-noinline`. The production crate builds
  Go-free in both Rust profiles.
- 558 exact independent records: 544 vector/encoding/query/score/cache
  rows (17 dimensions and 32 seeds), 13 error text/chain rows, one
  canonical config hash/bytes/alias/capacity row. Native Go and both
  Rust outputs SHA256
  `ff1d79153ecacae89467f707a572272e5efc16483ac9180813d0843d6d7468de`.
- A binary32 widening mutant changes actual wrapped error text without
  changing vector results. The spare-capacity mutant changes the
  canonical 281/288 to 281/281; all other 557 observations stay identical.
- Independent native returned-slice witness: 26 exact rows, including
  `formatted("x")[:8][7]`, malformed raw bytes, 24 allocation boundary
  cases, independent copies and zeroed spare. The ordinary append
  profiles refuse this actual typed escaping return before writing output.

Reproduce using `bash verify-treedb-rabitq-native.sh COMPILER PINNED_TREEDB_ROOT
NEW_OUTPUT` and `bash verify-returned-format-bytes.sh COMPILER NEW_OUTPUT`.
Inlining can change observable capacity; the pinned profile is intentional
and this result does not change the frozen ordinary-heap scorecard.

The nine unchanged original native Go tests passed on that profile,
including the Go allocation-after-warm check. They were not translated:
full Rust test selection hits the original `internal/colsimd` cgo/assembly
build surface. No full-engine or benchmark claim.

Exact integrated replay on main after #322: compiler SHA-256 `fb2dee1910e10b236c072f1de076b4119b4318cd672a5238bbb11641c107d438` matched the same 558 Go rows in both Go-free Rust profiles and caught both deliberate mutations. The 26 returned-byte cases, padded wrapped-error text and identity, all 15 original Ring tests, and compiler vet and tests passed. Ordinary append profiles still refuse the direct returned formatted-byte conversion before output.

Reconciliation with merged #324: combined compiler SHA-256 `32f8d7ccdac0e845bebcf3ad9a45a588f2120fecea39c1313bf90e2ba1911d2e` passed the same RaBitQ and returned-byte checks, the padded wrapping verifier, all 21 unchanged Time rows in six timezones, and Go vet and test.
