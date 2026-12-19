# Stock Go stringslite in Rust

The entire unchanged Go 1.26.3 `internal/stringslite` production file
translates to a standalone native Rust crate. The original package has
**no test files**: the replay adds an independent test driver in a Go
overlay and never changes the installed original sources. Both Go-free
Rust profiles match the original implementation on 4,096 independent
rows across all ten public operations. Cases include malformed UTF-8,
embedded NUL, overlapping matches, an actual 32-bit polynomial collision,
empty operands and needles around the short-path threshold. `Clone`
still uses the existing safe owned snapshot of its fresh byte buffer.
The verifier checks nonempty native clones own separate storage.

Pinned typed shims map `HashStr`, `HashStrRev`, `IndexRabinKarp`, and
`LastIndexRabinKarp` for builtin `string` and `[]byte` to wrapping byte
arithmetic with a byte-equality collision check. The two Go search helpers
still require the needle not to exceed the input. The shims evaluate Go
arguments before taking immutable live slice borrows; they do not read
the capacity or retain an alias. Only direct typed stock symbols qualify.

The ordinary assembler `IndexString` has a length precondition and the
`MaxLen` runtime variable is CPU-dependent. Only the **exact source** of
stringslite (captured before parsing) may use the wrapper's short-path
search and its fixed tuning of 31. Both valid thresholds 31 and 63 choose
between implementations that return the same first byte index. The replay
runs Go with default features and with AVX2 disabled to compare the
chosen 31-byte threshold. Returning the global `MaxLen` directly and
calling unchecked `IndexString` from another source still refuse.
No new unsafe expression shape, assembler port, or native speed claim.

The stock `strings` and `bytes` searches can now get past the first
Rabin–Karp adapter refusal, but **neither whole package translates**:
their next exact production diagnostics are `strings/builder.go:8`
(unsupported `internal/abi`) and `bytes/buffer.go:166` (unsupported
panic operand), respectively. The typed direct callers in the replay
are authored tests of the shims, not original tests for those packages.

Run `./scripts/verify/verify-stock-stringslite.sh [go2rust]` using Go 1.26.3 Linux/amd64
v1 and Rust 1.93.1. It checks two identical emissions, Go / Rust parity,
five atomic direct-control refusals (including a nonconstant grouped
builtin without an emitted Rust binding), the pinned Go profile boundary,
a folded-constant positive and that removing the hash collision check
fails a real test. The original package and full generated crate
are included in this checkout.
