# Receiver-field endian read prototype

A direct, typed stock `binary.{Big,Little}Endian.Uint{16,32,64}` on
`r.buffer[r.offset:]` can read through one record borrow and one byte-window
borrow. Both fields must be direct respectively `[]byte` and `int` fields
of the same ordinary noncaptured pointer-method receiver. No projected
offset, third bound, other receiver, function value, capture, or audit
mode enters this path. The previous Go-slice adapter remains available
unchanged, including `--stdlib-calls`.

The receiver nil check still happens before reading the fields. The signed
offset conversion and visible-length bound precede the independent endian
width check. The actual bytes reflect the backing at the call, including
writes through a previously shared header. The original cursor update,
failure handling, nested adapter ABI, and original source are unchanged.

Actual differential evidence for the immediate predecessor and this exact
implementation is at [benchmarks/pgio-reads/receiver-borrow](../../benchmarks/pgio-reads/receiver-borrow/README.md).
The normal full regression commands, including the broader store/order
oracle, remain available for a runner with a fully warmed toolchain.
