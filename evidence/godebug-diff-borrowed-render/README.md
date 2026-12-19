# Borrowed Diff rendering buffers

Both unmodified godebug/diff original test roots pass in Go-free Rust debug and release. The benchmark drivers verify complete raw results on 24 input pairs per native profile before timing. The raw Fprintf snapshot fixture, seven refusals, and a mixed Buffer.Bytes graph also pass. The mixed graph generates byte-identical Rust with both compilers.

Same pinned CPU 7, stock Go 1.26.3 and Rust 1.93.1, 432 samples. Go / old Rust / new Rust medians per call:

- Near-input Diff: 19.63 / 15.91 / 9.60 µs, 12/12 paired Rust wins; allocation events 85.02 / 294.75 / 35.75.
- Multiline Diff: 143.18 / 198.71 / 169.40 µs, 9/12 Rust wins; allocation events 265.37 / 817.51 / 248.20.
- Unrelated Diff: 79.37 / 82.14 / 84.75 µs, mixed rounds despite fewer allocation events. Identical input was unchanged within measured noise. DiffChunks is outside the changed formatting path; near-chunks control shifted 4.92 / 2.51 / 2.60 µs, +6% paired, with allocations unchanged.

See the [benchmark drivers](../../benchmarks/godebug-diff/README.md) for complete reproduction. Raw input/output bytes are saved as base64 data, with digests in the summary. CSV line endings were normalized; the original capture hash is kept separately.
