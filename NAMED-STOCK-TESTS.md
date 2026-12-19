# Original stock Go named-file unit tests

`go2rust translate --stock-stdlib --package ./mime/quotedprintable
--source "$GOROOT/src" --tests named-unit --test-file writer_test.go
--omit-unit-root TestRoundTrip --append-profile go1.26.3-linux-amd64-v1-heap
--postprocess none --out NEW` is an explicit **named-file** test build,
not a filtered execution of the package's ordinary Go test binary.
The source and files are not rewritten. The Go reference is:

```sh
cd "$GOROOT/src/mime/quotedprintable"
go test -gcflags=all=-d=variablemakethreshold=0 -run '^TestWriter(Binary)?$' \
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

`verify-named-stock-mime-writers.sh COMPILER NEW_OUTPUT` checks exact
original Go files, the two original Go and Go-free Rust debug/release
roots, file and test selection receipts, deterministic source emission,
and atomic refusals. Full Go named-file replay also passes
`TestRoundTrip`. Rust still refuses that root because its reader callback
owns a nested bufio reader; run the supported subset only with the
explicit omission. This does not count the whole MIME test suite.
