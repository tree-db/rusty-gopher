# parquet-go byte operations, pure-Go profile

Unchanged [parquet-go v0.33.0 internal/bytealg](../../upstream/parquet-bytealg-v0330/SOURCE.md)
production translates under pinned Go 1.26.3 linux/amd64 v1 with
`GOFLAGS=-tags=purego`. The [complete generated Rust](../../generated/parquet-bytealg)
includes the three selected original source files and both APIs, `Broadcast`
and `Count`. This qualifies one dependency package on TreeDB's Parquet path,
not the Parquet engine or TreeDB.

The singleton `bytes.Count(data, []byte{value})` adapter counts the visible
bytes of a borrowed slice without a temporary needle allocation, and only
borrows after both arguments are evaluated. Named input slices and dynamic,
keyed, empty, and multi-byte separators are outside its admission scope.

Run `./scripts/verify/verify-parquet-bytealg.sh [compiler] [prior-compiler]`. It checks
2,920 rows independently against stock Go and Python in each Go-free Rust
profile, including all 256 needle values, nil/empty and overlapping views,
argument mutation, and long/tail lengths. Both original Go tests pass.
The unchanged Rust original-test selection still refuses
`internal/quick/quick.go:49`, where the seeded local RNG is passed to a
reflection callback outside the nonescaping local RNG subset; default and SIMD/assembly builds are not tested.
