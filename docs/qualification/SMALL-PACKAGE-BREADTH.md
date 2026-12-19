# Small-package breadth replay

Three unchanged Go production packages outside the stock-library cohort were checked using the same default compiler and no replacement Go dependency. No compiler changes, performance claims or stock-cohort increments are implied.

- [Segment fasthash](https://github.com/segmentio/fasthash/tree/438ae7d4d2939b780efe690a462481525d732f2e): both source files of each of `fnv1` and `fnv1a` emit Rust. Go-native tests pass. A separate observer compares 2,974 inputs across 12 public functions and two constants per package, byte for byte in Rust debug and release.
- [iter](https://github.com/bradfitz/iter/tree/e8f45d346db8021e0dd53899bf55eb6e21218b33): one unchanged source file and the original `ExampleN` pass in Rust debug and release with `--tests examples`. The original `TestAllocs` passes in Go only. Generated Rust has no allocation guarantee.

With pinned Go 1.26.3 (linux/amd64), Rust 1.93.1 and a prebuilt `go2rust` binary:

```sh
./scripts/verify/verify-breadth-small.sh ./go2rust
```

Inputs, licenses and generated Rust are checked into the tree. The script checks source digests, regenerates all crates, compares emitted files, and executes native Rust offline with no Go on its PATH. The checksum observers are separate from the generated Rust.
