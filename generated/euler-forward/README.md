# Project Euler: emitted Rust for direct slice iterators

These three Cargo crates are the complete, unformatted Rusty Gopher outputs
qualified for [PR #180](https://github.com/tree-db/rusty-gopher/pull/180). They
are frozen evidence of that compiler run, not hand-written ports or snapshots
claimed to match every later compiler revision.

| Crate | Unchanged Go input translated | Original tests in Go-free Rust |
| --- | --- | --- |
| [p0031](p0031) | Complete production file | Not selected; test rows contain a slice field |
| [p0076](p0076) | Complete production file | Not selected; test rows contain a slice field |
| [p0078](p0078) | Complete production and test files | `Test_compute`, including both original subtests |

The pinned Go originals and the MIT license (Copyright © 2021 Jun Kawai) are
in [upstream/project-euler-forward](../../upstream/project-euler-forward). The
source is [kwj/project-euler at 2c3ab97f](https://github.com/kwj/project-euler/tree/2c3ab97f3a99e68974d5c6ceec8cb6d7b02dbfb9).
These are the full contents of the three selected package directories and
the original module and license, not a copy of the rest of the project.
Redistributed sources and their generated derivatives retain the
[upstream MIT terms](../../upstream/project-euler-forward/LICENSE).

## Verify and replay

Run from the repository root. The first command verifies the exact published
crate files; the second runs the unchanged p0078 unit against its native
snapshot without invoking Go or writing build output into the snapshot.
Add `--release` for the other Rust profile.

```sh
(cd generated/euler-forward && sha256sum -c SHA256SUMS)
(
  set -eu
  target=$(mktemp -d)
  trap 'rm -rf -- "$target"' EXIT
  CARGO_TARGET_DIR="$target" \
    cargo test --offline --locked --lib --manifest-path generated/euler-forward/p0078/Cargo.toml
)
bash oracle/slices-forward-range/qualify-euler.sh /path/to/go2rust upstream/project-euler-forward
bash oracle/slices-forward-range/qualify-controls.sh /path/to/go2rust
```

The recorded run used Go 1.26.3 linux/amd64, Rust 1.93.1, and
`go1.26.3-linux-amd64-v1-heap`. Compiler source input: tree
`dac09f6a2affe04057dcccba000efebae1868d51` (the final PR follow-up only
changed verifier scripts); compiler binary SHA-256:
`b9b204bbbca857e8965fe4f60ca03b42cf08ba8d6c0e6696f14cc0d6cf76e2ef`.

All three original Go test roots passed in Go. Both pinned Rust profiles
matched 4,096 p0031, 4,096 p0076, and 95 p0078 differential inputs, plus
one `Solve` result and one direct control per package (`compute(nil, 0)`
for p0031/p0076, `compute(7)` for p0078). The p0078 original passed in both
native profiles; changing the
second original expectation caused the named subtest and test root to fail.
The p0078 production Rust leaf is byte-identical in the production-only and
unit-examples outputs, so this repository keeps only the latter crate.

SHA-256 of the matched Go, Rust debug, and Rust release output streams:

| Package | Lines including `Solve` and control | SHA-256 |
| --- | ---: | --- |
| p0031 | 4,098 | `53fcea68dcd40cbd37ae35bacb5ea1d83680a27e4330a10f223423ad664faa70` |
| p0076 | 4,098 | `90ea27c4666e5f6b0f6f1c0a4dd3425b93e68650cfe9101534168868e8d117eb` |
| p0078 | 97 | `2a19b12bc3cd34bdb8093b85257787d99195b453381d67f0ec982ee875f8389b` |
