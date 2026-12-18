Selected package: root package of
[agnivade/levenshtein v1.2.0](https://github.com/agnivade/levenshtein/tree/fac16fee5348a9e31bde6afdf8a00218dcc63941),
commit `fac16fee5348a9e31bde6afdf8a00218dcc63941`,
[tree f37948d](https://api.github.com/repos/agnivade/levenshtein/git/trees/f37948d236f095ea37cb0faedd8253430c9d2a6d).
All eight root file blobs are unchanged, including both original Go files and
the module metadata. The separate `fuzz` directory is outside the selected
package; its tree identity is recorded but it is not a translated or tested
package. The CI metadata is ancillary.

The copied `vendor` package files and licenses are unchanged from the exact
versions required by the original `go.mod`:
[arbovm/levenshtein 48b4e1c0](https://github.com/arbovm/levenshtein/tree/48b4e1c0c4d0b8b1864f1bd2cd31bb20147e4636)
and [dgryski/trifles/leven f50d829f](https://github.com/dgryski/trifles/tree/f50d829f2e54417d76be10419d2265af02a341c4/leven).
Only these root-package dependency files are present, not the dependencies'
tests or other packages. `vendor/modules.txt` is local Go vendor wiring.

The full original selected package is tested on Go. The separate
[benchmark-only import replay](../../BENCHMARK-ONLY-IMPORTS.md) runs both
original unit roots in native Rust with a temporary offline module replacement
appendix. The archived Go files and original go.mod remain unchanged.
