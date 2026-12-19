# Original x/net HTML atom tests in Rust

The pinned [golang.org/x/net/html/atom v0.40.0 source](https://go.googlesource.com/net/+/refs/tags/v0.40.0/html/atom)
is unchanged, including all generated tables and tests. HTML tokenizers
use this package for fixed integer IDs for tag and attribute names.

Rusty Gopher translates both production and both original unit-test files.
All four upstream roots pass in Go and Go-free Rust debug and release:
known atoms, generated lookup table entries, near misses and an intentional
hash collision, and case-sensitive SVG names. The original benchmark root
and source generator are outside the selected execution scope.

```sh
./scripts/verify/verify-xnet-atom-tests.sh          # requires Go 1.26.3/amd64, Rust 1.93.1
./scripts/verify/verify-xnet-atom-tests.sh ./go2rust ./pre-feature-go2rust
```

The reusable boundary is direct iteration of a private package slice of
already-supported builtin scalars: its header is read-only, and iteration
binds copied scalar values. Returning, rebinding, or mutating global
storage is not enabled. The existing typed byte-capacity guard qualifies
the direct local consumers in atom because their transitive uses are
length, range, and indexing reads. Unknown forwarding, header escape,
mutation, or observable capacity still refuse.

Test diagnostics also handle bare `%#v` for checked unsigned values without
custom formatting or GoString hooks, and `%d` for ordinary named integer
values. The existing bare `%#x` for builtin unsigned values and `%#v` for
byte slices still work. This is not general Go format dispatch,
fixed-width sharp formatting, or an allocation claim.

The replay checks original file digests, builds Go references, regenerates
Rust deterministically, and runs native tests without Go on PATH. It also
requires the actual original tests to detect a broken generated lookup,
checks intentional test-message byte fragments, and checks atomic refusal
for mutation, capacity exposure, and custom GoString formatting.
