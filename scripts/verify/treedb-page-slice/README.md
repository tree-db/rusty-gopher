# TreeDB page-slice qualification

Pinned TreeDB `22da88099fea4148bbf2580222b52508132bce8b`, unchanged `engine/page/freelist.go`, `meta.go` and `meta_command_wal_test.go`, selected by exact blob. A separate 510-cardinality freelist oracle checks encoded bytes, decode, and neighboring bytes; original superblock tests are selected separately. Replay refuses invalid build/test shapes rather than counting a compiler error as support. This is not the full TreeDB page package, a storage engine port, or a crash recovery test.
