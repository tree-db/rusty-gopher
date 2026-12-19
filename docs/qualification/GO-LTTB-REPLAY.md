# Original Go LTTB test, running in Rust

LTTB chooses actual input points that preserve the visual shape of a long
series when a chart can show fewer points. This replay starts with the full
[dgryski/go-lttb tree at cf56b75](https://github.com/dgryski/go-lttb/tree/cf56b7511f67058bb2a51387f6564fb5b8884216),
the upstream merge of the zero-area fix. All four original tree files are
present, including the full benchmark fixture. Its sole original unit
test checks the point selected when triangle areas tie at zero.
The original benchmark is archived and type-checked but not run as
native Rust; the compiler records that omission in its test manifest.
Later golden tests and the current generic implementation are outside
the qualified revision. See [source pins and provenance](../../upstream/go-lttb-cf56b75/SOURCE.md).

On the prior compiler, the exact production file translated but the
original test stopped at `reflect.DeepEqual` on two `[]Point` values.
The bounded new test operation accepts identical unnamed slices of nominal
flat records with admitted builtin fields. It preserves nil versus empty,
the first-element identity shortcut (including NaN), and element comparison
for different views. Different nominal types, nested reference-bearing
records, and general reflection are not added. It also supports bare `%v`
test diagnostics for these records only when neither the value nor pointer
type has methods; builtin fields get Go's delimiters, raw string bytes and
existing pinned binary64 formatting. The equality read does not copy either
slice. Always test the same Go target and append capacity profile.

## Reproduce

Go 1.26.3 / Linux amd64 v1, Rust 1.93.1, Python 3, Bash, Git and coreutils:

```sh
./scripts/verify/verify-go-lttb.sh
# Existing parent directory, absent output path:
LTTB_REPLAY_OUT=/tmp/lttb-evidence ./scripts/verify/verify-go-lttb.sh
```

- Reconstructs the exact upstream Git tree hash, verifies the three Go
  paths map one-to-one to Rust, and requires all original unit tests (one)
  to pass in Go and the translated Rust debug and release profiles. The
  Rust runs have no Go on PATH and no access to the temporary Go sources.
- Regenerates the Rust crate twice and compares the complete output.
- Runs 4,096 deterministic differential cases per Rust profile against
  the untranslated Go algorithm. Compares raw binary64 coordinate bits,
  selected lengths/capacities, and aliasing for pass-through outputs, with
  ordinary inputs, repeated points, flat lines, and binary64 edge cases.
  Go row SHA-256:
  `b3320db0bbc44dc555170e9540339317bb990f52a4263b6904047909869a41e3`.
- Checks nil/empty and IEEE/identity conditions in a separate original-Go
  witness, refuses an unproved observable evaluation order plus mismatched
  nominal operands before creating output, and proves the real regression
  test catches a generated Rust implementation deliberately changed to
  initialize the triangle score to zero.

Benchmark replay still refuses the package-level record slice because the
compiler cannot prove that LTTB uses it only as a readonly window: LTTB
can return its input header. The next upstream revision also adds a golden
fixture of nested float arrays. Neither is part of this coverage result.
No whole-language, current upstream, or throughput claim follows.
