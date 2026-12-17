# Warm selected-package compiler emission

The compiler now lets `go list` describe the selected package's own export
graph, including its tests when selected. Previously, adding unrelated
standard-library roots to a `-test` query also built those packages' tests.
Whole-module fallback exports and stock GOROOT graph authentication are
unchanged.

Compiler-only comparison: exact pre-change tree
`27733a5bbf89db22c06958abeadac1c3bac53a16` (merged main
`9fbc02c167249a5349fbcf3e11ceb74aee8d1200`, local source-equivalent
`e80f17c546a97f561cd90b79ab7e894b91a30cca`) versus the isolated loading
change at local `732136e4f4d3ff68baeb78299fab54e144223161`.

| Unchanged source | Parent median (ms) | Selected median (ms) | Median paired reduction | Selected faster |
| --- | ---: | ---: | ---: | ---: |
| Go 1.26.3 `internal/dag` | 320.8 | 155.1 | 47.7% | 8/8 |
| `multiformats/go-varint` v0.0.6 | 305.1 | 169.3 | 47.7% | 8/8 |
| Stock `go/version` + explicit `internal/gover` | 288.1 | 148.2 | 50.0% | 8/8 |

These are warm `translate --tests include --postprocess none` timings on one
pinned Linux amd64 logical CPU, one Go worker, one shared warm Go cache, and
CGO disabled. The timer includes compiler emission and its loading subprocess,
not build setup or output hashing. The paired statistic is the median of
`1 - selected_ms / parent_ms` across each row's eight interleaved AB/BA
pairs. It need not equal the ratio of the two independent time medians.
This is neither a cold-cache nor whole-module result, and does not measure
Rust formatting, linting, or the speed of the emitted Rust.

All 48 timed emissions and their warmups matched byte-for-byte within each
suite. Untimed HTTP ASCII outputs also matched both compilers. The archived
HTTP ASCII, varint, and go/version raw file hashes match the recorded outputs.
DAG's archived, postprocessed files are checked separately by
`verify-dag-corpus.sh`, which also runs the original tests and the independent
Go/Rust corpus.

## Replay

Requires Go 1.26.3, Python 3.9+, Linux amd64, and Git with the isolated loader
change and its parent available. Use a writable, roomy Go cache and `TMPDIR`:

```sh
python3 benchmarks/selected-export-loading/replay.py /path/to/new-empty-receipt
```

By default the replay locates the isolated change in first-parent history.
Before merging, or if the desired refs are known, pass
`--parent <before-loader> --selected <after-loader>`. Both refs must isolate
the loader code change; the replay builds their tracked compiler sources,
not any dirty checkout. It validates original Go source identities and every
emitted path and hash on both variants before reporting a timing receipt.
`--cpu N` can select an allowed logical CPU instead of sampling for an idle one.

The tracked TSVs retain the raw timings and the input/output SHA-256 lists.
`environment.json` identifies the exact compiler refs and binaries and
the shared toolchain/profile. The paired timings are observational, not a
qualification threshold.
