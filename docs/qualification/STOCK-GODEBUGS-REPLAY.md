# Stock internal/godebugs: live addresses of global records

Go 1.26.3's unchanged production file now translates, including its binary
search over the GODEBUG metadata inventory. A typed address of an element
activates direct length/capacity and indexed value/address operations for the
specific package-owned populated public flat record slice. The existing
literal initializer/storage bounds still apply. Header escape, rebinding,
and ambiguous newly reachable sibling evaluation order remain rejected before
output. This does not admit arbitrary slice element addresses or public
array pointers.

A returned address aliases the original row, not a boxed copy. Rust holds the
existing shared vector and element index; getting a row address does not
allocate another row. Reads/updates through a returned pointer and through
the underlying table see the same value. Other translated crates keep their
existing pointer representation when they do not use the new address form.
The runtime remains single-threaded; it does not add a cross-thread Go ABI.
The checked addresses use existing slice-bounds failure behavior, not an
additional Go recovery/panic-payload profile.

Run `./scripts/verify/verify-stock-godebugs.sh` on Linux amd64 with Go 1.26.3 and Rust 1.93.1.
It verifies original Go files and notices, byte-identical regeneration of the
[complete generated crate](../../generated/stock-godebugs), and 2,384 exact rows
in each Go-free Rust debug/release run, including every metadata row, malformed
byte keys, missing entries, shared-pointer updates, and backing restoration.
A mutant that returns row copies fails the alias oracle.

Both unchanged original external tests are archived, but neither was
translated: the full native test request refuses at `internal/testenv`.
In the pinned Go toolchain, `TestRemoved` passes and `TestAll` skips when the
distribution omits `doc/godebug.md`. This is production parity and a
standalone alias/lookup oracle, not a claim of native original-test parity.
