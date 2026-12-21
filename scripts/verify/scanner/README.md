# Typed Scanner qualification

Build the Rusty Gopher CLI and use Go 1.26.3 linux/amd64, Rust 1.93.1 and
Cargo 1.93.1 on the build PATH. Run:

```sh
go build -o /tmp/rusty-gopher .
python3 -I scripts/verify/scanner/verify.py /tmp/rusty-gopher /tmp/rg-scanner-proof-new
```

The complete stock Go src/bufio/example_test.go is copied untouched from the
installed Go toolchain, checked by SHA-256 and Git blob, and typechecked
before the explicit example-root filter. The replay selects only
ExampleScanner_Bytes; neither the omitted stock roots nor the full bufio
package count. The bytes/control command is independent and checks raw
non-UTF-8, aliased Buffer and Bytes, the copied Text value, CRLF and empty EOF
tokens, actual 4096/65536 limits, and direct stock ScanBytes. Both run via the
same CLI and become native executable code that does not need Go. Runtime
controls separately exercise partial-with-error, impossible read sizes, 101
empty reads, and Buffer/Split after Scan. Custom split function use is a
Go-valid atomic refusal, not a Go syntax or loader error.

Scanner state transitions and the unchanged upstream Example are based on the
[Go 1.26.3 standard library](https://github.com/golang/go/tree/go1.26.3/src/bufio),
copyright the Go Authors, under the
[Go BSD license](https://github.com/golang/go/blob/go1.26.3/LICENSE).

## Native ScanWords and the original word counter

```sh
python3 -I scripts/verify/scanner/verify-words.py /tmp/rusty-gopher /tmp/rg-scanner-words-new
```

This separately replays the untouched stock `ExampleScanner_words`, including
the original exact stderr statement, plus the previously supported
`ExampleScanner_Bytes` as a control. In both Go-free Rust profiles a successful
in-memory reader exercises the same words and byte-slice capacities as Go with
12 small initial buffers, all Unicode whitespace classes, ordinary codepoints
which must not split a word, and the shared token view vs copied text.
It adds one original output-example result, not full bufio package coverage.
