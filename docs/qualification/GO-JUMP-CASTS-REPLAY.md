# Whole unchanged Go Jump Consistent Hash -> native Rust

[Original pinned package](../../upstream/go-jump-ba001c3) uses one Go
production file. It is translated with the default production profile
(no append or benchmark options) and has a [complete checked-in Cargo
crate with the actual original test file](../../generated/go-jump-ba001c3).
Go and Go-free Rust debug and release run both original correctness
tests: TestHash and TestGolden. BenchmarkJump is outside the selected
scope; no timing comparison is implied. The only extra Go package
file is a dependency-free go.mod for the legacy upstream module.

Use pinned Go 1.26.3 Linux/amd64 v1 and Rust 1.93.1:

```sh
./scripts/verify/verify-go-jump-casts.sh
```

It accepts `JUMP_COMPILER` pointing to an existing compiler. An
optional before-fix compiler shows the actual baseline refusal at
jump.go:19:7. The replay authenticates original blobs, regenerates
deterministically, checks manifests/test selection, and runs both
original tests and Go/Rust production differential plus an independent
numerical boundary oracle. Neither Cargo profile can call Go.

## Numeric scope

The stock Go 1.26.3 AMD64 target lowers runtime binary64-to-signed32/64
through CVTTSD2SL/SQ with default `converthash` disabled. Invalid
conversion gives signed MIN; within range results truncate towards
zero. Integer-to-binary64 uses nearest-even. The compiler captures the
exact typed dynamic sites, preserves evaluation once and applies the
established graph sibling/byte-capacity protections. A stock mode
receipt lists only dynamic conversions actually emitted. The profile
rejects custom conversion debug settings for live casts. Only existing
exact integer and binary64 builtin representations are admitted.
A proven short-circuited arm is checked and emitted with the same
typed lowering, but does not activate live cast checks or appear in
the live cast receipt.

Independent numeric checks decompose raw f64 bits with integer arithmetic:
signed zeros, both signs of nonfinite/NaN cases, subnormals, adjacent
representable values around signed boundaries, signed/unsigned integer
ties past 2^53 and separate generated heldout tapes. Wider unsupported
operations and real hidden-order/capacity counterexamples fail before
any output is published. A mixed private byte append case also checks
that byte snapshots and float truncation compose, without weakening
its previous order and byte capacity checks.

Jump's algorithm and API are untouched. Tested positive bucket counts
are within the signed 32-bit representable range; no claim of
termination is made for extreme values outside that tested domain.
This is a real external application-library result, not an additional
package in the frozen stock-Go coverage sample.
