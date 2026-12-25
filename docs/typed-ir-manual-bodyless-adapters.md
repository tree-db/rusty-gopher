# Explicit originally bodyless Go function adapters

This narrow opt-in lets a selected ordinary local Go source declaration
without a Go body call an independently supplied handwritten Rust function.
It does **not** translate assembly, give a native symbol provider authority,
omit an import or a package initializer, or relax the default source gate.

The first scope is Linux/amd64 Go 1.26.3 under the existing fixed cache-only
ordinary selected-source profile. Use a fresh output, command entry, omitted
tests, no postprocessing, and both explicit inputs:

```sh
rusty-gopher translate --backend typed-ir --source ./consumer --package . \
  --tests omit --postprocess none --source-dispositions ./consumer/source-dispositions.json \
  --manual-adapters ./consumer/manual/manual-adapters.json --out ./new-rust
```

- Source dispositions remain `go2rust-selected-source-dispositions/v1`:
  complete actual selected ordinary Go and assembly inventory, exact source
  SHA-256, actual bodyless declaration and noescape directive byte spans and
  SHA-256, native symbol roster and restricted unentered assembly grammar.
  This is source custody only, not a callable grant.
- Use the separate `go2rust-manual-bodyless-adapters/v1` manifest schema:
  ordinary `adapters` entries with package/file/function and exact Go/Rust
  source SHA-256, `args: []`. The compiler only admits an actual receiverless,
  nongeneric, nonvariadic original bodyless declaration with signature
  `func() bool` and an unnamed result. The handwritten Rust file stays in
  the original main module, separate from generated source; its
  `pub(super) fn invoke() -> super::Result0` is compiled against the exact
  checked generated bool ABI. No synthesized Go AST body is used.
- Exact direct source call sites (including actual package variable
  initialization) use that one generated, independently verified manual
  wrapper. Every other selected original bodyless declaration remains
  source-only; reaching it without an explicit adapter refuses. Existing
  ordinary body-only manifests v1–v6 do not grant this authority.

The emitted `go2rust-source-dispositions.json` receipt v2 distinguishes
`proof.adapted_bodyless` from `proof.unentered_bodyless`, preserving source
spans, actual instance/symbol/adapter identities and the whole original
`InitOrder`. `go2rust-manual-adapters.json` uses the separate bodyless receipt
schema with the original stable bodyless declaration ID and exact handwritten
and wrapper source hashes. No original native assembly implementation is
generated or linked into the Rust output by this profile.

The adapter is user-authored and must implement the original function's
real behavior; a source digest and typed bool signature are not a proof of
semantic equivalence. Qualify the intended native original versus Go-free
generated Rust on actual inputs and hosts. The first standalone selected
source scope forbids archive/capsule/external/resource/maintenance and
other unproved combinations, including arbitrary native assembly code,
raw pointer or effectful signatures, and automatic candidate promotion.
A bodyless Go declaration has no Go body to generate automatically; no
existing handwritten implementation should be silently overwritten.
