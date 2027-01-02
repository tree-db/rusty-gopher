# Ordinary generic scalar records and canonical error fields

The checked ordinary typed IR path can prove the selected concrete value-receiver `String` callback of a nonescaping local generic record when construction, receiver fields, branch, literal format, and all outer formatting uses have the recorded source and physical identity. The scalar rule requires concrete scalar fields; the separate error-field rule admits only the recorded builtin error field with an exact canonical `errors.New` literal or the omitted nil field, and the limited `%v` operation. Other callback bodies, arbitrary dynamic formatting, unknown field writes, constructor aliases, and unproved error sources are not admitted.

The qualification includes the untouched official Go 1.26.3 `test/typeparam/issue47272.go` (commit `2dc996f71b0ebafb77e64433e58333e049488a3c`, SHA-256 `3836410949e6e4a77c081734d158600f8baafffb5c804af546156825d99a82b4`, 1,071 bytes). The minimal module is `example.test/official_issue47272`. The original source and filename are preserved. The independent native reference exited 0, with empty stderr and exactly 29 stdout bytes:

```text
Some(1) None
Ok(1) Err(test)
```

Native stdout SHA-256: `7884684841276023ade76efbd6b44f0c51709ed31b88f8ff57741aaf7cb62d07`.

On historical compiler base `70d2c166995e4bf74b8b0e17081df8539fe23dc8`, the private six-leaf source candidate first passed the 17 checked source roots (both original layouts, neutral scalar and error controls, conservative refusals and adjacent recovery controls). Ordinary CLI then emitted both default and readable source archives, each with 14 Rust files and the one exact production counterpart `src/go/issue47272.rs`; the retained archive held 55 regular files and 12 directories. The retained offline Rust builds produced four byte-exact native matches: default/debug, default/release, readable/debug, and readable/release. Each binary had the complete corresponding 14-source executable dependency set, only platform dynamic libraries, and no Go runtime. The original native reference was not replayed during qualification. This is one ordinary no-argument program case, not support for arbitrary Stringer, errors, generic field escape, or panic recovery.

The durable parity test uses the same original source and inputs, verifies the ordinary emitted mapping, and independently measures Go and Rust in the checked helper. It does not replace the real selected source with a legacy adapter.
