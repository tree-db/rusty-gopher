# Direct typed ranges over slices.Backward

Source-only proof plan. No build is claimed by this document.

This is an audited builtin mapping for a **direct** standard range RHS
over a builtin int or string slice. Evaluate and retain the Go slice header
exactly once. Reuse the existing single-value Go slice read at each original
descending index, with no backing borrow held across the body. Body control
flow and per-iteration locals use the ordinary emitter. It does not support
a saved/returned iterator, unrecognized element shape, address-taken loop
bindings, or range assignment. It does not change the stock slices package
coverage denominator or implement the rest of its public API.

The Go 1.26.3 linux/amd64 standard source and Go iter.Seq2 declaration are
pinned. The ordered range path requires proved standard package provenance
and exact go/types generic instances. Existing grouped builtins, possible
trap ordering and dynamic byte-capacity checks remain active. Standard calls
are recorded at accepted sites only with the existing `--stdlib-calls`
option. This adds one symbol to that optional ledger's audited catalog.

`oracle/slices-backward-range/qualify.sh /path/to/exact/go2rust` checks the
actual CLI, unchanged local source-to-output mapping, deterministic output,
two fixture tests with exact Go-free Rust test names, six atomic refusals,
and 8,192 seeded differential inputs per Rust profile. A separate Rust copy
replacing the header with an element snapshot must fail the alias witness.

An unchanged **standalone upstream command** is
[shijuvar/gokit examples/slices/backward.go](https://github.com/shijuvar/gokit/blob/4b42b4aafae5296c482a804506204ccecedafe29/examples/slices/backward.go).
Its Go program has its own main and only two standard imports. The other
files in that example directory are independent runnable commands with
their own main functions, not parts of this command. Run
`qualify-standalone.sh /path/to/exact/go2rust /path/to/pinned/gokit` to compare
the exact original stdout to both native Rust profiles. There is no added
entry file or altered Go command source in this control. It is a real
upstream runnable example, not a separate production library or an original
unit-test pass.

The real [Codeforces 429/a](https://github.com/EndlessCheng/codeforces-go/blob/4985d12868461d0a26dfd61d60a4920e52611a83/leetcode/weekly/429/a/a.go)
algorithm is independently a dependent consumer and does not have
`func main` (deferred to the original LeetCode test harness). Native
normal binary translation therefore still requires an explicit entry
driver, kept separate from unchanged source. Do not count it as standalone
production coverage. `go-original-codeforces.sh` is an original Go-only
runner needing its existing warm dependencies; it is not a native test
claim. The older exact binary refused the unchanged standalone-example
source and Codeforces production source at slices.Backward generic
function-value lowering, before publishing any crate.
