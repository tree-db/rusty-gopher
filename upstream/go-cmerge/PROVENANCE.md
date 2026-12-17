# Go 1.26.3 source for the coverage merger replay

This archive contains the unchanged files from the stock Go 1.26.3 source tree
in their original relative paths. The selected package is
[internal/coverage/cmerge](https://github.com/golang/go/tree/go1.26.3/src/internal/coverage/cmerge).
Its real dependency is [internal/coverage](https://github.com/golang/go/tree/go1.26.3/src/internal/coverage).
The parent test archives are not part of this translation. See LICENSE,
PATENTS, and SHA256SUMS in this directory.

The files are archived under testdata so the compiler's Go module does not
build standard-library internals as ordinary module packages. The translator
and verifier read the installed, pinned GOROOT; the verifier checks both GOROOT
and these archived source files against the same hashes.
