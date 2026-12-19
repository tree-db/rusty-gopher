# Mixed internal and external Go tests

A selected library can now translate its original same-package tests
together with its separately compiled `package name_test` tests. A helper
file such as `export_test.go` can expose an otherwise private Go constant
or another supported value to the external test without exporting it
from an ordinary Rust build.

The loader validates `go list -deps -export -json -test` before
type-checking the loaded Go source:

1. The ordinary package supplies the production file list and the production
   import graph. These edges, not the augmented Go type checker's imports,
   determine which Rust dependency modules are compiled without tests.
2. The selected augmented package must have precisely the ordinary files
   followed by its internal test files, with the same origin and package name.
   The exact import list can repeat a path used by both file sets.
3. The external package must contain exactly the original external test files.
   If it imports the library, Go must remap just that edge to the checked
   augmented package. External tests receive a distinct Rust module.
4. A transitive dependency Go had to rebuild for the test cannot be
   substituted with its ordinary variant. Such edges, arbitrary import
   remaps, and the generated Go test launcher are not translated. Rebuilt
   variants seen only under that launcher are ignored.

Run [`bash scripts/verify/verify-mixed-test-graph.sh`](../../scripts/verify/verify-mixed-test-graph.sh) with
Go 1.26.3 Linux/amd64 v1 and Rust 1.93.1. Its complete fixture checks both
Go test scopes and both native Rust profiles, deterministic source mapping,
the ordinary API, and a Go-valid graph with an external helper that has
to be rebuilt. Compiler errors injected into the test files and three
test-only dependency modules cannot affect a normal Rust build.

The verifier also checks all three original files in Go 1.26.3
`unicode/utf16` against pinned hashes and replays its nine native Go tests.
Its `export_test.go` aliases five constants for the external tests. The
real source-reachable graph contains exactly the supported two test variants;
`encoding/json`, `internal/fuzz` and `testing/internal/testdeps` are rebuilt
only beneath the synthetic launcher. Rusty Gopher now gets through Go type
checking of all three unchanged files, but full Rust generation still
stops at the unsupported `internal/testenv` import. Dot imports and the
allocation-counting test are not claimed; this is a graph/result isolation
milestone, not a claim of translated `unicode/utf16` tests.
