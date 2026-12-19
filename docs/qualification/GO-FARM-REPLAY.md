# FarmHash v0.0.0-20240924180020-3414d57e47da

The ordinary noncryptographic hash library's complete active Go package is
taken from [dgryski/go-farm 3414d57e](https://github.com/dgryski/go-farm/tree/3414d57e47dafc94b763b0f8a0470333f5f44051).
The original pure-Go build path on pinned Go 1.26.3 Linux/amd64 is selected
with `CGO_ENABLED=0 GOFLAGS=-tags=purego`. No input Go function or test was
rewritten. The two other Go files and assembly are preserved but excluded
by original build constraints, not translated or represented as Rust.
The synthetic go.mod wrapper only names the original pre-module source.

- All **7 active production files + both original test files** have
  deterministic Rust counterparts. All **10 original semantic unit
  tests** pass in Go and in both Go-free Rust profiles, including the
  original 1 MiB Fingerprint64 fixture.
- **6,276 paired inputs across 10 exports per profile** check binary
  payloads, sizes around algorithm boundaries, seeds and lengths through
  64 KiB. The output hash is
  `51b8ed066ea5aa769b1250a8bad473d06ffe3a860228ac1b5754a93f7a779bac`.
- **Five original benchmark roots** are explicitly omitted. This is not
  a throughput or allocation parity claim.
  The excluded upstream Hash128 benchmark hashes its full buffer, not
  slices sized by its subtest names. The archived assembly generator
  requires separate upstream setup and is not part of this replay.

## Review in three scopes

1. **Scalar operations:** exact standard RotateLeft32 becomes the native
   Rust fixed-width rotation with signed counts reduced modulo 32.
   Bitwise compound writes apply only to direct plain local value-record
   fields and simple scalar operands. Pointer writes or reordered sibling
   effects do not inherit this support.
2. **Byte bounds:** the baseline's straight-line prefix proof stays
   independent. The explicit `--prove-closed-byte-windows` option enables
   induction over recognized checked loop headers, exact power-of-two
   quotient/remainder identities for tails, and private direct-call
   preconditions inferred from every typed call site. No unchecked
   storage access is generated.
3. **Original tests:** immutable positional scalar records and word
   tables hold the exact golden vectors. The unused bounded zero
   allocation left by omitted benchmarks is handled narrowly.
   `--test-byte-capacity` verifies nine exact Go compiler zero-copy
   classifications under the pinned purego profile and emits the
   resulting capacity receipt; there is no guessed native allocation
   policy for other slices.

**No-go fallback:** a call through a value, an unknown jump, an unproved
tail bound, or a missing original Go test capacity fact stays unsupported.
Do not force the proof, rewrite the untouched Go, or omit tests to claim
parity. Keep that operation on the Go side (or use a separately tested
hand-written Rust module) until a general proof is available.

Run `bash scripts/verify/verify-go-farm.sh` with Go 1.26.3 Linux/amd64, Rust 1.93.1,
and Python 3. Rust execution after generation runs without Go on PATH.
