# Stock Go Hex semantic unit replay

The existing stock Hex production translation acceptance stays unchanged. All twelve
original Go 1.26.3 semantic unit roots in the unchanged
`encoding/hex/hex_test.go` are selected. The qualification runs each
original in Go and in Go-free Rust debug and release:

| Areas | Native unit roots |
|---|---|
| Encode byte slices, append to an existing destination and encode directly to a string | `TestEncode`, `TestEncodeToString` |
| Decode strings and byte slices, preserve partial results and exact invalid-byte/length errors | `TestDecode`, `TestDecodeString`, `TestDecodeErr`, `TestDecodeStringErr` |
| Stream repeated input through the actual encoder and decoder with 7-byte copy windows | `TestEncoderDecoder` |
| Read streamed input and replace the odd-length error with the standard unexpected-EOF sentinel | `TestDecoderErr` |
| Close an output dumper early or twice, including a write after close | `TestDumper_earlyclose`, `TestDumper_doubleclose` |
| Exact bytes of the known 40-byte input as a multiline hexadecimal dump | `TestDump` |
| Close flushes every last partial line across all 39 input chunk sizes | `TestDumper` |

Run `./scripts/verify/verify-stock-hex-units.sh` with pinned Go 1.26.3 and Rust 1.93.1.
An optional argument is the exact compiler binary to replay.
Set `HEX_UNITS_ARCHIVE` to a new directory to retain the entire generated
Cargo source tree. The verifier checks all 12 original units in Go, hashes
the source and Rust mapping, regenerates byte-identically, checks the exact
selected unit IDs without unit omissions, runs both native profiles with no Go on PATH, and proves an
incorrect byte fixture is detected and a mutated encoder fails both newly
admitted original encoding tests, plus a copy-window mutant that the unchanged
stream test notices. Separate boundary checks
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
`./scripts/verify/verify-test-private-byte-contents.sh` checks the exact raw diagnostic
and nine independent refusal controls.

`TestDumper` reads an addressable zero-value `bytes.Buffer` after a
writer created from that same object has appended and flushed. Direct
native reads use the existing live-view buffer under the pinned heap
profile, not a copy or a rewritten Go test. This admission is limited to
an immediate typed `bytes.Equal` argument or a plain `%s` or `%v` on
the exact test handle with checked other operands. Numeric `%v` of
the live byte window can also sit beside direct non-pointer local field
reads in those other operands, as in the original stream diagnostic. It does not admit storing or
returning an implicit view, mutating or reslicing it, observing capacity,
passing it to another helper, shadowed test handles, test closures, or
production value receivers. The original native test fails against a
mutant that omits the final flush. The dedicated
`./scripts/verify/verify-test-local-buffer-contents.sh` checks live writer state, exact
raw and decimal byte-list diagnostic output, argument effects, and atomic refusal outside the immediate-use scope.

`TestDecode` also extends an immutable byte-row fixture with one
uppercase record. The compiler allows appending one to sixteen constant
records to a proven dense private test-table literal, only if the fresh
result is used directly by fresh-variable ranges in the same function.
A dense literal must grow its outer backing, and the checked ranges never
observe the resulting capacity. Nested byte headers keep their same
read-only data, and a direct builtin string conversion snapshots the
original bytes without Unicode reinterpretation. Aliasing, reslicing,
observing the new capacity, mutating bytes, dynamic appended records,
captured headers and shadowed operations remain outside this subset.
The verifier corrupts only the appended uppercase record and the
unchanged `TestDecode` catches it.
`./scripts/verify/verify-test-extended-byte-fixture.sh` checks both native profiles
against Go on 17 raw rows and checks ten atomic refusals.

The streamed encoder/decoder test reads a frozen byte fixture through
the already-existing typed `bytes.Repeat` adapter. It reads the contents
without mutating or retaining the input, and produces separate fresh
output. The test's two one-field embedded-interface records really mask
the optional `WriterTo` and `ReaderFrom` methods. We lower exactly that
operation, not any structurally similar aggregate or arbitrary Go
interface dispatch. The ordinary `io.CopyBuffer` path also supports
concrete endpoints with no optional methods or a closed direct
constructor returning such a concrete pointer. A locally stored
projection must be a fresh declaration used only at its corresponding
CopyBuffer operands. Rebinding, escape, opaque unprojected interfaces,
and the special `*io.LimitedReader` nil-buffer rule remain outside the
subset. The supplied window's backing, length, and capacity are retained
across reads and writes. The adapter keeps Go's write-error precedence,
short/invalid write handling, partial count, and exact EOF identity;
it does not swallow a different error merely because its text is EOF.
`./scripts/verify/verify-copybuffer.sh <compiler>` compares 63 independent Go and Rust
records for each native profile, checks empty-buffer panic and nine
refusals, and exercises both optional methods genuinely masked by a
wrapper. Its reference is pinned Go 1.26.3 `io/io.go`.

The separate external examples file is not part of this internal unit
replay. [The existing examples replay](STOCK-HEX-EXAMPLES-REPLAY.md)
covers five unchanged stdout examples; it still does not include
`ExampleDumper`. Both selections exclude benchmarks. This does not
claim the complete combined original test suite, throughput parity, or
allocation parity.

See [the committed generated crates and qualification receipts](../../oracle/stock-hex/UNIT-EVIDENCE.md).
