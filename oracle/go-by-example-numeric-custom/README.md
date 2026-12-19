# Go by Example: Number Parsing, Constants and Custom Errors

The **three selected new lessons passed unmodified** on one pinned
compiler, with exact native Go versus Go-free Rust debug and release
stdout/exit status and no stderr. This is 3/3 for this selected batch,
not a corpus-wide Go coverage score. Previously supported Interfaces
and Struct Embedding also passed as regressions on that exact binary
(5/5 originals in these two verifiers).

| Original | Exact stock Go stdout bytes | Scope |
|---|---:|---|
| Number Parsing | 66 | Default profile, pinned literal strconv semantics |
| Constants | 49 | Default profile; no `--allow-host-trig`, pinned stock literal sine result |
| Custom Errors | 22 | Exact stock `errors.AsType[*record]` and the closed pointer model |
| Interfaces | 73 | Previously qualified original, rerun |
| Struct Embedding | 93 | Previously qualified original, rerun |

The numeric verifier independently compares 10 binary64 bit patterns,
uses the existing toolchain's actual running-binary metadata, and checks
11 atomic refusals (result error escape/identity, nonliteral calls,
workspace/build profile, argument semantics). The Custom Errors /
Interfaces verifier checks 3 positive controls and 9 atomic refusals,
including wrapped mutation, typed nil versus nil-safe methods, live-row
address identity, and first-class `AsType` remaining unsupported. No
claim of arbitrary Go parsing, runtime trig compatibility, custom error
hooks, or general interface conversion. The two selected new compiler
features share a warmed compiler package build, not per-feature binaries.

Both verifier evidence directories contain the full untouched-lesson
generated Rust source, relevant control crates, native output bytes,
manifests, and refusal receipts. `SHA256SUMS` covers the archived files.
Compiler build sources are exactly the parent of this evidence commit.

Replay: `python3 -I verify-literal-numeric.py EXACT_COMPILER PINNED_GOBYEXAMPLE [OUT]`;
`python3 -I verify-gbe-record-interfaces.py PRIOR_ENUMS_COMPILER EXACT_COMPILER PINNED_GOBYEXAMPLE [OUT]`.
See each verifier for the exact Go/Rust pins, profile restrictions, and optional
trusted local cache bridge. No generated executable or cache is archived.
