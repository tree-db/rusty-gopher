# A scalar read from an ordinary Go byte reader

Go 1.26.3's unchanged `encoding/binary.ExampleRead` decodes eight
little-endian bytes into a float64 and prints π. The runner selects this
one root from the complete upstream example file at revision
`2dc996f71b0ebafb77e64433e58333e049488a3c`. This is adapter-backed
selected-root coverage: neither ordinary encoding/binary production
emission nor a complete original suite.

The compiler admits a direct stock `binary.Read` with a `bytes.NewReader`
constructor (or an unrebound, non-address-taken local initialized by it),
the stock BigEndian or LittleEndian variable, and the address of a
supported local integer or float64. Widths for integers are explicitly
8, 16, 32 or 64 bits; float32 is not in the current addressable scalar
slot ABI. Reflection, arbitrary Readers, structs, machine-sized int and
dynamic byte orders remain outside this adapter.

ReadFull on the original shared cursor supplies Go's exact distinction
between zero-byte EOF and partial UnexpectedEOF. A partial read advances
the cursor but must never assign even some of the decoded value. Only
successful reads replace the local through its live slot. One-argument
captured `fmt.Print(float64)` uses the Go-compatible shortest renderer
without appending a newline; this does not widen production `fmt.Print`.

On pinned Linux/amd64 Go 1.26.3 and Rust 1.93.1:

```sh
python3 -IB scripts/verify/binary-read/verify.py /path/to/go2rust fresh-evidence-dir
```

The canonical and isolated original Go root and its Go-free debug/release
counterparts must pass. Independent input drives a translated ordinary
function through both endians, every prefix of an offset input containing
a float64, a uint16 and a trailing byte, plus each byte-length prefix for all eight
integer types. The 230 raw rows bind destination bits, sentinel bytes,
Go error identity and what a reader alias sees next. A second capture
checks signed zero, subnormal, NaN and infinities. An intentionally wrong
π output must fail the exact named root in Go and Rust debug; five
Go-valid unsupported forms must leave no output. None of these controls is
another original.
