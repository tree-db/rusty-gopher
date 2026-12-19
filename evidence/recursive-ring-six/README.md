# Exact combined Ring six-unit replay

Compiler binary SHA-256: `10c3b6a42d0d35862a2ea8da6c40bcbd9935e607d49ef158d187fcb5078d0968` on the source with #319 and #320.

Go 1.26.3 Linux/amd64 and Rust 1.93.1. Six named original Ring units passed in Go and Go-free Rust debug and release; both remaining units were excluded. All seven original examples passed separately. The test-helper save-order mutation failed original TestNew, and replacing the allocated zero-value slot with nil failed original TestMoveEmptyRing. Compiler vet and tests passed.

Replay: [test-helper ordering](../../oracle/recursive-test-helper-snapshot/README.md) and [stable zero-value identity](../../oracle/recursive-zero-local/README.md). Generated Go standard-library derivatives are subject to [the Go license](../../licenses/go-1.26.3/LICENSE).
