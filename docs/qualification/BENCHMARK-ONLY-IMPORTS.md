# Native units with init-free benchmark-only imports

A Go package imported by an excluded benchmark still initializes in the
ordinary Go test binary. `--tests unit-examples` must not skip an import
merely because no remaining expression calls it.

This bounded admission applies when all actual uses of the exact typed,
named per-file import are in omitted benchmark bodies or an already
certified private benchmark helper. It does not include retained unit,
fuzz or example references, declarations, dot or blank imports. The
original Go graph is loaded and type-checked before anything is omitted.

The compiler checks the ordinary external dependency's Go-selected files.
It still prohibits package variables, explicit init, unresolved bodies,
foreign or embedded inputs, and special toolchain directives. Named source
imports are allowed only to ordinary, import-free stock Go packages in the
already-present `testing` dependency closure. Both the outer package's exact
Go 1.26.3 archive and each approved stock leaf archive must identify their
package and contain no compiled initialization task. The source imports
must agree with the actual Go build graph. This does not follow arbitrary
transitive imports or lower those APIs. Remapped dependencies, unexpected
Go flags/overlays, and unproven initialization refuse before output. The test
manifest records the omitted bindings, toolchain, active source SHA-256
values, and any admitted stock paths.

## Original upstream proof

`./scripts/verify/verify-original-benchmark-imports.sh` uses Go 1.26.3 and Rust 1.93.1
on Linux amd64 v1. It verifies complete selected upstream package source:

- [agnivade/levenshtein v1.2.0](../../upstream/levenshtein-v120/SOURCE.md):
  both original unit roots pass in Go and natively in Go-free Rust debug
  and release. Both original benchmark roots are explicitly excluded.
  The comparator packages are the exact original required Go source.
- [eaxis/levenshtein 6175ac1](../../upstream/levenshtein-eaxis-6175ac1/SOURCE.md):
  both original unit roots pass in Go and natively in Go-free Rust debug and
  release. The third omitted comparator imports `unicode/utf8`, a certified
  stock leaf already in the Go test graph. Four benchmark roots and two fuzz
  roots are explicit omissions; the two unchanged fuzz seed roots pass in
  Go only.

The upstream Go files and module inputs are archived verbatim. The test
script builds a temporary copy and appends ordinary offline `replace`
directives to **that temporary go.mod only**, placing original benchmark
dependencies outside the selected module. No original `.go` source is
filtered, rewritten, or exempted from type checking. Package-local vendor
policy is unchanged. The archived modern vendor wiring is itself also
tested in Go.

`./scripts/verify/verify-benchmark-only-imports.sh` adds independent controls: direct,
variable and transitive init actually run or fail in Go, including an
init selected by a build tag; the native compiler refuses these graphs
and cases with retained references, overlay, dot and blank imports. Separate
controls exercise a named stock leaf, an active parent initializer, a blank
stock import, an import outside the testing closure, and a non-leaf import.
