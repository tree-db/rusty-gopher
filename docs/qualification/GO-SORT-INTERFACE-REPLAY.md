# Concrete Go sort callbacks: Scope and replay

`sort.Sort` and `sort.IsSorted` over an admitted named value slice resolve
the original typed `Len`, `Less`, and `Swap` methods. The sole supported
length is the real slice length. The calls use the original indexed
callbacks, shared backing and Go 1.26.3 callback schedule rather than
choosing an independently equivalent final ordering. This covers observable
mutations and the ordering of equal elements. The receipt pins the Go
sort sources. No interface object, pointer receiver, arbitrary length,
or change to Go's global randomness is implied.

Run `./scripts/verify/verify-sort-interface.sh` with Go 1.26.3 and Rust 1.93.1.
It checks the pinned complete `golang.org/x/mod/semver` Go source
subtree, the two original file hashes, and all nine original Go unit tests.
The unchanged entire production Go file is emitted into the standalone
Rust crate. The default full native unit selection still refuses before
output: the original `TestSort` uses process-global `math/rand.Shuffle`,
which this compiler does not lower. The production verifier checks that
refusal separately from the native unit replay below.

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

## Eight unchanged original units

`./scripts/verify/verify-semver-string-singletons.sh /path/to/go2rust` checks all nine
unchanged Go units and generates the same two source-file counterparts in
Rust. With `--omit-unit-root TestSort`, eight unchanged original units pass
in native Rust debug and release. The selection ledger explicitly identifies
`TestSort` and `BenchmarkCompare` as omitted. The verifier regenerates the
crate byte-identically and runs without Go on the native PATH.

`TestMajorMinor` uses `strings.Count` and `strings.LastIndex` with one-byte
constant needles. The compiler verifies the standard package, typed
signature and exact byte length, then scans raw Go string bytes rather than
Unicode characters. The source operand is evaluated once; existing order
guards still apply. The mapping does not admit an empty, dynamic or
multi-byte needle, change any original test fixture, or implement global
randomness. The separate raw-byte control matches 65,617 Go observations
per native profile, including NUL and invalid UTF-8. Replacing last position
with first position fails the unchanged `TestMajorMinor`. A same-named
local package remains an ordinary compiled dependency. The existing parenthesized-builtin fence also applies in the new
string-operation graph. Constant-folded calls and actual shadowed local
functions are not mistaken for unsupported builtin dispatch. Neither
replay is an allocation or performance claim.
