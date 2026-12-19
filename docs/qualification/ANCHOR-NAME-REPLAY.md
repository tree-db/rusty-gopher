# Real application package with checked Rust std adapters

The complete [shurcooL/sanitized_anchor_name v1.0.0](https://github.com/shurcooL/sanitized_anchor_name/tree/7bfe4c7ecddb3666a94b053b422cdd8f5aaa3615)
root library and its two unchanged stdout Examples are in
[`upstream/anchor-name-v100`](../../upstream/anchor-name-v100). The deterministic
compiler translates both original Go files into their own Rust files in the
[complete generated Cargo crate](../../generated/anchor-name). It does not translate
Go's `unicode` or `fmt` packages and the output needs neither Go nor registry
crates to build or run.

```sh
./scripts/verify/verify-anchor-name.sh
```

The library still supplies the anchor algorithm and the original tests still
supply their own expected stdout. The only new adapters target authentic,
directly typed `unicode.IsLetter`, `unicode.IsNumber`, and `unicode.ToLower`.
They use Rust's binary search and ASCII helpers plus checked compatibility
data from Go 1.26.3 / Unicode 15.0.0. Using `char::is_alphabetic` or full
`char::to_lowercase` directly would change behavior: U+0345 is not a Go Letter,
U+00B2 is a Go Number, and Go's simple lowercase maps U+0130 to one `i` rather
than two scalars. The compiler requires the five exact active Go `unicode`
production source files, not merely a version string, and fingerprints each
emitted table. The crate's
[`go2rust-unicode-rune.json`](../../generated/anchor-name/go2rust-unicode-rune.json)
records those inputs and generated range counts. The existing formatter handles
the two Examples; no Rust formatting crate is required.

The full verifier runs the unmodified Examples natively in Go and in Go-free
Rust debug and release, uses both original file hashes and a deterministic
production-only/test generation check, and compares 1,114,627 signed rune
records and 4,620 mixed malformed/valid byte strings per native profile.
Each rune record checks both classifications, simple lowercase and the actual
translated `Create` result. The rune sweep includes every Unicode scalar,
surrogate values, nearby illegal signed values and both i32 extremes. A mutant
that loses superscript two is caught by a one-row whole-application check.
A local package merely named `unicode` still translates as its own code rather
than accidentally getting an adapter; operation ordering, changed library
source, an added Go file, and hidden build settings have atomic refusal tests.

`--quick` skips only the exhaustive rune tape, not the original Examples or
mixed-input parity, provenance controls or mutant. Replays use the pinned
Go heap append profile (`-gcflags=all=-d=variablemakethreshold=0`), not an
allocation-count or performance claim. Go-free Rust is built against its own
stdlib and compiler-emitted Go compatibility behavior. A second positional
compiler can verify the unchanged source fails before the new adapters.
