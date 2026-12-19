# Generated Rust versus native Go: godebug/diff

Benchmark unchanged `github.com/kylelemons/godebug/diff` at
`9ff306d4fbead574800b66369df5b6144732d58e`. Use
`evidence/godebug-diff-original-tests/original` to reconstruct the pinned
Go module. Verify the blob IDs in `pinned-source.json`:
`diff.go` 200e596c6259ba24a604703fec507808a9dc43d2,
`diff_test.go` 1426eceb8b207c1b418861fb4839a38077bdd2aa,
`go.mod` 92e0120032a7fb0fc7cb292417fc771a0e3eb44c.
The original tests are not part of the timing hot loop.

- **near**: 56–68 lines of source-like text, three localized changes.
- **unrelated**: disjoint short documents, 36–48 vs. 39–51 lines.
- **multiline**: 76–106 lines with recurring anchors, mixed unchanged,
  inserted/deleted, and replaced lines, including blank lines.
- **identical**: 120–159 lines, no edits (important control).
- **binary**: untimed controls for nil/non-nil-empty chunk inputs,
  NUL, malformed UTF-8, repeated lines, and trailing blank lines.

`Diff` includes line split, the edit algorithm, and output formatting.
`DiffChunks` starts with already-split line arrays and does not render.
A reported number is one call over the designated dataset distribution
(four input pairs cycled), not throughput on arbitrary files. Inspect both
APIs to distinguish a format speedup from an edit-loop speedup.

## Build, then run in one isolated CPU window

Source recipe; do not run on the shared builder without an authorized
window, warm preflight, and enough scratch. Use Go 1.26.3 Linux amd64/v1
and Rust 1.93.1 Linux x86_64 as in the original qualification. Record exact
old/new compiler SHAs, all profiles (including whether Go was built
without `-trimpath`), selected CPU, and any version/environment shifts.

1. Stage fresh module directories, preserving exact relative Go files.
   On the stock Go side only, put `main.go.in` at `cmd/bench/main.go`
   and build `go build -o go-app ./cmd/bench` under the stock profile
   (`GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOFLAGS= GOEXPERIMENT=`,
   no compatibility overrides). No external modules needed.
2. Translate the separate untouched module using each exact compiler:
   `go2rust translate --source MOD --package ./diff --tests unit-examples --postprocess none --out RUST_CRATE`.
   Run unchanged upstream tests separately and preserve verification.
3. Put `main.rs.in` at `src/bin/diff_perf.rs` inside each emitted
   crate, without modifying any transpiled code. Use Cargo offline locked
   with linker-only (Go-free) PATH. Build the debug checker and release
   timing endpoint with **unset** `RG_COUNT_ALLOC`; build an additional
   release allocation endpoint with `RG_COUNT_ALLOC=1` and a separate
   Cargo target directory. Save the binaries separately. Rust's timed
   allocator branch compiles out; allocations are counted only by the
   dedicated Rust allocator endpoint. Go uses the same native binary,
   with `ReadMemStats` called only in its separate allocation mode.
4. Run `python3 -I run.py run NEW_EVIDENCE --cpu CORE --go GO_APP --go-profile PROFILE --rust-profile PROFILE --old-debug OLD_DEBUG --old-time OLD_TIME --old-alloc OLD_ALLOC`.
   Add all of `--new-debug NEW_DEBUG --new-time NEW_TIME --new-alloc NEW_ALLOC`
   for an optimization comparison. Choose one otherwise idle allowed CPU.
   Do not compare sample latency against results from an earlier run.

For each corpus, raw Go and Go-free Rust debug/release must first match
byte-for-byte: returned formatted strings, complete ordered chunks and
their member bytes, nilness, lengths and capacities. Common raw evidence
and per-endpoint SHA256 are saved. A mismatch aborts before timings;
never normalize it. Inputs and target binaries are prepared outside
the timed sections; a lightweight length accumulator is checked across
all samples, not used as a substitute for raw parity. Twelve
counterbalanced latency rounds (each engine order exactly balanced
within each workload/API) and six separate allocation rounds report
absolute native Go and generated Rust medians/IQRs and paired Rust
ratios. Alloc events are Go runtime Mallocs versus Rust successful
allocations/reallocations, and Go TotalAlloc versus Rust wrapper
requested bytes; these definitions are not interchangeable heap peaks.
