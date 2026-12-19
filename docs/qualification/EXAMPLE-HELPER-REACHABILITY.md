# Retained helper graph for selected stdout examples

The complete original Go test build is still loaded and typechecked before
root selection. In `--tests examples` only, unreferenced ordinary private
nongeneric functions in the selected package's test files may be omitted
along with the unselected Go roots. All retained noncandidate declarations
seed a typed declaration graph. The compiler follows function-object
references whether they occur in a directly called expression, a closure,
an initializer, or as a function value, and preserves transitive
dependencies and cycles whenever any retained declaration reaches them.

This does not prune imports, methods, variable or type declarations,
initialization code, exported functions, compiler-directed functions, or
functions in ordinary source files. The pruning step is disabled if the
selected compilation graph has an assembly, CGo, or native object input.
The existing linker-directive and retained-reference checks still apply
before declarations or typed facts are removed. The
`omitted_example_helpers` ledger in `go2rust-test-selection.json` identifies
the exact omissions independently of selected/omitted test roots. Other
test modes are unchanged.

Run `./scripts/verify/verify-example-helper-reachability.sh COMPILER NEW_EVIDENCE` in
the pinned Go/Rust environment. It checks transitive retention, preserved
methods/globals/exported declarations, unreachable helpers and cycles,
an intentionally retained unsupported helper, local and imported
initializers, a Go type error in an omitted root, and unchanged
`--tests unit-examples` scope. It also attempts the original, unmodified
`container/ring` `ExampleRing_Len` with deterministic replay and native
Rust debug/release. This does not extend coverage to other Ring tests
or alter the Go sources that get typechecked.
