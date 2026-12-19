# Unchanged Go wordwrap to native Rust

The shipped inputs are the production and original test files from
[mitchellh/go-wordwrap v1.0.1](https://github.com/mitchellh/go-wordwrap/tree/ecf0936a077a4bd73a1cc2ac5c370f2b55618d62).
They are copied unchanged and pinned by the [source hashes](../../upstream/go-wordwrap/SHA256SUMS).
The [implementation](../../generated/wordwrap/src/ported/wordwrap.rs) and
[translated original test](../../generated/wordwrap/src/ported/wordwrap_test.rs)
are separate Rust counterparts; Cargo does not depend on Go or a model.

```sh
cd generated/wordwrap
cargo test --offline --locked
cargo test --offline --locked --release
```

From the repository root, with Go 1.26.3 Linux/amd64 v1 and Rust 1.93.1:

```sh
bash scripts/verify/verify-wordwrap.sh
bash scripts/verify/verify-byte-buffer-flow.sh
bash scripts/verify/verify-buffer-order.sh
```

The first command checks all twelve original table entries, regenerates both
Rust files twice, runs Rust debug and release without a Go tool on PATH, and
compares 2,129 complete byte strings per profile. NUL, malformed UTF-8,
Unicode whitespace and nonbreaking space, long lines and unsigned widths
are included. The original test rejects a deliberately wrong whitespace
classification. The second command independently checks 128 buffered flow
cases, same-handle self-drain, a nil destination before or after a nonempty
write, and the `unicode.IsSpace` set over the Unicode range and out-of-range
sentinels. It refuses a retained slice backing, a Buffer value copy and an
opaque Writer destination that are all valid Go.
The order replay keeps four valid-Go examples from being translated with
changed side effects: nested arguments and enclosing calls for WriteTo
and IsSpace. Explicit staging reproduces Go, including the effect before
a division trap, in both profiles.

The warm no-copy transfer control had zero Go allocations per run and zero
Rust allocation/reallocation calls in 64 transfers in each profile. This
is only a warmed transfer control, not an end-to-end speed comparison.
