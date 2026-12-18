# Stock Go Hex semantic unit replay

The existing stock Hex production translation acceptance stays unchanged. Ten of
the original 12 Go 1.26.3 semantic unit roots from
`encoding/hex/hex_test.go` are selected. All ten selected roots pass
unchanged in Go-free Rust debug and release:

| Areas | Native unit roots |
|---|---|
| Encode byte slices, append to an existing destination and encode directly to a string | `TestEncode`, `TestEncodeToString` |
| Decode strings, preserve partial results and exact invalid-byte/length errors | `TestDecodeString`, `TestDecodeErr`, `TestDecodeStringErr` |
| Read streamed input and replace the odd-length error with the standard unexpected-EOF sentinel | `TestDecoderErr` |
| Close an output dumper early or twice, including a write after close | `TestDumper_earlyclose`, `TestDumper_doubleclose` |
| Exact bytes of the known 40-byte input as a multiline hexadecimal dump | `TestDump` |
| Close flushes every last partial line across all 39 input chunk sizes | `TestDumper` |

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

`TestDump` also uses the checked contents-only proof for fresh dynamic
`[]byte(s)` locals in a real Go test. The linked Rust output does not try
to imitate Go's unknown stack or heap capacity. Only direct typed
`bytes.Equal`, builtin length, and literal plain-%s diagnostics through
the current testing handle may observe those bytes. Rebinding, retaining,
mutation, aliasing, captures, reslicing and observing capacity remain
unqualified. Where the exact native `bytes.Equal` already reads that
fresh local, its other direct frozen literal operand can also remain
a read-only fixture. It does not change fixture-only calls or dynamically
projected benchmark fixtures.
The original `TestDump` fails against a negative output mutant.
`./verify-test-private-byte-contents.sh` checks the exact raw diagnostic
and nine independent refusal controls.

`TestDumper` reads an addressable zero-value `bytes.Buffer` after a
writer created from that same object has appended and flushed. Direct
native reads use the existing live-view buffer under the pinned heap
profile, not a copy or a rewritten Go test. This admission is limited to
an immediate typed `bytes.Equal` argument or a plain `%s` on the exact
test handle with simple other operands. It does not admit storing or
returning an implicit view, mutating or reslicing it, observing capacity,
passing it to another helper, shadowed test handles, test closures, or
production value receivers. The original native test fails against a
mutant that omits the final flush. The dedicated
`./verify-test-local-buffer-contents.sh` checks live writer state, exact
raw diagnostic output, and atomic refusal outside the immediate-use scope.

This is deliberately **not the full Hex suite**. `TestDecode` and
`TestEncoderDecoder` are explicitly omitted. Remaining blockers include
appending to the outer fixture, embedded interfaces and `io.CopyBuffer`.
The separate external examples file
is not part of this unit replay; [the existing examples
replay](STOCK-HEX-EXAMPLES-REPLAY.md) covers five unchanged stdout examples.
Both replays exclude benchmarks. No throughput, allocation parity, or
expanded production API support is claimed.
