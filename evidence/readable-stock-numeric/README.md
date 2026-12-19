# Readable Rust for unchanged Go Jump Consistent Hash

The pinned [complete Go production package](../../upstream/go-jump-ba001c3)
at dgryski/go-jump `ba001c3ffce0e68cf0b1bb7780dee8e9f45f7786`
now translates under `--rust-layout readable --tests omit`. The resulting
[one-file counterpart](generated/src/ported/jump.rs) exports
`hash(key: u64, num_buckets: i64) -> i32`, with ordinary typed names. Neither the Go
algorithm nor Rust numeric lowering has changed. The previous readable compiler
(`7431bf9`, #327 PR head) refused unchanged `jump.go:19:13`.
Legacy Jump output and all four checked baseline readability/legacy fixture
trees (command, library, prime, legacy) remained byte-identical.

The readable layout now admits a checked `float64` conversion expression
if it either has an exact folded Go value or is one of the existing pinned
stock signed/unsigned integer-to-binary64 sets `{int,int64,uint,uint64}`.
The numeric lowerer evaluates the operand once and handles the return to
integer under the same Go 1.26.3 Linux/amd64 v1 profile. The existing
conversion receipt and traps still apply. This change does not turn on
binary32, floating locals or signatures, generics, or arbitrary adapters.

The 8,352 reference and 1,536 disjoint held-out Jump rows were byte-identical
between native Go and Go-free native Rust 1.93.1 in both debug and release.
A positive control shadows the conversion temporary's obvious Go spelling
and confirms that a side-effecting input is evaluated once. All four
valid-Go controls refused atomically. Changing truncation to ceiling in
the generated Rust causes a mismatch. The two original correctness tests
also pass in Go and twice in **legacy** native Rust. They are **not**
admitted under readable mode, because the full original test file includes
an adapter import and aggregate/callback code outside the readable profile.
No benchmark timing, general float coverage, or Go by Example increase is claimed.

Reproduce on the pinned Linux/amd64 tools:

```sh
./verify-readable-stock-numeric.sh /path/to/compiler /new/output /optional/pr327-compiler
(cd /new/output && sha256sum -c /path/to/PAIRED.sha256)
```

The optional baseline binary checks the archived first refusal and legacy
byte equality. The generated source in this directory is unedited and
can be compared with the fresh output's `generated/`.

Integrated replay: repeated against the control-flow cleanup in #328 with
compiler SHA-256 `42ea8fb8b8170e1130d395a461bce089a5265fd6160940eb8fc92c86ef0c8403`.
Both archived SHA-256 lists matched the fresh run and the exact old refusal
was unchanged. Compiler vet and tests also passed.

The same combined change routes ordinary and terminal-panic command
entrypoints and benchmark harness names through shared package, source-module,
and typed member resolution. It does not add readable benchmark support.
The full combined compiler (`319cf15f53ffe604fada6961dcefdea8d3a5f04e5a0944338a7f4d7b834b556d`)
passed the unchanged Enums terminal-output verifier, nine original go-varint
tests and two benchmark replay workloads (8,196 exact outputs per Rust
profile, no timing claim), the cross-package naming check with two original
test roots, and the full numeric replay. Generated and paired numeric
receipts match again on the combined tree.
