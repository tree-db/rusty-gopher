# Concrete Go sort callbacks: Scope and replay

`sort.Sort` and `sort.IsSorted` over an admitted named value slice resolve
the original typed `Len`, `Less`, and `Swap` methods. The sole supported
length is the real slice length. The calls use the original indexed
callbacks, shared backing and Go 1.26.3 callback schedule rather than
choosing an independently equivalent final ordering. This covers observable
mutations and the ordering of equal elements. The receipt pins the Go
sort sources. No interface object, pointer receiver, arbitrary length,
or change to Go's global randomness is implied.

Run `./verify-sort-interface.sh` with Go 1.26.3 and Rust 1.93.1.
It checks the pinned complete `golang.org/x/mod/semver` Go source
subtree, the two original file hashes, and all nine original Go unit tests.
The unchanged entire production Go file is emitted into the standalone
Rust crate. The unchanged Rust test selection is expressly **not**
qualified: the original `TestSort` calls `math/rand.Shuffle` on the
process-global RNG, and the verifier requires the refusal before output.

The independent oracle compares all public semver operations, including
in-place sorting, across 4,096 deterministic malformed, raw-byte,
boundary and duplicate-bearing inputs. A separate 512-case typed Go
fixture independently compares Less/Swap counts and a rolling call-order
receipt as well as final contents, across empty, short, sorted, reverse,
rotated, duplicate-heavy, nearly-sorted, and shuffled slices up to length
513. Both output streams are byte-identical in Go-free Rust debug and
release. Deliberately disabling sorting must change the callback oracle.
Four refusal controls cover an arbitrary Len, dynamic interface, a sibling
effect/trap, and an unproven dynamic conversion capacity.

This is production coverage plus differential validation, not original
Rust unit-test coverage or a performance claim.
