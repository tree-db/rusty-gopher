# Exact borrowed-leaf differential witness

Create a temporary module `fixture.test/byteleaf` with Go 1.26.3;
copy `leaf.go.in` to `leaf/leaf.go` and `driver.go.in` to `main.go`.
Run this unchanged Go driver for the reference output. Translate
`--package ./leaf --tests omit --postprocess none` using the baseline and
candidate compilers independently. In each generated crate use
`native.rs.in` as `src/bin/check.rs` with `PACKAGE` replaced by
`p_eb3d4a66fcbd7ad6` (SHA256-prefix module ID for this
manifest's full package string).
Run both Go-free Rust debug and release. All 2,050 lines must match:
SHA256 `a096fd0dad20b92a826242b119fdff47bf9346a64f368f6cc1c6e6ce57610ec0`.

Qualify the shape, not only output. The new Rust borrowed companion is
called from `Read`, `ReadField`, `Interleaved` and `ReadLazy`, and its
checked index contains no header clone. `EffectfulPeer` and `Escaped`
retain the ordinary owned calls. The driver verifies the aliased byte
after interleaved writes, clipped/nonclipped views, lazy short circuit
before bounds checking, and non-eliminated traps for nil, empty-backed,
negative, high, clipped and lazy cases. Typed Go unit controls cover
additional escape, shadow/indirect, other-file, closure, mutable helper
and boxed caller cases.
