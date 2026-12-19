# Whole-package replay: strcase v0.1.0

The compiler maps all six unchanged Go files of the original
[iancoleman/strcase v0.1.0](https://github.com/iancoleman/strcase/tree/23e9d4e5c09d4767bb6a4d9fdc49a9d548b70898)
package into one Rust source file per original. This is the pinned dependency
version, not a claim about other releases.

| Original Go files | Generated Rust |
| --- | --- |
| [acronyms.go](../../upstream/strcase-v010/acronyms.go), [camel.go](../../upstream/strcase-v010/camel.go), [snake.go](../../upstream/strcase-v010/snake.go) | [acronyms.rs](../../generated/strcase-v010/src/ported/acronyms.rs), [camel.rs](../../generated/strcase-v010/src/ported/camel.rs), [snake.rs](../../generated/strcase-v010/src/ported/snake.rs) |
| [doc.go](../../upstream/strcase-v010/doc.go) (package documentation only) | [doc.rs](../../generated/strcase-v010/src/ported/doc.rs) |
| [camel_test.go](../../upstream/strcase-v010/camel_test.go), [snake_test.go](../../upstream/strcase-v010/snake_test.go) | [camel_test.rs](../../generated/strcase-v010/src/ported/camel_test.rs), [snake_test.rs](../../generated/strcase-v010/src/ported/snake_test.rs) |

All **10 original semantic unit roots** run in native Go and Go-free Rust
debug and release. All **nine public functions** match byte-for-byte on 4,096
deterministic inputs per profile, including acronyms, delimiters, ignore
bytes, Unicode whitespace, and malformed UTF-8. Output SHA-256:
`8fbcc88dfabac1025075f297a71af4802c300fd95dbbfa2fe9c455259c828f0e`.

## Reproduce

```sh
# Go 1.26.3/linux amd64, Rust 1.93.1, Python 3.
bash scripts/verify/verify-strcase-v010.sh

# Build and run the checked-in Rust without Go:
cargo test --lib --locked --offline --manifest-path generated/strcase-v010/Cargo.toml
```

The verifier rebuilds deterministically, checks hashes and one-to-one
manifest coverage, then removes Go source from the native Rust run. It
checks that a changed expected string makes the original Rust unit fail.
All tests are unchanged; the local module wrapper does not modify the
pre-module source.

## What unlocked the package

- A private literal string-to-string package map supports read-only
  lookups, including the Go presence bit, over the already immutable
  vector of exact keys and values. This is not a mutable global map or a
  claim of Go map lookup cost. A same-file local can shadow a map without
  conflicting with the generated Rust static, even when every lookup is
  unevaluated. The verifier tests live and both kinds of dead reads separately.
- A short declaration of an empty `strings.Builder{}` is an addressable
  zero local, not a builder copy. The exact native `WriteByte` adapter
  appends one raw byte and returns nil, reusing the same builder storage.
- A nongeneric private test helper taking standard `testing.TB` can use
  the current native `*testing.T` handle. Arbitrary interface boxing,
  a nil testing handle, or an escaped handle is still outside scope.
- In `--tests unit-examples`, a private ordinary test helper with first
  formal exactly `*testing.B` can be omitted only if it is referenced and
  every typed reference comes from omitted benchmark roots. The original
  Go test package is still checked. Retained references and linkname
  checks continue to prevent unsupported references to omitted code.

Ten benchmark roots and two private benchmark-only helpers are explicitly
omitted; there are no unit omissions or speed/allocator claims.
