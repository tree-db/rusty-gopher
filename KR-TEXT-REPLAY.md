# Whole-package replay: kr/text v0.2.0

Pinned upstream commit: [702c74938df48b97370179f33ce2107bd7ff3b3e](https://github.com/kr/text/tree/702c74938df48b97370179f33ce2107bd7ff3b3e).
The selected package is the upstream root library, not the repository's command
or companion packages. Three original production files and both original test
files are in `upstream/go-kr-text/`. The original module manifest is preserved as
`go.mod.upstream`. The replay uses an isolated Go module with the same import
path and no dependency on the separate tty-using command.

The actual generated Rust crate is `generated/kr-text/`. Its manifest records
all five source hashes and the one-to-one counterparts in `src/ported/`.
There are no Rust dependencies and no runtime Go bridge.

With Go 1.26.3 (Linux/amd64 v1), Rust installed, and no custom Go experiment or
GOFLAGS, run `CARGO_BUILD_JOBS=1 GOMAXPROCS=1 ./verify-kr-text.sh`. The verifier
is designed to run the six untouched tests in Go and both Rust profiles, check
deterministic generation against the archive, compare an independent 222-input
oracle (3,774 trace lines), detect a broken Split alias, and check refusals for
unproved capacity or the wrong profile. Linked Rust runs from an empty working
directory with an empty PATH. The
[stored-byte capacity replay](verify-stored-byte-capacity.sh) compares every
byte up to capacity for 26 indexed stores and 26 final Split views, including
empty final views and nonzero offsets. Clamping capacity and filling spare
bytes with nonzero data must each break parity in both Rust profiles.

## Scope

- Nested byte-slice variadics copy individual slice headers and retain caller
  backing under `...`. Appending nested byte-slice headers uses Go's pinned
  scanning allocator classes.
- Exact standard TrimSpace, Split, Replace and Join preserve nil versus empty,
  malformed UTF-8 boundaries, length/capacity and sharing or separation.
  Split's last view retains original capacity; Join and Replace copy.
- Direct indexed string conversions stored in exact `[][]byte` elements, and a
  direct global string conversion feeding the original standard Split, use
  the pinned no-inline Go heap capacity with zeroed spare bytes. Other
  observable dynamic cast capacities remain unsupported.
- A local exact Writer is a contents-only conversion consumer only with a
  verified allocator-return body, no non-Write uses, and a verified concrete
  Write formal. This is not arbitrary Writer dispatch or escape analysis.
- Private test tables can contain constant string slices and checked constant
  text views. Table fields can be indexed or ranged read-only; mutable aliases
  refuse. T.Log does not fail a test; T.Fail marks a failure without stopping.

The [IndentBytes allocation diagnostic](benchmarks/kr-text-indent-alloc/README.md)
measures the effect of single-value append staging on one 4 KiB input.
It is not a timing or package-wide performance claim. General
closure/interface support is not claimed.
