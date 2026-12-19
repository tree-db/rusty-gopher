# Complete original Ring suite, exact combined replay

Compiler binary SHA-256: `26af66d6668fe7ae11bca3028ec7b27c18457c37368952f6fc9a0675a62ec7d0`.

Go 1.26.3 Linux/amd64 and Rust 1.93.1. Eight original unit tests and seven examples pass together in Go and Go-free Rust debug and release under explicit unit-examples mode. No original test root was omitted. Typed reachability omits only an unreachable private diagnostic helper. The mutant fails original TestLink3. See the [replay scope](../../oracle/recursive-ring-all/README.md).

Generated Go standard-library derivatives are subject to [the Go license](../../licenses/go-1.26.3/LICENSE).
