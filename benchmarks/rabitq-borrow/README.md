# RaBitQ scalar byte-leaf borrowing

The production Go inputs are unchanged TreeDB
`22da88099fea4148bbf2580222b52508132bce8b`. The benchmark calls the real
checked `Plan.ScoreEncoded` or the real encode/query/score chain; this is
not a whole-index benchmark. The compiler adds a private borrowed entry
only for an exact typed leaf and proven calls. Indirect and effectful
calls keep the owned ABI, and `Slice::get` still checks the index and
borrows the backing only to read the byte.

| Warm workload | Native Go | Before generated Rust | After generated Rust | Paired after / before |
|---|---:|---:|---:|---:|
| 128D checked scoring | 1.718 µs | 3.590 µs | 1.220 µs | 0.346× |
| 1536D checked scoring, code dimension 2048 | 24.327 µs | 52.015 µs | 16.960 µs | 0.326× |
| 16D encode/query/score | 0.935 µs | 2.858 µs | 2.758 µs | 0.964× |

The score arms improved in all 18 balanced order triplets. In this
specific Go comparison both score-only arms were also about 29–30% faster
than Go. The 16D full chain is a separate control (12/18 new Rust wins,
roughly flat), still almost three times Go. Go 1.26.3, Linux/amd64-v1,
one pinned CPU, uses explicit `-gcflags=all=-d=variablemakethreshold=0 -l`
(the same qualification profile as this existing production package).
Rust 1.93.1 release, Go-free. **No unqualified stock-Go performance claim.**

Setup (plan, slices, inputs, encoded data and query) is outside the
clock. Every row matches raw score and accumulated float bits, packed
data and query bytes, code count, and side metadata. The 128D driver uses
the pinned upstream reference benchmark's inputs and timed checked
calls; 1536D repeats its pattern as a scaling control; 16D is the upstream
preallocated warm-allocation workload's inputs and API sequence.

The separate 27 counted runs all report zero allocations and zero bytes
for Go, before Rust, and after Rust. The old scorer was spending CPU on
the two byte helper calls per bit, slice header copies, Rc updates and
dynamic checked reads, not allocating. Old 128D standalone `g_bitAt`
had 290/420 sampled PCs; the new helper inlines and has no standalone
samples. The new run concentrated in `ScoreCosine` (185/408) and
`ValidateQuery` (184/408). These are symbol-level indicators from
separate CPU-clock sampling, not precise instruction-time fractions.

The before executable's emitted source was independently regenerated
with actual main `ec01e6b4c567f1e4ba112ce3ad2f734f8ca99dc9` and found
byte-identical. The after Rust was freshly built from the actual
compiler, not the earlier generated-output experiment. The standalone
2026-12-19 capture was pinned to CPU 8 on the reported qualification
machine (AMD EPYC 9V74); the binary, compiler, and output digests are recorded below.

## Replay

Use both actual compilers against the same pinned TreeDB root:
`go2rust translate --source <TreeDB root> --package ./internal/rabitq
--tests omit --postprocess none --append-profile go1.26.3-linux-amd64-v1-heap-noinline
--out <fresh output>`. In a separate `treedb.dev` module, use
`score.go.in` as `main.go` with the unchanged two RaBitQ production files at
`internal/rabitq/`. Compile `go build -p 1 -buildvcs=false
'-gcflags=all=-d=variablemakethreshold=0 -l' -o <Go binary> .`.
In each emitted Rust tree place `native.rs` at `src/bin/replay.rs` and run
`cargo build --offline --locked --release --bin replay` with Go off PATH.
Then run `python3 compare.py --go <Go binary> --old <old Rust binary>
--new <new Rust binary> --cpu <allowed idle CPU> --out <new output>`.
The optional sampler is built by `cc -O2 -shared -fPIC
-o cpu_samples.so cpu_samples.c` and passed via `--sampler`; its own runs
are not timed observations. For Rust alloc diagnostics use
`rustc --edition=2021 -Copt-level=3 --cfg rabitq_alloc
--extern go2rust_output=<that release rlib> native.rs -o <counted binary>`
and invoke the distinct count binaries with `alloc` rather than `time`.
Go alloc counts come from MemStats; Rust counts successful allocation
requests (including realloc) and requested bytes, not live bytes.

## Qualification

The actual compiler with the source-only change had SHA256
`326227cbea18b860056fdc67f709337364190551d3b8beb68fedc855c9f7a2c2`,
source tree `8ef34bebdb5fbe83f8db01bf5ef5c80facbc14e8`. The benchmark driver
and archive data do not change compiler inputs. Baseline compiler SHA256
`156d7178216d02a9c839fcf6fa7357bbd6f1fbb368da842f6df62dbb51352f30`.

- Unchanged RaBitQ's existing 558 independent outputs match Go and both
  Go-free Rust profiles, and catches both the float-error formatting and spare-capacity mutants.
  Expected stdout SHA256 is `ff1d79153ecacae89467f707a572272e5efc16483ac9180813d0843d6d7468de`.
- All 26 escaped formatted-byte output/control rows still match both
  profiles, SHA256 `fb9a2a4299901b5c99e8325e7060a4b326e598d1c21a43697effe0e4e8c37de5`,
  and the ordinary profiles still atomically refuse the unsupported cases.
- Synthetic actual-emitter differential with owned baseline and new Rust
  debug/release matches Go on 2,050 rows, covering 2,048 alias/clip/field/
  effectful cases, an escaping view/lazy control, and six checked traps.
  See `oracle/borrowed-byte-leaf/`. This remains RaBitQ production-only
  qualification, not translation of its original Rust test suite.
- The historic #323 checked-in Rust archive remains unchanged. Its native
  verifier regenerates and checks output, rather than requiring today's
  emitter to preserve that historical source snapshot.
- Protected corpus check: tcp before/after compiler output matched all 15 files byte-for-byte; this was emission only.
- Go-Glob protected production-only emission check matched all 10 files old/new. The unit-examples export build was not replayable through the get-only cache; this is not a fresh Go-Glob suite claim.

The original host CSV capture hashes are in `capture.sha256`. Repository CSV
files differ from the captures only in normalized LF line endings: replayed
parsing produced exactly the same rows.
