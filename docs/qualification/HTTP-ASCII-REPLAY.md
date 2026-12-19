# Go HTTP ASCII in Rust

`generated/http-ascii/` contains a complete Cargo crate: `print.rs` and
`print_test.rs` are the unchanged Go package's generated counterparts; the
manifest records the source hashes. Both original Go files and upstream
notices are in `upstream/go-http-ascii/`.

Run the original tests with only Rust installed (debug and release):

```bash
target_dir=$(mktemp -d)
trap 'rm -rf "$target_dir"' EXIT
cargo test --offline --locked --target-dir "$target_dir" --manifest-path generated/http-ascii/Cargo.toml
cargo test --offline --locked --release --target-dir "$target_dir" --manifest-path generated/http-ascii/Cargo.toml
```

On stock Go 1.26.3 Linux/amd64, with Rust and Python 3 on `PATH`, run the
complete qualification:

```bash
bash scripts/verify/verify-http-ascii.sh
```

This replays both original Go tests and both native Rust profiles, visits
all 11 original subtest callbacks, compares 1,116,429 black-box records in
each profile, and makes sure a wrong ASCII fold fails the original test. The
reference includes every Unicode scalar, every one-byte string, and mixed
malformed input for the independently selected `strings.ToLower` adapter.

The change adds an opt-in standard-library lowering only for an exact direct
`strings.ToLower` call. It uses Go's simple Unicode mappings, not Rust's
multi-scalar or locale-specific mapping. It does not import the Diff/Txtar
compiler features or make claims about other Unicode transforms.

[Builder compatibility replay](../../scripts/verify/verify-builder-shared.sh) also checks that enabling
this shared string representation preserves ordinary Builder writes and older
snapshots. The generated HTTP ASCII crate itself does not use Builder.
