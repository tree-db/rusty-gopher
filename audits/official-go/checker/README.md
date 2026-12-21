# Official Go checker/spec diagnostic boundary

Work item: [#394](https://github.com/tree-db/rusty-gopher/issues/394)
under [official-corpus tracker #390](https://github.com/tree-db/rusty-gopher/issues/390).
This is not [the 85 Go by Example lessons](https://github.com/tree-db/rusty-gopher/issues/189),
nor the official `testdir` runtime runner, stock stdlib runtime suites, or a claim
that Rust independently implements any of these type-checking decisions.

`inventory.json` freezes thirteen originals under the Go 1.26.3 source commit
`2dc996f71b0ebafb77e64433e58333e049488a3c` and verifies their raw bytes,
Git blobs, harness and specification bytes. It maps each original to the
relevant original spec section. The official `go/types` `TestCheck`, `TestSpec` and
`TestFixedbugs` enter their own fixture code with the original source directives.
They check diagnostic positions, substring and regular-expression expectations,
and unexpected/omitted errors themselves. No `types2` tolerance substitution.

Seven unchanged negative programs are also sent through the actual Rusty Gopher
CLI. Each must refuse before output creation with an anchored stock Go loader
diagnostic (source basename, position and message). The boundary verifier
compares the complete CLI detail to an independent stock Go build, ignoring
only its single trailing newline. It also pins meaningful source positions,
including direct vs. promoted pointer-receiver expressions in
`check/methodsets.go` and **both** positions in the receiver redeclaration
in `fixedbugs/issue51503.go`. The stock build's diagnostic count limit is
not the complete `go/types` checker. It rejects wrong-file output, missing expected positions,
unrelated loader failures, or a published destination. Four originals keep
their language/alias/build directives in the native checker only, since
standard translation today does not replicate those exact harness controls.
The official checker's acceptance alone is not a Go→Rust compile-only pass.

Two unchanged positive `TestFixedbugs` originals also build in stock Go
and pass through the real CLI into native Rust libraries:

- `fixedbugs/issue26390.go`: a pointer receiver returning an alias of its
  own named record.
- `fixedbugs/issue61486.go`: a single-argument `min(1 << s)` with a
  runtime `uint` shift count. The mapped Rust leaf retains an `i64` shift
  with a width check instead of dropping the blank-named function body.

Both Go-free Rust profiles produce archives after the Go inputs are
removed. Both profiles also reject a deliberately broken copy of each
mapped leaf, proving that the library build actually includes the file.
No fixture code is executed, including the emitted shift function. These
are compile-only checks, not general alias/method/ABI, shift edge-case,
or runtime-equivalence claims.

Use an **already built compiler**, with stock Go 1.26.3 (Linux amd64-v1) and
its full source distribution in `GOROOT`, plus pinned native Rust 1.93.1.
Both referee and CLI run offline,
with isolated temporary modules and safe pinned selections:

```sh
go2rust=$(realpath /path/to/go2rust)
digest=$(sha256sum "$go2rust" | cut -d' ' -f1)
python3 -IB audits/official-go/checker/replay.py "$go2rust" "$digest" /new/scratch/report
python3 -IB audits/official-go/checker/test_replay.py
```

Report artifacts: exact compiler and inventory digests, stock `go test -json`
events, raw CLI streams, source-tagged outcomes and separate counts for checker obligations, CLI
refusal boundaries, and actual Rust compile-only passes. Temporary
source/build directories are removed. No Go benchmark or emitted Rust program
is executed in this lane. Inputs are read from installed pinned upstream sources;
nothing is copied into the repository. Go sources are BSD-licensed by
[The Go Authors](https://github.com/golang/go/blob/2dc996f71b0ebafb77e64433e58333e049488a3c/LICENSE).
