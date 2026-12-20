# TreeDB page-slice qualification

Pinned TreeDB `22da88099fea4148bbf2580222b52508132bce8b`, unchanged `engine/page/freelist.go`, `meta.go` and `meta_command_wal_test.go`, selected by exact blob. A separate 510-cardinality freelist oracle checks encoded bytes, decode, and neighboring bytes; original superblock tests are selected separately. Replay refuses invalid build/test shapes rather than counting a compiler error as support. This is not the full TreeDB page package, a storage engine port, or a crash recovery test.

The native replays use separate source modules. Combining the superblock clear with the freelist code activates a conservative evaluation-order rejection at `freelist.go:43:42` in the observed compiler. Neither that rejection nor the named legacy append refusals count as native coverage. The meta-only fixture retains the complete original test file; root selection is explicit, and the independently compiled freelist oracle is still mandatory.

[Recorded Go sources, full generated Rust and results from qualification 50575269367](../../../evidence/treedb-page-slice/recorded/50575269367/).
