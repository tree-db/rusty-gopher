# Parquet portable byte broadcast

Apache Parquet's unchanged pure-Go helper sets every byte in a slice to the same value. Rusty Gopher used to check the index and dynamically borrow the backing array at every element. The compiler now recognizes this specific whole function and lets Rust fill the visible slice in one mutable borrow. The caller still sees changes through aliases. Bytes outside the view are not touched, and a nil or empty slice is a no-op.

| Bytes in view | Go, ns/call | Generated before | Generated after | Paired after/before | Faster rounds |
|---:|---:|---:|---:|---:|---:|
| 0 | 9.87 | 19.70 | 11.96 | 0.642 | 10/12 |
| 1 | 10.93 | 24.22 | 23.87 | 0.957 | 7/12 |
| 8 | 22.67 | 34.47 | 24.88 | 0.716 | 12/12 |
| 128 | 119.52 | 264.91 | 18.29 | 0.071 | 12/12 |
| 4,096 | 6,413.53 | 14,792.34 | 140.90 | 0.011 | 12/12 |
| 65,536 | 87,373.39 | 223,943.03 | 3,657.69 | 0.017 | 12/12 |

No meaningful speed claim for one byte. All three lanes measured zero allocation events for all six lengths. These are *kernel* timings of repeated fills on a hot offset view, with a changed value and observed byte on each call. The harness allocates the buffer beforehand, checks the entire final view and adjacent sentinels after timing, and calls through a non-inlined shim in both languages. This explicitly selects the **purego** implementation in Go and in translation. It is **not** a comparison against Parquet’s default assembly / SIMD paths, disk I/O, or end-to-end Parquet processing.

The compiler admits only an ordinary, non-generic, two-parameter function taking builtin `[]byte, byte`, with no results and a single `for i := range dst { dst[i] = value }`. It checks typed object identity for the destination, index and source byte. No package/type/function names are baked into the rule. An offset, a mutable byte source, a function call, a second statement, an escaped index, or a defined (non-alias) element/header type fails this proof and uses the preexisting path. Ordinary source unsupported by the compiler remains unsupported.

To reproduce with the qualified Go 1.26.3 / Rust 1.93.1 Linux/amd64 toolchain, build each compiler and use its absolute executable path:

```sh
python3 -IB benchmarks/byte-fill/run.py --before /path/go2rust-before --after /path/go2rust-after --rounds 12 --out /new/dir
python3 -IB benchmarks/tools/check_paired.py benchmarks/byte-fill/observed --app-plan benchmarks/byte-fill/verification-plan.json
./verify-parquet-bytealg.sh /path/go2rust-after
go test -run '^TestBulkByteFill' .
```

One pinned CPU, 12 order-rotated timed rounds, separate instrumented allocation binaries with three rounds, no elapsed-time-only gate. The [process rows](observed/raw.csv) and [compiler identities](observed/environment.json) are retained. The original Go package tests run in Go; their generated Rust equivalents remain outside the translator's supported legacy RNG subset. Differential tests independently check full visible and surrounding bytes, against both the original Go functions and a reference model, in Go-free debug and release.

Run `./verify-byte-fill-scope.sh /path/go2rust-after` to check another 65 observations/profile: an overlapping forward copy that must not become a fill, a header shortened after iteration begins, a later bounds panic after a partial write, an effectful RHS, and a value that depends on previously written data. The probe verifies that exactly the one admitted function uses the new code path. A wrong-origin mutant (always writing from backing index zero) changed 1,700 of the 2,920 original package oracle outputs.
