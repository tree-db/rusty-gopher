# An unchanged IEEE checksum package in Rust

Both files in [easy-func/string/crc32](https://github.com/bgos-open/easy-func/tree/5af33f91c843ea862fcf8d808a58813a959398b1/string/crc32)
at commit `5af33f91c843ea862fcf8d808a58813a959398b1` translate to one Rust
file each. All its unchanged tests are covered; no benchmark or examples
are removed from this package. The original Go source and MIT notice
are in [upstream/easy-crc32](../../upstream/easy-crc32/).

- [Original implementation in Rust](../../generated/easy-crc32/src/ported/string/crc32/crc32.rs)
- [Original tests in Rust](../../generated/easy-crc32/src/ported/string/crc32/crc32_test.rs)
- [Full generated crate](../../generated/easy-crc32/)

Run the crate without Go or registry dependencies:

    cargo test --offline --locked --manifest-path generated/easy-crc32/Cargo.toml
    cargo test --offline --locked --release --manifest-path generated/easy-crc32/Cargo.toml

The original Go test selects six synchronous subtests using an anonymous
test table with a function-local named record. The translator preserves
the distinct named record identities in the generated row type.
With Go 1.26.3 Linux/amd64, Rust and Python 3, run:

    bash scripts/verify/verify-easy-crc32.sh
    bash scripts/verify/verify-checksum-ieee.sh

The first replay checks a nonflat-type refusal and lexical shadow controls,
accounts for each original subtest, rejects an emitted wrong checksum
via the unchanged original test, and compares 1,039 independent inputs
per profile including empty and arbitrary raw string bytes. The separate
adapter replay checks checksums on actual aliased byte-slice windows.
The implementation is a small real upstream transfer, not a
performance benchmark or a claim of general-purpose CRC table support.
