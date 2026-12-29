# Rusty Gopher

Rusty Gopher is a deterministic Go-to-Rust transpiler. It type-checks Go and
emits one Rust source file per selected Go source file, with Cargo wiring.
Generated crates use Rust's standard library and don't run Go or an LLM.

[Feature map](FEATURES.md) · [Run a generated crate](START-HERE.md) · [Upstream notices](THIRD_PARTY_NOTICES.md) · [CI and local checks](docs/ci.md)

## Read the generated Rust

The [coverage scorecards](docs/ci.md#coverage-scorecards) report current staged library and Cargo consumer results. Fixed-27 and Go by Example have separate extended artifacts.

| Original Go package | Rust output | Verification |
| --- | --- | --- |
| TreeDB strict JSON validator | [Implementation](generated/strictjson/src/ported/valid.rs), [test](generated/strictjson/src/ported/valid_test.rs) | Translated upstream test and 9,050 independent comparisons |
| Go x/text tag lookup | [Implementation](generated/tag/src/ported/internal/tag/tag.rs), [test](generated/tag/src/ported/internal/tag/tag_test.rs) | Two translated upstream tests and 66,818 independent comparisons |
| Go x/text compact string-set builder | [Implementation](generated/stringset/src/ported/internal/stringset/set.rs), [test](generated/stringset/src/ported/internal/stringset/set_test.rs) | Translated upstream test and 4,354 independent comparisons |
| TreeDB MVCC key codec | [Codec](generated/mvcckey/src/ported/internal/mvcckey/codec.rs), [read batch types](generated/mvcckey/src/ported/internal/mvcckey/read_batch.rs) | All production files and 53,096 independent comparisons. [All nine unchanged units in `codec_test.go`](evidence/treedb-mvcc-key-ordering/) pass Go and Go-free Rust debug/release; the separate golden fixture, `TestMain`, benchmarks and fuzz tests are outside that proof. |
| Go coverage byte buffer | [Implementation](generated/slicewriter/src/ported/internal/coverage/slicewriter/slicewriter.rs), [test](generated/slicewriter/src/ported/internal/coverage/slicewriter/slw_test.rs) | Unchanged upstream test and 54 independent observations of seek, overwrite, reads, and aliasing |
| Go buffered byte editor | [Implementation](generated/edit/src/ported/cmd/internal/edit/edit.rs), [test](generated/edit/src/ported/cmd/internal/edit/edit_test.rs) | Unchanged upstream test and [12,699 differential records](scripts/verify/verify-edit.sh), including exact sort callback order |
| Binary64 arithmetic and floor | [Implementation](generated/binary64/src/ported/probe/core.rs) | [Bit-level replay](scripts/verify/verify-float.sh); [real determinant package and external test](scripts/verify/verify-geometry.sh) use a pinned upstream checkout |
| Go `slices.Grow` stock example | [Generated Rust](generated/go-slices-grow/src/ported/official/example_test.rs) | [Original example output and 3,288 backing/capacity comparisons](docs/qualification/SLICES-GROW-REPLAY.md) |
| Stock Go slash `path` | [Matcher](generated/go-stock-path/src/ported/path/match.rs), [lexical paths](generated/go-stock-path/src/ported/path/path.rs), [original Examples](generated/go-stock-path-examples/src/ported/path/example_test.rs) | [Eight original Examples and 18,461 native comparison rows, including 145 stock table cases](docs/qualification/STOCK-PATH-REPLAY.md) |
| Stock Go UTF-8 production | [All 15 functions from the original source](generated/go-stock-utf8/src/ported/unicode/utf8/utf8.rs) | [78,452 comparisons per native profile](docs/qualification/STOCK-UTF8-REPLAY.md); All 31 original roots pass Go. [25 selected unchanged original tests and examples](evidence/stock-utf8-original-selected-25/recorded/50569069499/) also pass Go-free Rust debug/release under the explicitly qualified selection; six, including the allocation test, are outside that proof. |
| `sanitized_anchor_name` v1.0.0 with Rust Unicode adapters | [Implementation](generated/anchor-name/src/ported/main.rs), [original Examples](generated/anchor-name/src/ported/main_test.rs) | [Both original Examples and full Unicode compatibility replay](docs/qualification/ANCHOR-NAME-REPLAY.md) |
| Stock Go UTF-16 production | [All seven functions from the original source](generated/go-stock-utf16/src/ported/unicode/utf16/utf16.rs) | [86,105 comparisons per native profile](docs/qualification/STOCK-UTF16-REPLAY.md), including surrogate boundaries, slice capacity, and aliasing |
| Stock Go byte order | [All 18 endian functions from the original source](generated/go-stock-byteorder/src/ported/internal/byteorder/byteorder.rs) | [3,090 comparisons per native profile](docs/qualification/STOCK-BYTEORDER-REPLAY.md), including before-write bounds guards |
| Stock Go `encoding/hex` production | [All 12 public functions](generated/go-stock-hex/src/ported/encoding/hex/hex.rs) | [1,186 independent rows in both native Rust profiles](docs/qualification/STOCK-HEX-REPLAY.md). [Five selected original stdout examples](docs/qualification/STOCK-HEX-EXAMPLES-REPLAY.md) also pass. The [fixed-27 replay at `48c836e`](audits/fixed-27/coverage-48c836e/original-roots.tsv) matched 18 original test and example roots in Go and Go-free Rust debug and release under its pinned heap profile. |
| Go ordered `slices.Sort` | [Original Ints and Strings wrappers in Rust](generated/go-slices-sort-ordered/src/ported/official/ordered.rs) | [Four native tests and 25,440 raw output lines](docs/qualification/SLICES-SORT-ORDERED-REPLAY.md) |
| Stock Go `math/bits` production | [All 49 functions emitted as Rust](generated/go-stock-math-bits/src/ported/math/bits/bits.rs), [typed native panic payload](generated/go-stock-math-bits/src/go_arithmetic.rs) | [52,173 public caller comparisons](docs/qualification/STOCK-MATH-BITS-REPLAY.md); 62 original Go roots in Go, not yet native |
| Go compiler unsigned-width regression | [Original program emitted as Rust](generated/go-unsigned-neg/issue9604/src/ported/issue9604/issue9604.rs), [native bit arithmetic](generated/go-unsigned-neg/trailing-zero/src/ported/bits/trailing_zeros.rs) | [Unchanged Go issue #9604 executable and 76,078 independent rows](docs/qualification/UNSIGNED-NEG-REPLAY.md) |
| Go compiler generic inference regression | [Generated Rust](generated/go-issue48424/src/ported/issue48424.rs) | [Four typed scalar instances](scripts/verify/verify-generics.sh); unmodified stock Go issue #48424 regression |
| Go toolchain version parser | [Implementation](generated/gover-tests/src/ported/internal/gover/gover.rs), [original tests in Rust](generated/gover-tests/src/ported/internal/gover/gover_test.rs) | [Five unchanged Go tests in Rust](scripts/verify/verify-gover-tests.sh) and [4,580 differential cases](scripts/verify/verify-gover.sh) |
| Go coverage counter merger | [Implementation](generated/go-cmerge/src/ported/internal/coverage/cmerge/merge.rs), [original tests in Rust](generated/go-cmerge/src/ported/internal/coverage/cmerge/merge_test.rs) | [Both unchanged tests and 3,078 independent public-API comparisons](docs/qualification/GO-CMERGE-REPLAY.md) |
| Multiformats unsigned varints | [Implementation](generated/go-varint/src/ported/varint.rs), [original tests in Rust](generated/go-varint/src/ported/varint_test.rs) | [Seven unchanged tests and 8,196 byte-exact comparisons](docs/qualification/GO-VARINT-REPLAY.md) |
| Multiformats varints v0.0.7 | [Implementation](generated/go-varint-v007/src/ported/varint.rs), [original tests and workload bodies](generated/go-varint-v007/src/ported/varint_test.rs) | [Nine unit tests, two explicit fixed-count workload replays, and 8,196 independent comparisons](docs/qualification/GO-VARINT-V007-REPLAY.md) |
| Go geometry real intervals | [Implementation](generated/geo-r1/src/ported/r1/interval.rs), [original tests in Rust](generated/geo-r1/src/ported/r1/interval_test.rs) | [12 unchanged tests and 4,420 public API comparisons](docs/qualification/GEO-R1-REPLAY.md) |
| Go geometry planar points and rectangles | [Implementation](generated/geo-r2/src/ported/r2/rect.rs), [original tests in Rust](generated/geo-r2/src/ported/r2/rect_test.rs) | [16 unchanged tests and 9,237 geometry comparisons](docs/qualification/GEO-R2-REPLAY.md) |
| Go LevelDB Bloom filter | [Implementation](generated/leveldb-bloom/src/ported/bloom/bloom.rs), [original tests in Rust](generated/leveldb-bloom/src/ported/bloom/bloom_test.rs) | [All three unchanged tests and 4,096 encoded-byte and alias comparisons](docs/qualification/LEVELDB-BLOOM-REPLAY.md) |
| Go compiler deferred map deletion regression | [Whole generated program](generated/go-issue19710/src/ported/issue19710/issue19710.rs), [defer stack](generated/go-issue19710/src/go_defer.rs) | [Original self-check and independent lifecycle replay](docs/qualification/STATIC-DEFER-REPLAY.md) |
| Go compiler scalar pointer write-back regression | [Whole generated program](generated/go-issue26153/src/ported/issue26153/issue26153.rs), [pointer runtime](generated/go-issue26153/src/go_ptr.rs) | [Original self-check and pointer-scope qualification](docs/qualification/SCALAR-POINTER-REPLAY.md) |
| easy-func IEEE checksum | [Implementation](generated/easy-crc32/src/ported/string/crc32/crc32.rs), [original tests in Rust](generated/easy-crc32/src/ported/string/crc32/crc32_test.rs) | [Six original subtests and 1,039 differential cases](docs/qualification/EASY-CRC32-REPLAY.md) |
| Stateful bit-stream reader and writer | [Implementation](generated/bitstream/src/ported/bitstream.rs), [original tests](generated/bitstream/src/ported/bitstream_test.rs) | [Six untouched tests and 708 observations per native profile](docs/qualification/BITSTREAM-REPLAY.md) |
| Unicode CLI word wrapping | [Implementation](generated/wordwrap/src/ported/wordwrap.rs), [original test in Rust](generated/wordwrap/src/ported/wordwrap_test.rs) | [Unchanged upstream test and 2,129 raw-byte comparisons](docs/qualification/WORDWRAP-REPLAY.md) |
| Unicode grapheme segmentation | [State machine](generated/uniseg/src/ported/grapheme.rs), [Unicode data](generated/uniseg/src/ported/properties.rs), [original tests/example](generated/uniseg/src/ported/grapheme_test.rs) | [Eight original tests, stdout example and 622 conformance rows](docs/qualification/UNISEG-REPLAY.md) |
| External Go example test harness | [Go doc fixture](generated/external-go-doc/), [Go test-skip fixture](generated/external-go-skip/) | [Original external fixture replay in native Rust](docs/qualification/EXTERNAL-EXAMPLES-REPLAY.md) |
| Go public version API with its stock dependency | [Version](generated/go-version/src/ported/go/version/version.rs), [tests](generated/go-version/src/ported/go/version/version_test.rs), [dependency](generated/go-version/src/ported/internal/gover/gover.rs) | [Three original tests, 52 table rows and 11,448 comparisons per Rust profile](docs/qualification/GO-VERSION-REPLAY.md) |
| Go command-line argument quoting | [Implementation](generated/quoted/src/ported/cmd/internal/quoted/quoted.rs), [original tests in Rust](generated/quoted/src/ported/cmd/internal/quoted/quoted_test.rs) | [Two original tests, 22 subtests and 19,155 byte-level comparisons](scripts/verify/verify-quoted.sh), including aliasing and invalid input |
| Go safe bounded reads | [Implementation](generated/saferio/src/ported/internal/saferio/io.rs), [original tests in Rust](generated/saferio/src/ported/internal/saferio/io_test.rs) | [Three original tests, 14 subtests and 6,911 byte-exact comparisons](scripts/verify/verify-saferio.sh), including partial reads, EOF identity and Go ABI sizing |
| Go ASCII85 codec and streams | [Implementation](generated/ascii85/src/ported/encoding/ascii85/ascii85.rs), [original tests in Rust](generated/ascii85/src/ported/encoding/ascii85/ascii85_test.rs) | [Nine unchanged tests and 27,168 byte-level comparisons](scripts/verify/verify-ascii85.sh), including streaming and corrupt-input offsets |
| Go DAG parser and graph algorithms | [Algorithms](generated/dag/src/ported/internal/dag/alg.rs), [parser](generated/dag/src/ported/internal/dag/parse.rs) | [Four unchanged Go tests and 597 exact observations per Rust profile](docs/qualification/DAG-REPLAY.md) |
| Go anchored diff + txtar | [Diff](generated/diff/src/ported/diff/diff.rs), [txtar](generated/diff/src/ported/txtar/archive.rs), [original Diff test](generated/diff/src/ported/diff/diff_test.rs) | [12 original archives visited in native Rust](scripts/verify/verify-stock-diff.sh) and [2,618 independent parity cases](scripts/verify/verify-diff-parity.sh), without Go at replay |
| Armon circular byte buffer | [Implementation](generated/circbuf/src/ported/circbuf.rs), [original tests](generated/circbuf/src/ported/circbuf_test.rs) | [Eight unchanged tests and 130 observations](docs/qualification/CIRCBUF-REPLAY.md), including 1 MiB ring wrap and retained aliases |

Bundled standard-library helpers are not necessarily called. [Opt in to the typed adapter callsite ledger](docs/qualification/STDLIB-CALL-SITES.md) to see the audited calls the compiler actually emitted.

## Translate a package

Use a trusted Go module and a populated Go module cache. The verified build
uses Go 1.26.3 on Linux amd64 and Rust 1.93.1 with rustfmt.

[Native command formatting](docs/qualification/GBE-FIXED-STDOUT-FORMAT.md) is qualified on
writable stdout/stderr; it does not reproduce Go's SIGPIPE behavior when
fd 1 or 2 writes to a closed pipe.

```sh
go build -buildvcs=false -o /tmp/rusty-gopher .
/tmp/rusty-gopher translate --source /path/to/go-module \
  --package ./internal/example --out /path/to/new-rust-crate
cargo test --locked --offline --manifest-path /path/to/new-rust-crate/Cargo.toml
```

For an explicitly selected ordinary Go library rather than a command, see the
[initialized Rust library consumer guide](docs/ordinary-initialized-library.md).

The default is to include the selected package's Go tests. Use
`--tests unit-examples` with an explicit `--package` to retain original
unit tests and runnable stdout examples without benchmark workloads or
fuzz targets (including their seeds). All original files are still checked,
and [the root receipt](docs/qualification/UNIT-EXAMPLES-REPLAY.md) names each omission.
Repeat `--omit-example-root ExampleName` to exclude exact runnable examples
in this mode without dropping files, helpers, imports, or initializers.
For stdout examples only, use `--tests examples` with an explicit package.
Repeat `--example-root ExampleName` to select particular registered roots.
Other harness entries are recorded as excluded; their files, imports, helpers,
and initializers are not dropped. See the [stock Hex examples replay](docs/qualification/STOCK-HEX-EXAMPLES-REPLAY.md).

`--tests unit --test-file NAME_test.go` (repeat the file flag if needed)
instead selects whole, same-package unit-test files. `--tests omit` is a
production-only port, not a passing Rust test claim. Unsupported constructs
fail with diagnostics rather than a partial output directory.

For an explicitly selected package's tests, `--test-fixtures testdata`
captures a flat directory of regular files. The crate replays the sealed
payloads; this is not native filesystem translation. The
[stock Diff + Txtar replay](scripts/verify/verify-stock-diff.sh) exercises that mode and
the independent production-only Diff build.

Default `--postprocess fix` runs rustfmt and safe compiler suggestions in
staging; `check`, `fmt`, and `none` can narrow cleanup. Formatting is not
a correctness check. Run `bash scripts/verify/verify.sh` for the fixture suite and the
`verify-*.sh` scripts for the pinned package replays. See the [feature map](FEATURES.md)
for supported subsets and the exact append profile.

The selected stock `math/big.Int` example uses a locked Rust dependency,
`num-bigint 0.4.6`. The default postprocessor never downloads crates.
If your Cargo cache does not have those packages, add `--postprocess none`
to emit the crate, then provision its dependencies deliberately:

```sh
cargo fetch --locked --manifest-path /path/to/new-rust-crate/Cargo.toml
cargo test --locked --offline --manifest-path /path/to/new-rust-crate/Cargo.toml
```

For an offline builder, run `cargo vendor --locked` from the emitted crate
on a connected machine. Copy the vendor directory to the offline machine
and merge the printed source replacement into `$CARGO_HOME/config.toml`
(normally `~/.cargo/config.toml` on Unix), keeping any existing settings.
Set the vendor directory to its absolute path on the offline machine:

```toml
[source.crates-io]
replace-with = "vendored-sources"

[source.vendored-sources]
directory = "/absolute/path/to/vendor"
```

If your Cargo home already uses the legacy `config` file without
`.toml`, update that file instead. Use this Cargo home configuration
with `go2rust translate` in `--postprocess check` or `--postprocess fix`
mode. Use an absolute `CARGO_HOME` if you set it yourself. The
postprocessor runs Cargo from a temporary directory, not the emitted
crate. For standalone builds, you can put the same settings in the
crate's `.cargo/config.toml` and run `cargo test --locked --offline` from
the crate root. `--manifest-path` by itself does not load that local
configuration. For a new translation, choose a fresh output directory.

[Original EWMA replay](docs/qualification/EWMA-REPLAY.md): two original Go files translated file for file, with all five unit tests.

### Find a verifier or qualification note

Use `./verify --list` to browse the replay tools and `./verify NAME [args...]` to run one. See the [repository layout](docs/repository-layout.md) for verifier shortcuts, qualification notes, pinned upstream inputs, and generated Rust.

## License

Original Rusty Gopher code is licensed under the [MIT License](LICENSE). Third-party and upstream Go inputs and their derived sources retain their respective notices listed in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
