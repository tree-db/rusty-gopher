# Original stock Go named-file unit tests

`go2rust translate --stock-stdlib --package ./mime/quotedprintable
--source "$GOROOT/src" --tests named-unit --test-file writer_test.go
--append-profile go1.26.3-linux-amd64-v1-heap
--postprocess none --out NEW` is an explicit **named-file** test build,
not a filtered execution of the package's ordinary Go test binary.
The source and files are not rewritten. The Go reference is:

```sh
cd "$GOROOT/src/mime/quotedprintable"
go test -gcflags=all=-d=variablemakethreshold=0 \
    reader.go writer.go writer_test.go
```

The CLI verifies that named inputs are the canonical stock production files
and exact requested active same-package test files, lets Go build and
validate those files together, and keeps the Go package identity
`command-line-arguments`. The named build receipt records each selected
and excluded original path with its SHA256. The separate root selection
receipt records excluded benchmark workloads and any explicitly omitted
unit. The ordinary `unit`, `include`, and `unit-examples` policies are not
changed.

The stock writer takes a fresh dynamic byte slice and reads or forwards
only its visible bytes. The named-test capacity proof checks the typed
concrete call and transitive argument dataflow. A two-index slice's upper
bound may be a fresh, unchanged range index on the same unrebound
header. The ordinary lower-bound check still applies; mutation, escape,
capacity access, three-index slices, and other unproved bounds fail
closed. No new runtime data movement or I/O behavior is supplied by that
proof.

Exact stock `io.ReadAll` can dispatch synchronously to an ordinary
non-generic same-package concrete pointer `Read([]byte) (int, error)`
with a private direct `*bufio.Reader` field in this pinned native-bufio
profile. It evaluates its argument once and copies only the pointer
value. The existing `io.ReadAll` loop controls live slice windows,
capacity, EOF identity, and returned count/error; it calls the directly
compiled Go method without holding a borrow over that call. Ordinary
stored/interface boxing still has the previous leaf fence. This is not
general support for stateful interface graphs.

`bash scripts/verify/verify-named-stock-mime-writers.sh COMPILER NEW_OUTPUT --all` checks
all three unchanged named-file roots (`TestRoundTrip`, `TestWriter`, and
`TestWriterBinary`) in native Go and Go-free Rust debug/release, exact
source and test selection, deterministic emission, five atomic refusal
controls, and the actual original test failing if the live ReadAll
destination is lost. The two-argument verifier retains the earlier
explicit two-root scope. `bash scripts/verify/verify-direct-buffered-readall.sh COMPILER
NEW_OUTPUT` checks the additional dynamic/identity cases. No whole MIME
package unit/example/benchmark suite claim is made.
