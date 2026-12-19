# Stock saferio, default append profile

The **unchanged** Go 1.26.3 library and its original test file now translate with
no explicit heap profile or Go compiler flags. Both prior default paths refused
at the spread on `internal/saferio/io.go:58`.
Native Go and both Go-free Rust profiles pass the three original roots and their
14 original subtest callbacks. The old opt-in heap outputs are byte-identical
before and after.

The admission proof covers a plain local nil-starting byte-slice owner with only
typed `b = append(b, tail[:n]...)` writes, builtin length queries, and direct
returns. The source slice is a distinct local/formal and the bound is a constant
or local, not a call. Captures, aliases, views of the growing owner, incoming
backing, mixed appends, other writes and control transfers that defeat the
certificate are not admitted by this rule. Go 1.26.3 lowers the admitted spreads
before the fixed-arity SSA stack-append path. Its backing can only be nil or
returned by `growslice`; there is no stack backing to promote at return.
The [site proof](sites.json) pins both relevant Go lowering sources and the
existing Go runtime allocator sources. It does not silently turn on heap-mode
features. Stock linux/amd64 v1 only.

The paired 6,644-record oracle independently checks contents, error identities,
reader observations, capacities and zero-initialized capacity beyond length.
A 20,971,537-byte read returned capacity **25,608,192** in each genuine binary.
Clamping capacity changed that record without changing its payload. A separate
dirty-tail mutant was caught by the tail assertion. Four valid-Go ownership
controls refused atomically. Full Go by Example default/legacy replay adds no
scope and reports zero regressions across all 85 lessons, including 21 exact
approved native commands and seven readable commands in both Rust profiles.

Replay: `./verify-saferio-default.sh BASELINE_COMPILER CANDIDATE_COMPILER NEW_OUTPUT`.
Baseline source was merged #331 `48c836e42bc2209f42bbf79a3c2ef818eb6b4a1e`.
This is a new default-profile package result **outside the frozen fixed-27
denominator**. No performance timing or general default append coverage is
claimed.

The composed candidate on #334 also passed the unchanged saferio
unit/example suite with no append profile, all 6,644 cap/content/tail
observations in both Rust modes, and both mutants. Full generated Rust
is included. Compiler SHA-256:
`644a1c05bccc265d8a53badc98be2edd05b2dd84b69d51dcb53579372fd0660e`.
