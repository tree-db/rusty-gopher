# Verified readable Rust pilot

Exact compiler SHA-256: `b4bc9b645f623893bf5968249512699c2fdd3e2e1e2190a27b341706d1f7f3e1`. Ref exact Rusty Gopher main after #326, native Go 1.26.3 and Rust 1.93.1.

The prime fixture emits the direct `if is_prime(n) {` and no loop labels. Both generated crates are complete and preserve the original counterpart paths. The branch fixture emitted 4 numbered loop/body labels instead of 18, retaining referenced targets. Its 21 Go rows matched Rust debug/release in both legacy and readable mode. The independent multi-package fixture reproduced command output and passed both original internal/external tests in Go-free Rust debug/release. Explicit and implicit legacy output match the prior compiler for the qualified fixtures. In readable mode the scoped Go-valid blank function, range, closure, and unsupported slice controls refuse atomically. This is opt-in and proves ordinary scalar source, not all Go packages.

Replay: [naming and scope](../../oracle/readable-rust-layout/README.md), [loop proof](../../verify-readable-for-layout.sh), and [manifest acceptance](../../tooling/readable-layout/README.md).
