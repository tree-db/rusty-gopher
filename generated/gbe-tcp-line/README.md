# Original Go by Example TCP Server, translated

This is the Go-free offline Cargo tree from the unchanged, pinned original TCP Server source. It builds on Rust 1.93.1. It tries to listen on all interfaces: verification compiles this exact source but never launches this binary. A separate address-only loopback fixture exercises the live response and is stopped by its bounded replay harness after the probes.

To regenerate and compare the archive, see [the verifier](../../docs/qualification/GBE-TCP-LINE.md). No executables or build outputs are committed here.
