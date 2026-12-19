# Unchanged uniseg grapheme engine and original tests

Rusty Gopher translates [rivo/uniseg v0.2.0](https://github.com/rivo/uniseg/tree/75711fccf6a3e85bc74c241e2dddd06a9bc9e53d)
file for file. The full [generated Cargo crate](../../generated/uniseg/) contains
the [grapheme state machine](../../generated/uniseg/src/ported/grapheme.rs),
[Unicode tables](../../generated/uniseg/src/ported/properties.rs), and all eight
[original unit tests plus the original documentation example](../../generated/uniseg/src/ported/grapheme_test.rs).
These are the pinned package's Unicode 12 data and behavior, not a
claim about later Unicode releases.

    cargo test --offline --locked --lib --manifest-path generated/uniseg/Cargo.toml
    cargo test --offline --locked --lib --release --manifest-path generated/uniseg/Cargo.toml

No Go compiler or Go source is needed to run the archived Rust. With the
original inputs available, regenerate and compare using pinned Go 1.26.3:

    go build -o /tmp/go2rust .
    /tmp/go2rust translate --source upstream/go-uniseg --package . \
      --tests include --append-profile go1.26.3-linux-amd64-v1-heap-noinline \
      --postprocess none --out /tmp/uniseg-rust

The explicit no-inline heap profile runs the paired pinned Go compiler with
`-gcflags=all=-d=variablemakethreshold=0 -l`. Ordinary Go can expose capacity
16 for an escaping nine-byte result and nine when a caller can inline the
conversion into a nonescaping context. In this narrower profile, the direct
single-return `[]byte(string([]rune))` shape always escapes the callee, so
Rust uses pinned no-scan size classes and zero spare bytes. The default
heap profile and its ordinary output are unchanged. This is not generic Go
escape or capacity parity. The original example
runs its actual body, captures native stdout and checks the original Output
comment after Go-compatible whitespace trimming. Only ordered same-package
examples and a bounded direct fmt.Printf subset are admitted. Private
nested rune test tables support proved read-only observations; their
aliases cannot escape or be mutated.

    bash scripts/verify/verify-uniseg-tests.sh
    bash scripts/verify/verify-uniseg-production.sh
    bash scripts/verify/verify-example-rune-tests.sh

The original-tests verifier hashes all untouched inputs, checks repeat
generation and both native profiles, observes all 622 original conformance
rows, and detects a broken example output and a broken CRLF transition.
The independent production oracle compares 7,517 exact Go/Rust output
lines per profile over the original corpus and 526 extra malformed, long
or capacity cases. It checks nils, start/end byte positions, Reset, counts,
separate immutable text and byte snapshots, retained rune aliases, and
spare byte capacity. Its wrong-capacity and CRLF transition controls both
fail as intended.
