# Exact combined Ring unit replay

Integrated after [#317](https://github.com/tree-db/rusty-gopher/pull/317) with the reviewed two-root patch. Compiler binary SHA-256: `e58d8b545b0055a202b719447635dafca0ff0ab5b8510fb7577dfa8531458dde`.

Go 1.26.3 Linux/amd64 and Rust 1.93.1. The unchanged original TestUnlink and TestLinkUnlink pass together in Go and Go-free Rust debug and release. The existing seven Ring examples passed both Rust profiles separately. The emitted-code mutant failed TestUnlink with "forward ring sum = 0; expected 55". go vet and go test passed. See the [replay and scope](../../oracle/recursive-ring-units/README.md).

Generated Go standard-library derivatives are subject to [the Go license](../../licenses/go-1.26.3/LICENSE). No build artifacts are included.
