# Verified scalar payloads in recursive records

The compiler was built from local exact-source commit
`b8ced3273135865da981f32e5c6325e5a1325327`, tree
`9f3527eaf7137f0a9c7341e9cbf18961a1e0afb9`, composed with
merged byte-trim main `21ed0b12b57e8c707cc35bc60a4efab2bdf8982e`.
Compiler SHA-256: `c9c3b2e7085f9cd0176368bfe4a26ebbbc676f7421cd97af4f58d557226e34da`.

`./verify-recursive-scalar-any.sh COMPILER NEW_DIRECTORY` replayed one
topology program twice deterministically. All 17 stdout observations
across 13 Go scalar identities and the nil value matched pinned native
Go 1.26.3 and Go-free Rust 1.93.1 debug and release. Raw stdout is shown
as hex to retain NUL, invalid UTF-8, and spaces; the raw SHA-256 is
`cc6ef4c3ea0a0de62a17586d0af99edcd3fe5a9f5f3d05f8e9b0fa309011051b`.
Five valid Go programs outside the admitted shape refuse atomically.
The Go-only recover test verifies a sibling effect runs before the
division trap in a tuple that would box to `any`; the mutable-read
witness was refused by the pre-existing storage-order check.

The prior `./verify-recursive-record.sh` passed independently, including
explicit-dereference topology, lifecycle, and five refusal controls; its
raw stdout SHA-256 remains
`1dee7622bef3ab2243fdcf0dc4fa225f20f482056ec5304818acb0d959edc431`.

All 15 original `container/ring` unit/example roots pass against native
Go. Production now progresses through `Ring.Value any` to line 129's
`func(any)` callback, while selected original test translation first
refuses a captured callback at line 36. Both refuse atomically. No
unchanged Rust library or original Rust test success is claimed.
