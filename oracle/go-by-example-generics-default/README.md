# Move the existing Generics lesson into default

The unchanged Go by Example `generics.go` at `0383d41e` now passes
without any heap append flags in actual Go 1.26.3 and Go-free Rust
1.93.1 debug/release on Linux amd64-v1. All three print exactly:

    index of zoo: 2
    list: [10 13 23]

This is one default-profile qualification of an already-qualified
explicit-heap lesson, **not a new unique lesson**. The default
collector accepts the typed, print-only list and preserves empty,
shallow-copy and shared-link output; it does not promise observable
capacity, other consumers or general generic-list support. An
independent positive and seven default consumer refusals exercise
that boundary. Output parity assumes writable streams.

The unchanged heap-profile original and two heap witnesses pass both
Rust builds again. The old and new generated heap crates compare
byte-for-byte; the 1,025-element growth case still shows capacity
1,280, and the 65,536-link destruction test runs at a 512 KiB stack
limit. Six existing heap-scope refusals are also rechecked. The old
compiler still refuses the original in default mode.

The independent Range over Iterators replay still passes, and all
three lazy positive trees and six refusal diagnostics match their
canonical prior proof. Full Rust for both Generics profiles and their
positive controls, test inputs, raw outputs and hashes are included.
This result was produced by the exact compiler identified here, not
by transcribing expected outputs.
