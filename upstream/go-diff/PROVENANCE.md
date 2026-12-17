# Original Go 1.26.3 sources

The files under `internal/` are byte-for-byte copies from the pinned Go
distribution. SHA256SUMS covers both production Go files, the original
`internal/diff` test, and all twelve original text fixtures. No txtar
test file is translated or claimed here.

To preserve the literal `internal/txtar` import, the verifier copies these
files into a small module named `internal` and builds with a temporary
stock-toolchain lookup root that omits only the two duplicate standard
package paths. It does not alter any source or the installed toolchain.

`generated/diff` contains every Rust counterpart, its standard-library
adapters, Cargo files, and the explicitly captured fixture bytes. It can
be built and tested without Go or the original source tree. Standalone
production `internal/diff` also builds without fixture support; native
filesystem behavior for `txtar.ParseFile` is not implemented here.

On the post-ASCII85-perf DAG base `a290e2ff3454e90ea27df2791424ab3df7c3c42e`,
fresh generation differs from the original qualified Diff snapshot only in
`generated/diff/src/ported/diff/diff.rs`: the two ordinary scalar stores
`T[i] = n + 1` and `L[i] = k + 1` borrow their local slice headers instead
of cloning them. The other two Rust counterparts, all original Go files,
fixtures and Rust runtime files are byte-identical.
