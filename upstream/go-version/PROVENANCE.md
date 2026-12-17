# Original Go version sources

These files are unchanged from Go 1.26.3:
[version.go](https://go.googlesource.com/go/+/refs/tags/go1.26.3/src/go/version/version.go)
and
[version_test.go](https://go.googlesource.com/go/+/refs/tags/go1.26.3/src/go/version/version_test.go).
The production dependency is already archived as
[internal/gover/gover.go](../go-gover/gover.go). The compiler reads the actual
standard-library package graph (not these archive copies) when run with
the selected Go toolchain's GOROOT.
