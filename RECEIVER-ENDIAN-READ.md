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

Before publication, run the typed proof (exactly three sites in the
original pgx/pgio read.go), `verify-receiver-endian-window.sh OLD NEW`,
`verify-endian.sh NEW`, and all unchanged pgx production and 23 original
tests through `verify-jackc-pgx-store.sh`. The checked-in pgx Rust snapshot
must come from exact candidate emission: only its `read.rs` is expected to
change from the paired base. Do not relax tracked output comparisons.

Then run the existing `benchmarks/pgio-reads/run.py` unchanged, using
Go 1.26.3, Rust 1.93.1 and the same pinned CPU and counterbalanced cases for
OLD/NEW. Preserve separate successful/truncated receipts, allocation and
timing passes, and raw per-round checksums. The prior merged 128-word
comparison was ~1.09 microseconds Go vs ~4.09 microseconds generated Rust;
there is no new measurement or speedup claim in this prototype.
