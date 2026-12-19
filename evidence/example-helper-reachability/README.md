# Original Ring Len example and private-helper reachability

Local exact compiler source `57b2c9fad76a2fea854b60559e73c22ab56be3ca`
(tree `7ce77a30943e6cdf931c896dca46bddf12863f55`), compiler SHA-256
`aaa12ac48a6ba7803ef2cc7a7a3ba9605f152219cb94f12d30a2cf281404b6eb`.
Includes the independently qualified original Ring production callback
change. No stock Go source was edited.

Run `./verify-example-helper-reachability.sh COMPILER NEW_EVIDENCE`.
The original Go 1.26.3 `ExampleRing_Len` passes in native Go and in
generated Go-free Rust 1.93.1 debug and release. The original stdout
expectation is unchanged. The deterministic Rust crate keeps three file
counterparts, selects only this example, and omits the other 14 test or
example roots by explicit selection. Its separate helper ledger lists
the four unreachable private test helpers `dump`, `verify`, `makeN`,
and `sumN`. This establishes one selected original Ring example, not
the full original suite.

The retainedness fixture keeps a transitive helper chain, a test-file
method and global, an exported test-file utility and its private
dependency, and omits a disconnected private cycle. Go and both Rust
profiles run the retained example. When a selected root actually calls
an unsupported helper, the exact body remains and refuses atomically.
An unexecuted unit body still has to typecheck in Go; the
invalid omitted-unit control fails at the initial Go build. The Go
initializer controls observe both a local test initializer and an
imported package initializer; both remain visible to the compiler's
previous profile checks instead of disappearing. The existing
`--tests unit-examples` scope still refuses the same unsupported helper.
