# Native units with init-free benchmark-only imports

A Go package imported by an excluded benchmark still initializes in the
ordinary Go test binary. `--tests unit-examples` must not skip an import
merely because no remaining expression calls it.

This bounded admission applies when all actual uses of the exact typed,
named per-file import are in omitted benchmark bodies or an already
certified private benchmark helper. It does not include retained unit,
fuzz or example references, declarations, dot or blank imports. The
original Go graph is loaded and type-checked before anything is omitted.

The compiler checks each Go-selected active source of the ordinary external
dependency. It requires an import-free Go leaf with no package variables,
explicit init, unresolved body, foreign or embedded inputs, or special
toolchain directives. The exact Go 1.26.3 archive must identify that
package and contain no compiled initialization task. A remapped graph,
unexpected Go flags/source overlay, and unknown or transitive init cause
refusal before output. The test manifest records the omitted bindings,
toolchain, and active source SHA-256 values. It does not promise general
module resolution or init compatibility.

## Original upstream proof

`./verify-original-benchmark-imports.sh` uses Go 1.26.3 and Rust 1.93.1
on Linux amd64 v1. It verifies complete selected upstream package source:

- [agnivade/levenshtein v1.2.0](upstream/levenshtein-v120/SOURCE.md):
  both original unit roots pass in Go and natively in Go-free Rust debug
  and release. Both original benchmark roots are explicitly excluded.
  The comparator packages are the exact original required Go source.
- [eaxis/levenshtein 6175ac1](upstream/levenshtein-eaxis-6175ac1/SOURCE.md):
  the two original units and two fuzz seed roots pass in Go. Two
  comparator dependencies have the same source as above, but its third
  comparator imports a standard package. The native compiler does not
  prove transitive initialization and refuses the unchanged package.

The upstream Go files and module inputs are archived verbatim. The test
script builds a temporary copy and appends ordinary offline `replace`
directives to **that temporary go.mod only**, placing original benchmark
dependencies outside the selected module. No original `.go` source is
filtered, rewritten, or exempted from type checking. Package-local vendor
policy is unchanged. The archived modern vendor wiring is itself also
tested in Go.

`./verify-benchmark-only-imports.sh` adds independent controls: direct,
variable and transitive init actually run or fail in Go, including an
init selected by a build tag; the native compiler refuses these graphs
and cases with retained references, overlay, dot and blank imports.
