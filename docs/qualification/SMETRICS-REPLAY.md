# Unchanged smetrics library and tests

Rusty Gopher translates [xrash/smetrics at `39c47d93`](https://github.com/xrash/smetrics/tree/39c47d93efbab0b20ae197bcf40c5f14df976a7b), including all 14 original Go files (seven library files and seven test-package files). The sealed upstream Git tree is `1d0d0eb936ae80ba6d938d93a3f2616276414e6b`; its documents-only subtree has two PDFs and is not part of the archive or compilation. Every remaining original source, metadata and license blob is checked against this tree.

Reproduce from this checkout using pinned Linux/amd64 Go 1.26.3 and Rust 1.93.1:

```sh
./scripts/verify/verify-smetrics.sh
SMETRICS_REPLAY_OUT=/existing/parent/smetrics-proof ./scripts/verify/verify-smetrics.sh
```

The second invocation atomically exports full production and original test Rust crates, unchanged Go input and test receipts to a new directory. The verifier uses the explicit Go 1.26.3 heap-append profile. It generates the file-for-file output twice, then runs all seven original unit tests under both default test selection and explicit unit/examples selection, in Rust debug and release without Go on the runner's PATH. A separate production-only crate is called by an independent deterministic 4,096-case corpus covering all six public functions. It checks exact binary64 bits and byte strings, exact Hamming error text, malformed UTF-8, and differing lengths and edit costs. Rust output is compared byte-for-byte to the Go oracle. A Jaro result mutation must fail the unchanged Jaro and Jaro–Winkler tests. No performance comparison is made here.

Two features unlock real source shapes in this package:

- Literal increment and decrement of a plain builtin binary64 local, with Go's rounded increment. This does not include named values, addressed slots, global or indexed writes, generic specializations, or a generic float ABI.
- A private, constant, nonnil `[]*NamedFlatRecord` table can be represented by record values when every table use is a direct range in an unchanged selected test file, and every typed row use is a direct scalar field read. The loop clones only the current record; there is no per-row boxed pointer and the whole table is not cloned. Production use, identity, any row or field mutation, alias or address escape, closure capture, or unknown initialization cannot use this projected representation.

Newly admitted graphs retain whole-graph operand order and dynamic string-to-byte capacity guards. These narrowly proved representations are not support for arbitrary float expressions or mutable Go pointer slices.

The [string-range speed comparison](../../benchmarks/string-range/README.md)
includes original Go, baseline Rust, the iterator-only change, and the full
optimization on identical inputs. [Full generated Rust and original test
counterparts](../../generated/smetrics-index-range/) are checked on every replay.
