# Selected Go encoding/binary varint examples

This qualification uses the complete, byte-identical external
`encoding/binary/example_test.go` from Go 1.26.3, revision
`2dc996f71b0ebafb77e64433e58333e049488a3c`. Four of its ten Examples are
selected: `ExamplePutVarint`, `ExampleVarint`, `ExamplePutUvarint`, and
`ExampleUvarint`. Each runs against the canonical Go package and then again
in an isolated Go package. The generated test crate checks each original
stdout expectation in Go-free debug and release binaries.

These are **adapter-backed** calls. This does not translate the full
encoding/binary implementation or qualify its full test suite. The two
unsigned adapters predate this change. The two new signed calls implement
Go's unsigned sign-bit transform and delegate to the existing unsigned
implementation, which supplies the byte accesses and signed consumed count.
This does not add stream, append or reflection-based binary APIs.

On Linux/amd64 with Go 1.26.3 and Rust 1.93.1, run:

```sh
python3 -IB scripts/verify/binary-varint/verify.py /path/to/go2rust fresh-evidence-dir
```

The runner checks source hashes, selected roots, deterministic emission,
adapter metadata, and an atomic refusal for unsupported `binary.AppendVarint`.
Separate Go and Rust runtime probes exercise signed extrema, one- and two-byte
boundaries, offset slice writes with outside sentinels, trailing bytes,
incomplete and overflowing encodings, nil inputs and mutation before a
short-write panic. These 22 rows must match byte-for-byte; they are not counted
as upstream tests. In a separate copy, changing only the first signed output
expectation from 8101 to 8100 must fail the exact named Example in Go and
in a Go-free Rust debug test. Temporary build products are removed; small proof receipts
are retained. No fixed-27 denominator or benchmark sample changes.
