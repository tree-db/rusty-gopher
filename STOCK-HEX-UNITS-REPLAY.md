# Stock Go Hex semantic unit replay

The existing stock Hex production translation remains unchanged. The new unit
replay runs eight unmodified Go 1.26.3 units from the original
`encoding/hex/hex_test.go` in Go-free Rust debug and release:

| Areas | Native unit roots |
|---|---|
| Encode byte slices, append to an existing destination and encode directly to a string | `TestEncode`, `TestEncodeToString` |
| Decode strings, preserve partial results and exact invalid-byte/length errors | `TestDecodeString`, `TestDecodeErr`, `TestDecodeStringErr` |
| Read streamed input and replace the odd-length error with the standard unexpected-EOF sentinel | `TestDecoderErr` |
| Close an output dumper early or twice, including a write after close | `TestDumper_earlyclose`, `TestDumper_doubleclose` |

Run `./verify-stock-hex-units.sh` with pinned Go 1.26.3 and Rust 1.93.1.
An optional argument is the exact compiler binary to replay.
Set `HEX_UNITS_ARCHIVE` to a new directory to retain the entire generated
Cargo source tree. The verifier checks all 12 original units in Go, hashes
the source and Rust mapping, regenerates byte-identically, checks the exact
omitted unit IDs, runs both native profiles with no Go on PATH, and proves an
incorrect byte fixture is detected and a mutated encoder fails both newly
admitted original encoding tests. Separate boundary checks
prove ten Go-valid mutable/escaping/unproved tables are refused before
output; seven quote/byte diagnostic lines agree with Go, including invalid
UTF-8, and copied error values retain sentinel identity even when a local
shadows a package error. Two independent native-Go observers establish an
effect happens before a division trap; the compiler refuses both mixed
operand shapes before output in newly admitted fixture graphs.

The new compiler subset is test-only: private record tables can carry
constant byte-slice literals (or nil) and builtin scalar fields when fresh rows
supply read-only uses. Bytes may flow into a direct, statically typed ordinary
function only when every use of that formal is a fresh range, a builtin
`len`/`cap` read, or a recursively proved ordinary forwarded formal. The type
and selected body must match, including when the callee is imported. Another
formal can mutate a separate destination; passing the fixture to that formal
still rejects. Direct writes, header aliases, escapes, closures, reslices,
and unproved calls remain refused. A real native caller also checks distinct
output mutation and byte, nil, and empty fixture inputs across two helpers.
An exact `bytes.Equal` and checked diagnostics retain their existing read paths. A
value read of the already-qualified error field may initialize a fresh builtin error variable; rebinding it
doesn't change the fixture. Go test `%#v` for a builtin string uses the
same quote implementation as `%q`, not arbitrary `GoString` dispatch.

This is deliberately **not the full Hex suite**. `TestDecode`, `TestEncoderDecoder`,
`TestDumper`, and `TestDump` are explicitly omitted. The blockers are
appending to the outer fixture, embedded
interfaces and `io.CopyBuffer`, a `bytes.Buffer.Bytes` receiver that does
not meet the existing profile proof, and an unmodelled dynamic string
conversion in the slice-growth graph. The separate external examples file
is not part of this unit replay; [the existing examples
replay](STOCK-HEX-EXAMPLES-REPLAY.md) covers five unchanged stdout examples.
Both replays exclude benchmarks. No throughput, allocation parity, or
expanded production API support is claimed.
