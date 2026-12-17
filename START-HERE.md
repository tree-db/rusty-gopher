# Run the first real Go → Rust port

This is the **unchanged two-file TreeDB package `internal/strictjson`**, not a hand port or a translation of the TreeDB engine. TreeDB uses it to reject ill-formed UTF-8 and unpaired Unicode surrogate escapes in JSON metadata. Both its production code and upstream test are emitted by the deterministic CLI.

- **Read the real input:** `upstream/strictjson/valid.go` and `valid_test.go`
- **Read the full Rust output:** `generated/strictjson/src/ported/valid.rs` and `valid_test.rs`
- **Pin:** [TreeDB ef5b689e](https://github.com/tree-db/treedb/tree/ef5b689e700fb691bec07e7f472feca7be443453/internal/strictjson). The two Go files are byte-identical; `go.mod` is a package-only wrapper.

## Try the output directly

From this folder, with stable Rust 1.93.1, no Go or network needed:

```sh
cargo test --offline --locked --manifest-path generated/strictjson/Cargo.toml
```

## Generate it yourself

The reproducible replay was qualified with Go 1.26.3 on linux/amd64, stock JSON v1, Rust 1.93.1, Python 3 and Bash.

```sh
go build -o /tmp/go2rust .
/tmp/go2rust translate --source upstream/strictjson --out ./strictjson-rust
cargo test --offline --locked --manifest-path strictjson-rust/Cargo.toml
# Full comparison, including a test that deletes the Unicode checks:
bash verify-real.sh
```

The translator uses Go's parser and type checker, then emits Rust with fixed lowering rules. No LLM, Go runtime, cgo, Rust dependencies, or handwritten TreeDB code runs in the Rust crate. Rust adapters implement four named Go library operations: bytes.IndexByte, utf8.Valid, encoding/json.Valid (syntax only) and strconv.ParseUint (constant base 16, width 16). That is different from translating those libraries. The independent oracle compares Go and Rust separately on JSON syntax, the unchanged TreeDB validation, the integer parse, and byte/rune handling, so a stricter library adapter can't fake passing TreeDB's checks.

`verify.sh` is the prior generic-language regression suite. `FEATURES.md` lists what the tool can and can't translate. The package has no claim on whole-engine coverage or performance.
