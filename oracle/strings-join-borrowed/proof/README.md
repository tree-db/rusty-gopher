# Join native correctness proof

The candidate compiler was built from `bc07d030ab70a2907b5ceb2dccf6c421ad15ae7d`
(tree `4d97fcdceba9b109c5bcc8cef3c127ae517c9718`) using Go 1.26.3 Linux/amd64 v1. Its exact predecessor is the Structs compiler. See `controls/compiler-sha256.txt` for both binaries. The measured Rust version is 1.93.1; the historic snapshot settings use default `fix` mode and rustfmt 1.8.0-stable (01f6ddf758).

`verify-strings-join-borrowed.sh OLD_COMPILER NEW_COMPILER NEW_EVIDENCE_DIR` replays default and shared string storage, both Rust profiles, exact Go output, singleton retention, aliased elements modified by the separator operand, raw byte data, the typed same-spelling boundary, low-cost synthetic numeric overflow and a Go-valid atomic refusal. It contains the complete independent Go source fixtures. The unchanged String Functions original and eight atomic controls pass the existing checked verifier.

`canonical-raw-delta.log` compares exact old and new raw emits before formatting. `canonical-fix-delta.log` preserves the equivalent comparison using the existing historical format for quoted, DAG and tag. Quoted alone had one pre-existing ported caller difference; refreshed in a separate commit, it is identical in both adjacent compilers. The six Join effects are runtime helper files only. No caller, source manifest, adapter ledger, tool receipt or public API change is attributed to Join.

The historical quoted, DAG and tag scripts were replayed in separate local trees, using the pinned, already-built compiler in place of their redundant compiler build. Each compared strict generated snapshots to the independently captured exact candidate and then ran its unchanged Go tests, both native Rust profiles, stock differential tape, and existing mutant checks. The captured quoted rejection row includes a real nonempty two-member fallback. Tag uses unmodified v0.34.0 package source/test files at their original import path in an isolated module; it does not claim a full x/text module checkout. Stock logs replace local temporary paths with `<replay>`; original log hashes are listed separately.

Native differential outcomes: quoted 19,155 records per profile, two original tests with all 22 callbacks exercised; DAG 597 observations from 129 cases per profile and all four original tests; tag 66,818 observations per profile and both original tests.
