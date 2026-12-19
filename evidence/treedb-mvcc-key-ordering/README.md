# TreeDB MVCC key codec: unchanged ordering qualification

This is deterministic transpiler output for the two unchanged MVCC key codec source files and all nine original tests in the unchanged pinned codec_test.go file. Tests passed on native Go and on Go-free Rust in debug and release. The ordering test sorts 2,000 actual encoded keys both logically and physically; deleting only the physical sort's generated swap makes that same test report an order mismatch and fail.

The selected compilation does not include goleak TestMain, golden tests in other files, benchmarks, or fuzz targets. This is not a port of the TreeDB engine or a claim about storage, transactions, or durability. Input hashes and the exact pinned compiler/Go/Rust scope are in INPUTS.sha256 and REPLAY.json. Results are normalized to remove machine paths and durations.

Run scripts/verify/verify-treedb-mvcc-ordering.sh native BASELINE CANDIDATE FRESH_OUTPUT to replay the unchanged inputs and mutation. Compare FRESH_OUTPUT/native to generated/ byte-for-byte, or from generated/ run sha256sum -c ../GENERATED.sha256 to check the tracked artifact. The standalone generated crate itself needs only Cargo/Rust; cargo test --lib --offline --locked and the same command with --release exercise its nine roots without Go.
