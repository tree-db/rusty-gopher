# Stock binary.ExampleWrite

The complete unchanged Go 1.26.3 `encoding/binary/example_test.go` is
the source for one selected root, `ExampleWrite`. The root writes a
float64 holding π into a concrete byte buffer using the little-endian order,
checks the returned error, then prints the buffer. Its expected eight wire
bytes are `18 2d 44 54 fb 21 09 40`. Passing this root is not stock
encoding/binary production emission or complete original-suite coverage.

A typed call to `encoding/binary.Write` may lower when its sink is a local
pointer initialized by `dst := new(bytes.Buffer)` and never rebound or
address-taken, its order is the stock BigEndian or LittleEndian variable, and
its value is an exact builtin int8/16/32/64, uint8/16/32/64, float32 or
float64. Evaluate the payload once and pass its fixed-width bytes to the
actual buffer write operation; preserve the returned error. In particular
this is not support for general io.Writer, arbitrary byte order, slices,
structs, named numeric types, machine-sized int or reflection. Captured
Examples can now use `% x` on a plain byte slice with the existing renderer.
The append profile is required to use the live result of `Buffer.Bytes`.

On pinned Linux/amd64 Go 1.26.3 and Rust 1.93.1:

```sh
python3 -IB scripts/verify/binary-write/verify.py /path/to/go2rust fresh-evidence-dir
```

The runner checks the canonical and isolated Go root against Go-free debug
and release Rust. A separate expected-output mutation must fail the named
root in both Go and Rust. An ordinary translated function accepts runtime
float inputs and appends all ten widths/types to an aliased nonempty buffer
using both endiannesses. The 14 raw byte traces include signed zeros,
subnormals, infinities, distinct NaN payloads, and an observable write made
while evaluating the payload. Refusals cover dynamic interfaces, rebound
destination, native endian, machine-sized int, and spaced hex applied to a
string. None of the extra controls are counted as upstream unit roots.
