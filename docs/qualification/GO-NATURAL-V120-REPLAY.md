# Unchanged natural-sort v1.2.0

The complete [maruel/natural v1.2.0 Git tree](https://github.com/maruel/natural/tree/47ee8d528d42693793eeca51d7759756fc18b76a)
is pinned and unmodified. All three Go source files map to distinct Rust
files. This is a follow-up to v1.0.0, not a second independent package: this
version adds signed natural comparison and uses named sort callbacks.
The three original test roots and three external stdout Examples pass in
pinned Go and Go-free Rust debug and release, from one original-test
selection. A separate observation run checks all 28 original subtest
invocations. Five original benchmark functions are explicitly unselected.

## Two reusable compiler additions

- Standard qualified `strings.Compare` uses Rust byte-slice ordering
  and returns precisely `-1`, `0`, or `1`, including invalid UTF-8.
  It is not Unicode collation or a rewritten Go standard library.
  Split competing traps or effects into separate source statements when
  the original evaluation order is not established.
- `slices.SortFunc` now also accepts a direct non-generic package
  function already in the compiled graph for builtin `string` or `int`
  elements, including a qualified imported one. It uses the existing
  pinned Go PDQsort implementation and a native Rust function item.
  Dynamic function slots, methods, specializations and functions from an
  uncompiled package are not covered by the new branch. The prior inline
  comparator path is unchanged.

Both features independently enable the existing graph guards for ambiguous
operand order, dynamic string-to-byte spare capacity, and parenthesized
builtin calls that would fall through to an undefined Rust binding.

## Reproduce

Run `./scripts/verify/verify-natural-v120.sh` with Go 1.26.3 linux/amd64 and Rust 1.93.1,
or pass an exact compiler executable. Replay hashes all seven official
Git blobs and reconstructs their upstream tree. It compares 74,457
Go/Rust API rows per profile, including all 65,536 one-byte string pairs,
natural signed outcomes and wraps, long numeric groups, and malformed
UTF-8. Another 3,095 rows per profile check native named callback order,
tie permutations, one evaluation of each slice expression, and in-place
updates to subslice backing with unmodified outer sentinels. The pinned
Go callback and comparison tape hashes are tracked. Go-valid inputs
exercise 12 atomic refusals, and a wrong comparison sign fails an
unchanged original unit. The runner does not assert allocation or speed
parity.

Use `NATURAL120_REPLAY_OUT=/new/directory` to retain the full generated
Rust crates, original source snapshot, independent caller sources, and
proof receipts.
