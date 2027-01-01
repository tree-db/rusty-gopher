# Third-party notices

This repository keeps the original Go inputs and their notices alongside the
generated Rust. The notices also cover the corresponding derived source.

| Material | Source and notice |
| --- | --- |
| `upstream/learn-go-with-tests-context-aware-reader-592e9f7` and its generated Rust replay evidence | [Learn Go with Tests, Context-aware Reader](https://github.com/quii/learn-go-with-tests/tree/592e9f747e9e851af40eb0a5cb0ac4fe86ef18a6/q-and-a/context-aware-reader), exact module and two original files; [MIT license](upstream/learn-go-with-tests-context-aware-reader-592e9f7/LICENSE.md) and [source pins](upstream/learn-go-with-tests-context-aware-reader-592e9f7/PROVENANCE.json). |
| `upstream/jsonparser-v112-decimal` and its generated Rust | [buger/jsonparser v1.1.2](https://github.com/buger/jsonparser/tree/a69e7e01cd4ad67bdfd3ac2c080b9212af16f4b0), [MIT license](upstream/jsonparser-v112-decimal/LICENSE). |
| `upstream/figure1-go-intervals-01097515` and its generated Rust | [Figure1/go-intervals](https://github.com/Figure1/go-intervals/tree/0109751545d5e1e2b2a1d7eced892b2c7632b8c1), [MIT license](upstream/figure1-go-intervals-01097515/LICENSE). |
| `upstream/goutil-ptr-571c72f`, `generated/goutil-ptr` | [gookit/goutil x/ptr](https://github.com/gookit/goutil/tree/571c72f9d53c355762a11b764d3a9befbca8fe9b/x/ptr), [MIT license](upstream/goutil-ptr-571c72f/LICENSE). |
| `upstream/strictjson`, `generated/strictjson` | TreeDB, commit `ef5b689e700fb691bec07e7f472feca7be443453`; [MIT notice](upstream/strictjson/UPSTREAM-LICENSE). |
| `upstream/treedb-mvcc`, `generated/mvcckey` | TreeDB, same commit; [MIT license](upstream/treedb-mvcc/LICENSE). |
| [generated/treedb-mvcc-selected](generated/treedb-mvcc-selected) | Verbatim codec and selected original unit tests from [TreeDB 22da8809](https://github.com/tree-db/treedb/tree/22da88099fea4148bbf2580222b52508132bce8b/internal/mvcckey). Their Go source bytes match the existing vendored files; [MIT license](upstream/treedb-mvcc/LICENSE). |
| `upstream/xtext-tag`, `generated/tag`, `generated/stringset` | `golang.org/x/text` v0.34.0; [license](upstream/xtext-tag/LICENSE) and [patent grant](upstream/xtext-tag/PATENTS). |
| `upstream/go-cmerge` and `generated/go-cmerge` | Go 1.26.3 `internal/coverage/cmerge` and its real `internal/coverage` dependency; [license](upstream/go-cmerge/LICENSE) and [patent grant](upstream/go-cmerge/PATENTS). |
| `upstream/go-varint` and `generated/go-varint` | [multiformats/go-varint v0.0.6](https://github.com/multiformats/go-varint/tree/v0.0.6); [MIT notice](upstream/go-varint/LICENSE). The exact stdlib binary and byte-reader adapters implement Go 1.26.3 semantics under its existing notice below. |
| `upstream/go-varint-v007` and `generated/go-varint-v007` | [multiformats/go-varint v0.0.7](https://github.com/multiformats/go-varint/tree/v0.0.7); [MIT notice](upstream/go-varint-v007/LICENSE). |
| `upstream/geo-r1` and `generated/geo-r1` | `golang/geo/r1`, commit [`b8a198b3`](https://github.com/golang/geo/tree/b8a198b3c3177c46fe561c0de25393107c3e0124/r1); [Apache 2.0 license](upstream/geo-r1/LICENSE). |
| `upstream/easy-crc32` and `generated/easy-crc32` | [easy-func/string/crc32](https://github.com/bgos-open/easy-func/tree/5af33f91c843ea862fcf8d808a58813a959398b1/string/crc32), commit `5af33f91`; [MIT notice](upstream/easy-crc32/LICENSE). |
| `upstream/go-bitstream` and `generated/bitstream` | [dgryski/go-bitstream](https://github.com/dgryski/go-bitstream/tree/3522498ce2c8ea06df73e55df58edfbfb33cfdd6), [MIT notice](upstream/go-bitstream/LICENSE). |
| `upstream/go-wordwrap` and `generated/wordwrap` | [mitchellh/go-wordwrap v1.0.1](https://github.com/mitchellh/go-wordwrap/tree/ecf0936a077a4bd73a1cc2ac5c370f2b55618d62), [MIT notice](upstream/go-wordwrap/LICENSE.md). |
| `upstream/anchor-name-v100` and `generated/anchor-name` | [shurcooL/sanitized_anchor_name v1.0.0](https://github.com/shurcooL/sanitized_anchor_name/tree/7bfe4c7ecddb3666a94b053b422cdd8f5aaa3615), [MIT notice](upstream/anchor-name-v100/LICENSE). Generated compatibility data from Go 1.26.3 Unicode 15 tables use the [Go license](licenses/go-1.26.3/LICENSE) and [patent grant](licenses/go-1.26.3/PATENTS). |
| `internal/compiler/runtime/go_shortest_float.rs` and native default float rendering in generated crates | Narrow Rust adaptation of Go 1.26.3 `internal/strconv` Dragonbox and its source-verified power cache; [license](licenses/go-1.26.3/LICENSE), [patent grant](licenses/go-1.26.3/PATENTS). |
| Closed stdin ScanLines adapter (`internal/compiler/native_stdin_lines.go`) | Go 1.26.3 `bufio/scan.go` default line and token-size semantics. [Go license](licenses/go-1.26.3/LICENSE) and [patent grant](licenses/go-1.26.3/PATENTS). |
| Closed native flag command runtime (`internal/compiler/runtime/native_flag.rs`) | Go 1.26.3 `flag` and `internal/strconv` typed parsing and usage conventions. [Go license](licenses/go-1.26.3/LICENSE) and [patent grant](licenses/go-1.26.3/PATENTS). |
| Ordinary typed Bool flag command runtime (`internal/compiler/runtime/go_typed_flag_bool.rs`) | Bounded Rust adaptation of Go 1.26.3 `flag/flag.go` and `internal/strconv` boolean parsing and usage conventions; [Go license](licenses/go-1.26.3/LICENSE) / [patent grant](licenses/go-1.26.3/PATENTS). |
| Stock padded Base64 runtime (`internal/compiler/runtime/base64_*.rs`) | Go 1.26.3 `encoding/base64`. [Go license](licenses/go-1.26.3/LICENSE) and [patent grant](licenses/go-1.26.3/PATENTS). |
| `generated/gobyexample-base64/original` | Rust adaptation of [Go by Example, Base64 Encoding](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/base64-encoding/base64-encoding.go), copyright Mark McGranaghan, [CC BY 3.0 Unported](https://creativecommons.org/licenses/by/3.0/), as stated in the [pinned upstream README](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/README.md#license). |
| Go-derived Unicode printability and Go heap profile table data embedded in emitted runtime files | Go 1.26.3; [license](licenses/go-1.26.3/LICENSE) and [patent grant](licenses/go-1.26.3/PATENTS). |
| `upstream/parquet-bytealg-v0330` and `generated/parquet-bytealg` | [parquet-go v0.33.0 internal/bytealg](https://github.com/parquet-go/parquet-go/tree/d5d05d39f791065cf4bac81da91dec4408b6c3b4/internal/bytealg) and its original Go test helper; upstream [license](upstream/parquet-bytealg-v0330/LICENSE). |
| `upstream/ximage-fixed-e7e23ba5` and `generated/ximage-fixed` | [golang/image math/fixed](https://github.com/golang/image/tree/e7e23ba50196f0b209e707121bd3fdfab8e7eea5/math/fixed), commit e7e23ba5; [BSD license](upstream/ximage-fixed-e7e23ba5/LICENSE). |
| `upstream/go-slicewriter`, `generated/slicewriter` | Go 1.26.3 `internal/coverage/slicewriter`; [license](licenses/go-1.26.3/LICENSE) and [patent grant](licenses/go-1.26.3/PATENTS). |
| `upstream/go-edit`, `generated/edit`, and the stable sort adapter | Go 1.26.3 `cmd/internal/edit` and `sort`; [license](licenses/go-1.26.3/LICENSE) and [patent grant](licenses/go-1.26.3/PATENTS). |
| `generated/go-stock-math-bits` and `generated/go-stock-math-bits-examples` | Go 1.26.3 `math/bits` production and one unchanged original example file, plus a native representation of its two pinned runtime arithmetic panic values; [license](licenses/go-1.26.3/LICENSE) and [patent grant](licenses/go-1.26.3/PATENTS). |
| `generated/go-stock-path`, `generated/go-stock-path-examples` | Go 1.26.3 slash `path` production and original `path/example_test.go`; stock test-table values are extracted by the verifier from the installed Go source. [License](licenses/go-1.26.3/LICENSE) and [patent grant](licenses/go-1.26.3/PATENTS). |
| `upstream/go-stock-utf8` and `generated/go-stock-utf8` | Go 1.26.3 `unicode/utf8`, including unchanged archived Go test files; [license](licenses/go-1.26.3/LICENSE) and [patent grant](licenses/go-1.26.3/PATENTS). |
| `generated/go-stock-utf16` | Go 1.26.3 `unicode/utf16` production; [license](licenses/go-1.26.3/LICENSE) and [patent grant](licenses/go-1.26.3/PATENTS). |
| `generated/go-stock-byteorder` | Go 1.26.3 `internal/byteorder` production; [license](licenses/go-1.26.3/LICENSE) and [patent grant](licenses/go-1.26.3/PATENTS). |
| `generated/go-stock-hex`, `generated/go-stock-hex-selected-examples`, and `generated/go-stock-hex-units` | Go 1.26.3 `encoding/hex` production, five selected original `example_test.go` roots, and all twelve original `hex_test.go` unit roots. The verifiers use unmodified files from the pinned Go toolchain. [License](licenses/go-1.26.3/LICENSE) and [patent grant](licenses/go-1.26.3/PATENTS). |
| `upstream/go-unsigned-neg` and `generated/go-unsigned-neg` | Go 1.26.3 compiler issue #9604 and verbatim `math/bits` trailing-zero declarations/table; [license](licenses/go-1.26.3/LICENSE) and [patent grant](licenses/go-1.26.3/PATENTS). |
| `upstream/go-issue48424`, `generated/go-issue48424` | Go 1.26.3 compiler regression for [issue #48424](https://github.com/golang/go/issues/48424); [license](licenses/go-1.26.3/LICENSE) and [patent grant](licenses/go-1.26.3/PATENTS). |
| `upstream/go-gover`, `generated/gover`, `generated/gover-tests` | Go 1.26.3 `internal/gover`; [license](licenses/go-1.26.3/LICENSE) and [patent grant](licenses/go-1.26.3/PATENTS). |
| `upstream/go-version` and `generated/go-version` | Go 1.26.3 public `go/version` and its `internal/gover` dependency; [license](upstream/go-version/LICENSE) and [patent grant](upstream/go-version/PATENTS). |
| `upstream/go-quoted`, `generated/quoted` | Go 1.26.3 `cmd/internal/quoted`; [license](licenses/go-1.26.3/LICENSE) and [patent grant](licenses/go-1.26.3/PATENTS). |
| `upstream/go-saferio`, `generated/saferio`, `generated/go-copybuffer`, and `generated/go-test-buffer-list` | Go 1.26.3 `internal/saferio` and native compatibility code for `io` and `bytes` reader, buffer, and ordinary `io.CopyBuffer` behavior. [License](licenses/go-1.26.3/LICENSE) and [patent grant](licenses/go-1.26.3/PATENTS). |
| `upstream/go-slicereader`, `generated/slicereader` | Go 1.26.3 `internal/coverage/slicereader`; [license](licenses/go-1.26.3/LICENSE) and [patent grant](licenses/go-1.26.3/PATENTS). |
| `upstream/go-ascii85` and `generated/ascii85` | Go 1.26.3 `encoding/ascii85`; [license](licenses/go-1.26.3/LICENSE) and [patent grant](licenses/go-1.26.3/PATENTS). |
| `upstream/go-string-copy`, constructor files in `generated/go-string-copy` | Exact isolated Go 1.26.3 `encoding/base32` and `encoding/base64` construction declarations; [license](licenses/go-1.26.3/LICENSE) and [patent grant](licenses/go-1.26.3/PATENTS). |
| `upstream/go-dag` and `generated/dag` | Go 1.26.3 `internal/dag`; [license](licenses/go-1.26.3/LICENSE) and [patent grant](licenses/go-1.26.3/PATENTS). |
| Pinned unstable `slices.SortFunc` adapter in emitted Rust | Go 1.26.3 `slices/sort.go` and `slices/zsortanyfunc.go`; [license](licenses/go-1.26.3/LICENSE) and [patent grant](licenses/go-1.26.3/PATENTS). |
| Concrete `sort.Sort` and `sort.IsSorted` callback adapters | Go 1.26.3 `sort/sort.go` and `sort/zsortinterface.go`; [license](licenses/go-1.26.3/LICENSE) and [patent grant](licenses/go-1.26.3/PATENTS). |
| Original `golang.org/x/mod/semver` package source and tests | [Source provenance](upstream/go-mod-semver-dc121ce/SOURCE.md), [BSD license](upstream/go-mod-semver-dc121ce/LICENSE), and [patent grant](upstream/go-mod-semver-dc121ce/PATENTS). |
| `upstream/go-slices-grow`, `generated/go-slices-grow`, and the `slices.Grow` adapter | Go 1.26.3 `slices/slices.go` and the original `ExampleGrow` declaration from `slices/example_test.go`; [license](upstream/go-slices-grow/LICENSE) and [patent grant](upstream/go-slices-grow/PATENTS). |
| `upstream/go-slices-sort-ordered`, `generated/go-slices-sort-ordered` | Go 1.26.3 `sort.Ints` and `sort.Strings` declarations from `sort/sort.go`; [license](upstream/go-slices-sort-ordered/LICENSE) and [patent grant](upstream/go-slices-sort-ordered/PATENTS). |
| `upstream/go-diff`, `generated/diff`, owned Buffer and sealed-file read semantics | Go 1.26.3 `internal/diff`, `internal/txtar`, `bytes.Buffer`, and `os.ReadFile`; [license](licenses/go-1.26.3/LICENSE) and [patent grant](licenses/go-1.26.3/PATENTS). |
| `upstream/go-circbuf` and `generated/circbuf` | Armon Dadgar’s circular buffer; [MIT license](upstream/go-circbuf/LICENSE). |
| `upstream/go-uniseg`, `generated/uniseg` and Uniseg grapheme replays | Uniseg v0.2.0: [MIT license](upstream/go-uniseg/LICENSE.txt) and [Unicode data provenance](upstream/go-uniseg/PROVENANCE.md). |
| `upstream/go-lttb-cf56b75` and its emitted Rust | [dgryski/go-lttb at cf56b75](https://github.com/dgryski/go-lttb/tree/cf56b7511f67058bb2a51387f6564fb5b8884216); [upstream MIT notice](upstream/go-lttb-cf56b75/LICENSE). |

The [agnivade/levenshtein v1.2.0 original package](upstream/levenshtein-v120/SOURCE.md) and its generated Rust preserve the [MIT license](upstream/levenshtein-v120/License.txt). Its two vendored Go benchmark dependencies carry their original [Arbo BSD notice](upstream/levenshtein-v120/vendor/github.com/arbovm/levenshtein/LICENSE) and [Trifles MIT notice](upstream/levenshtein-v120/vendor/github.com/dgryski/trifles/LICENSE).

The [eaxis/levenshtein original package](upstream/levenshtein-eaxis-6175ac1/SOURCE.md) used by the benchmark-import refusal replay preserves its [MIT license](upstream/levenshtein-eaxis-6175ac1/LICENSE).

These notices apply to the indicated materials. They do not specify the
license for the rest of the compiler.

## Go standard-library HTTP ASCII replay

`upstream/go-http-ascii/` contains the unchanged Go 1.26.3
`net/http/internal/ascii` source and tests. See its local `LICENSE`,
`PATENTS`, and `PROVENANCE.md`.

- `upstream/go-lz4-xxh32`: unchanged original LZ4 v4.1.22 checksum
  package and tests at
  [fdaa7e2eae2400f761d8503ca047b46d2ab67507](https://github.com/pierrec/lz4/tree/fdaa7e2eae2400f761d8503ca047b46d2ab67507/internal/xxh32),
  distributed under the included [LZ4 BSD license](upstream/go-lz4-xxh32/LICENSE).

- `upstream/go-ewma`: original VividCortex exponential moving average
  package and tests, [v1.2.0 at 487e8c9f](https://github.com/VividCortex/ewma/tree/487e8c9fe1e218b64696ee0219903a3a40d0dc2b),
  with [its MIT license](upstream/go-ewma/LICENSE).

### kr/text v0.2.0

The unchanged selected sources in `upstream/go-kr-text/` come from [kr/text 702c749](https://github.com/kr/text/tree/702c74938df48b97370179f33ce2107bd7ff3b3e); see its included `License`.

The seeded PCG adapter in `native_pcg.go` and emitted `src/go_pcg.rs`
implements the Go 1.26.3 `math/rand/v2` PCG stream and bounded integer selection.
The Go implementation is covered by its [BSD license](licenses/go-1.26.3/LICENSE)
and [patent grant](licenses/go-1.26.3/PATENTS).

The original atom package and generated table in `upstream/xnet-atom-v0400`
are from [golang.org/x/net v0.40.0](https://go.googlesource.com/net/+/refs/tags/v0.40.0/html/atom)
with the upstream [BSD license](upstream/xnet-atom-v0400/LICENSE)
and [patent grant](upstream/xnet-atom-v0400/PATENTS).

The files under `upstream/xnet-quicwire-v0400/` retain the original
QUIC wire helpers and tests from [golang.org/x/net v0.40.0](https://go.googlesource.com/net/+/refs/tags/v0.40.0/internal/quic/quicwire),
and the original Go Authors' BSD notice and patent file.

The unchanged matcher and tests in `upstream/tidwall-match-v111/` come
from [tidwall/match v1.1.1](https://github.com/tidwall/match/tree/v1.1.1)
and are distributed under its included [MIT license](upstream/tidwall-match-v111/LICENSE).

The original sources and tests in `upstream/treedb-jsonsimd/` are from
[TreeDB at 22da88099fea4148bbf2580222b52508132bce8b](https://github.com/tree-db/treedb/tree/22da88099fea4148bbf2580222b52508132bce8b/internal/jsonsimd)
and retain its [MIT license](upstream/treedb-jsonsimd/LICENSE).

The files under `upstream/geo-s1/` retain the original `s1` package and
tests from [golang/geo b8a198b](https://github.com/golang/geo/tree/b8a198b3c3177c46fe561c0de25393107c3e0124/s1)
and its included Apache-2.0 license.

The files under `upstream/leveldb-bloom/` retain Go LevelDB's unchanged
[Bloom package at 259d925](https://github.com/golang/leveldb/tree/259d9253d71996b7778a3efb4144fe4892342b18/bloom)
and its included [BSD license](upstream/leveldb-bloom/LICENSE).

The original Go sources in `upstream/strcase-v010/` and their generated Rust
counterparts are from [iancoleman/strcase v0.1.0](https://github.com/iancoleman/strcase/tree/23e9d4e5c09d4767bb6a4d9fdc49a9d548b70898)
and retain the [MIT license](upstream/strcase-v010/LICENSE).

The original GoSpooky source and tests in `upstream/go-spooky-ed3d087/`
and their generated Rust counterparts are based on
[dgryski/go-spooky ed3d087](https://github.com/dgryski/go-spooky/tree/ed3d087f40e29d80bfe4d9c1c1f2d4885eb1b82a)
and retain its [MIT license](upstream/go-spooky-ed3d087/LICENSE).


- [Original jackc/pgio source and tests](upstream/jackc-pgio-8d9c2a3/SOURCE.md)
  retain their [MIT license](upstream/jackc-pgio-8d9c2a3/LICENSE).
- [Original kirkegaard/go-rle package source](upstream/go-rle-a429ae7/SOURCE.md)
  retains its [MIT license](upstream/go-rle-a429ae7/LICENSE).

`upstream/go-piecewiselinear-4258271` contains the exact interpolation
fork and its original tests, used under its [MIT license](upstream/go-piecewiselinear-4258271/LICENSE).
The unchanged [Go 1.26.3 platform sources](upstream/go-stock-platform/SOURCE.md) and their generated Rust counterpart retain the [Go BSD license](licenses/go-1.26.3/LICENSE) and [patent grant](licenses/go-1.26.3/PATENTS).
- [Original smetrics source and tests at 39c47d93](https://github.com/xrash/smetrics/tree/39c47d93efbab0b20ae197bcf40c5f14df976a7b) retain their [MIT license](upstream/smetrics-39c47d93/LICENSE).

The [original Go-Glob package](https://github.com/ryanuber/go-glob/tree/51a8f68e6c24dc43f1e371749c89a267de4ebc53) in `upstream/go-glob-51a8f68` and its generated Rust retain the included [MIT license](upstream/go-glob-51a8f68/LICENSE).
- [Original pgx pgio package](upstream/jackc-pgx-pgio-e2af963/SOURCE.md) and its generated counterparts retain the [MIT license](upstream/jackc-pgx-pgio-e2af963/LICENSE).

- [Original min/max heap input](upstream/xeoncross-go-heap-8c0dc85/SOURCE.md) and its generated counterparts retain their [MIT license](upstream/xeoncross-go-heap-8c0dc85/LICENSE).
- `upstream/go-stock-godebugs` contains original Go 1.26.3 `internal/godebugs` files under the included Go BSD license and PATENTS notice.

- `upstream/dgryski-rendezvous-9f7001d` archives dgryski/go-rendezvous 9f7001d12a5f under its included MIT license.

- [Original TreeDB column kernels](docs/qualification/TREEDB-COLSIMD-REPLAY.md) and their generated Rust counterparts retain the [TreeDB MIT license](upstream/treedb-colsimd-22da8809/LICENSE).

The unchanged buffered ReaderAt implementation and tests in
`upstream/avvmoto-buf-readerat-a17c8cb` come from [avvmoto/buf-readerat at a17c8cb](https://github.com/avvmoto/buf-readerat/tree/a17c8cb89270182cddc7633ee61c5512292025bb),
under its included [MIT license](upstream/avvmoto-buf-readerat-a17c8cb/LICENSE).

The unchanged [natural v1.0.0 package](https://github.com/maruel/natural/tree/43ad3fe5fd87502a0672a9dc2e03d43987ca7617)
is archived in `upstream/natural-v100` under its included [Apache 2.0 license](upstream/natural-v100/LICENSE).
- [Original Go stringslite and generated Rust](docs/qualification/STOCK-STRINGSLITE-REPLAY.md) retain the included [Go BSD license](upstream/go-stock-stringslite/LICENSE) and [patent grant](upstream/go-stock-stringslite/PATENTS). The Rabin–Karp compatibility runtime implements the pinned Go bytealg polynomial semantics.

The Luno Workflow graph sources in `upstream/luno-graph-97e3cbb2` are redistributed under their [upstream license](upstream/luno-graph-97e3cbb2/LICENSE).

[Go by Example: Values](upstream/gobyexample-values-0383d41/SOURCE.md), including the mechanically adapted [generated Rust](generated/go-example-values), is attributed to Mark McGranaghan and retained under [CC BY 3.0 Unported](https://creativecommons.org/licenses/by/3.0/).

The complete [generated Sorting crate](generated/go-by-example-sorting) is a mechanical adaptation of [Go by Example: Sorting at `0383d41e`](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/sorting/sorting.go), attributed to Mark McGranaghan under [CC BY 3.0 Unported](https://creativecommons.org/licenses/by/3.0/) as documented in the [pinned upstream README](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/README.md#license).

The [generated String Functions crate](generated/go-by-example-string-functions) is a mechanical adaptation of [Go by Example: String Functions at `0383d41e`](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/string-functions/string-functions.go), attributed to Mark McGranaghan under [CC BY 3.0 Unported](https://creativecommons.org/licenses/by/3.0/) as stated in the [pinned upstream README](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/README.md#license). Generated Go simple casing table data carries the included Go BSD license and patent grant.

The [generated Variadic Functions crate](generated/go-by-example-variadic-functions) is a mechanical adaptation of [Go by Example: Variadic Functions at `0383d41e`](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/variadic-functions/variadic-functions.go), attributed to Mark McGranaghan and shared under [CC BY 3.0 Unported](https://creativecommons.org/licenses/by/3.0/) as stated in the [pinned upstream README](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/README.md#license).

The [generated Recursion crate](generated/go-by-example-recursion) is a mechanical adaptation of [Go by Example: Recursion at `0383d41e`](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/recursion/recursion.go), attributed to Mark McGranaghan under [CC BY 3.0 Unported](https://creativecommons.org/licenses/by/3.0/) as stated by the [pinned upstream README](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/README.md#license).

The [generated Slices crate (heap qualification)](generated/go-by-example-slices-heap) is a mechanical adaptation of [Go by Example: Slices at `0383d41e`](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/slices/slices.go), attributed to Mark McGranaghan under [CC BY 3.0 Unported](https://creativecommons.org/licenses/by/3.0/) as stated in the [pinned upstream README](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/README.md#license).

The [generated Strings and Runes crate](generated/go-by-example-strings-and-runes) is a mechanical adaptation of [Go by Example: Strings and Runes at `0383d41e`](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/strings-and-runes/strings-and-runes.go), attributed to Mark McGranaghan under [CC BY 3.0 Unported](https://creativecommons.org/licenses/by/3.0/) as stated in the [pinned upstream README](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/README.md#license). Go-derived Unicode print data carries the included [Go license](licenses/go-1.26.3/LICENSE) and [patent grant](licenses/go-1.26.3/PATENTS).

The measured Rust output and controls under [benchmarks/path/scoped-receiver-slot](benchmarks/path/scoped-receiver-slot) include adaptations of the unchanged Go 1.26.3 standard Path sources, under the included [Go BSD license](licenses/go-1.26.3/LICENSE) and [patent grant](licenses/go-1.26.3/PATENTS).

The [generated Errors crate](generated/go-by-example-errors) is a mechanical adaptation of [Go by Example: Errors at `0383d41e`](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/errors/errors.go), attributed to Mark McGranaghan under [CC BY 3.0 Unported](https://creativecommons.org/licenses/by/3.0/) as stated in the [pinned upstream README](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/README.md#license).

The [default generated Slices crate](generated/go-by-example-slices) is a mechanical adaptation of [Go by Example: Slices at `0383d41e`](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/slices/slices.go), attributed to Mark McGranaghan under [CC BY 3.0 Unported](https://creativecommons.org/licenses/by/3.0/) as stated in the [pinned upstream README](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/README.md#license).

The [original Structs witness](oracle/go-by-example-structs/proof/receipts/upstream/original-or-control.go.in) and [generated Structs crate](generated/go-by-example-structs) come from [Go by Example: Structs at `0383d41e`](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/structs/structs.go), attributed to Mark McGranaghan under [CC BY 3.0 Unported](https://creativecommons.org/licenses/by/3.0/) as stated in the [pinned upstream README](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/README.md#license). The Rust crate is a mechanical adaptation; the Go witness is unchanged.

The [paired Join benchmark Rust crates](benchmarks/strings-join-paired/native-crates) contain mechanically adapted Go 1.26.3 `cmd/internal/quoted` code in the flag workloads under the included [Go BSD license](licenses/go-1.26.3/LICENSE) and [patent grant](licenses/go-1.26.3/PATENTS).

The `generated/go-stock-bzip2-bit-reader` replay contains derived Rust for the
unchanged Go 1.26.3 `compress/bzip2/bit_reader.go`; its stock content and
native buffered-I/O support retain the [Go license](licenses/go-1.26.3/LICENSE)
and [patent grant](licenses/go-1.26.3/PATENTS).

The [unchanged TreeDB RaBitQ production replay](generated/treedb-rabitq-noinline)
derives from [TreeDB 22da8809](https://github.com/tree-db/treedb/tree/22da88099fea4148bbf2580222b52508132bce8b/internal/rabitq)
under its [MIT license](https://github.com/tree-db/treedb/blob/22da88099fea4148bbf2580222b52508132bce8b/LICENSE).
The emitted shortest decimal runtime retains Go's license and patent notice.
