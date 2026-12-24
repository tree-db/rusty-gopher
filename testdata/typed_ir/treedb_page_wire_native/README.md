# Original TreeDB page-wire native baseline inputs

This directory contains only the authored producer and reader, the two exact
original TreeDB root module metadata files, and the held local v3 adapter
inputs. It is not a full TreeDB checkout or an existing native database.

Original source: https://github.com/tree-db/treedb/tree/2981ed978647a4c197912596e2581eec663cd9fd
(tree 71db458e2a0bdf346cfcc62423a7fa4d40a7d608). The native proof driver
restores exactly the ten original selected production files, original MIT
license notice, pinned official Go distribution, and the two authenticated
module cache archives from the already-retained successful source-only
artifact 17777774358 (run 51611967426). The original root go.mod and go.sum
here have byte-for-byte verified Git blob and SHA-256 identities; neither
file is rewritten. No external dependency acquisition or Go generator is
performed. The original MIT license is included verbatim in the projected
source snapshots and retained proof artifact; its original path is LICENSE,
SHA-256 6e9e9b2eba48804d5cc3835ad63993a5a7298c0efc89d30654332195737e92cb.

The normal native-only proof uses the fixed five ordinary wire records.
The producer runs once, then actual data and independent reference output
are frozen, then the same single native reader binary is measured and
inspected for linked init metadata. These inputs do not claim a generated
Rust result, complete original Go test suite, DB reader, or startup/provider
authority.
