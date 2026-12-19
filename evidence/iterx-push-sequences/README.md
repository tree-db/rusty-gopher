# Unchanged iterx qualification

This is the complete Rust crate emitted in [exact hosted qualification](https://github.com/tree-db/rusty-gopher/actions/runs/50553982335) by the compiler built from PR head `0b44b4a398276745c66f8fc152270b5f65c625b0`. The run built the merge candidate `d124d6fffcbfc81d11688c7459cd354f0ebca358` and tested the actual emitted crate. The two original Go examples (`ExampleMap` and `ExampleFilter`) passed in Go and Go-free Rust debug and release. The separate 19-row downstream Rust API tape matched Go in both Rust profiles. It is not an additional translated original test.

The input is unchanged from [min0625/go-exp at 6f368666](https://github.com/min0625/go-exp/tree/6f3686660aeea92f6340fbebc4c99578334fa568/iterx). The ported Rust files are machine-generated adaptations; see the original [Apache-2.0 license](LICENSE-upstream). For a fresh replay run `bash scripts/verify/verify-iterx-push-sequences.sh GO2RUST PINNED_GO_EXP_GIT_CHECKOUT NEW_RESULTS`. Test the captured crate with `cargo test --offline --locked --manifest-path native/Cargo.toml --lib` from this directory.

`SHA256SUMS` is the exact hosted artifact manifest. This README and the upstream license were added when archiving it.
