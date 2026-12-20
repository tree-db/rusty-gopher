# Rusty Gopher on Go by Example

**Six of the 85 unchanged lessons translated, built as native Rust, and
matched Go byte-for-byte on stdout and stderr, with exit status 0:**
For, Functions, Hello World, If/Else, Multiple Return Values, and Variables.

This is the complete
[Go by Example index at 0383d41e](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples.txt)
against Rusty Gopher [#187](https://github.com/tree-db/rusty-gopher/pull/187).
Every example was attempted on the default profile. This is whole-lesson
coverage, not a percentage of Go syntax. The other 79 yielded 77 explicit
compiler refusals, one Go toolchain/load error, and one test-only command
shape failure. No timeouts, infrastructure failures, or partial artifacts
are included in that denominator. Unsupported imports were the first
diagnostic in 43 cases. A first rejection does not diagnose every feature
in the same program.

Some illustrative first blockers:

- Arrays reached a fixed-array formatting/value-type restriction.
- Methods reached an unsupported pointer-receiver call.
- Closures reached unsupported function values; Generics reached the
  public generic function restriction.
- Channels hit unsupported channel creation or types, apart from lessons
  that stopped at an unsupported import first.

Upstream Testing and Benchmarking is already an original test file,
with no command main. Both original Go tests pass (five subtests).
Rusty Gopher's unit-examples scope refuses the missing command main;
explicit file selection separately refuses the mixed BenchmarkIntMin
root. No benchmark was run. The default Go 1.26.3 toolchain filters
encoding/json/v2; enabling GOEXPERIMENT=jsonv2 resolves that preflight
and reveals a separate compiler refusal for the v2 import. Neither is
claimed as native coverage.

## Replay

Use an existing local Git checkout of Go by Example that contains the
pinned commit and an existing Rusty Gopher executable. The audit reads
immutable Git blobs and does not clone, install tools, or alter either
checkout. The website's enclosing module has different tooling
dependencies and declares Go 1.27.4; only the unchanged lesson sources
and their original embed sidecars are copied into isolated standalone
Go 1.26.3 test modules. No upstream program source is redistributed here.

From the Rusty Gopher repo root, with pinned Go 1.26.3 and Rust 1.93.1
on Linux/amd64:

    scratch=$(mktemp -d)
    python3 -I audits/go-by-example/replay.py \
      /path/to/gobyexample /path/to/go2rust "$scratch/out"

Results are written beneath that new directory. Only the six audited
deterministic programs are whitelisted for execution, with timeouts and
a private environment. Network, server, file, process, and indefinite
workloads were not executed. Compare a replay's admission and native
JSONL files against the checked-in results.jsonl; compiler and source
provenance are in provenance.json. Timing is not part of this audit.

## Batch replay for reviewed pure commands

Use the same local upstream commit and one already-built, qualified compiler.
To recheck selected unchanged lessons on stock Go against native Rust debug
and release in one pass:

    python3 -I audits/go-by-example/replay.py \
      /path/to/gobyexample /path/to/go2rust /new/scratch/output \
      --batch arrays,errors,maps --expect-compiler-sha <verified SHA-256>

Use `--batch all` for the whole checked-in list, `--shard 1/2` (or
`2/2`) to partition the sorted selection across workers with separate output
directories, or `--batch-plan` to see the selection without invoking the
toolchains. Use `--profile heap` expressly when verifying that append
profile; its wins do not count toward stock-default coverage. A refused
translation, cache miss, build error or runtime difference is a separate
outcome, not a pass or a reason to broaden the allowlist.

This runner executes **only** the named original programs in
`batch-safe-run.txt`, with their Git blob identities verified. It does not
run examples that print unordered map iteration or nondeterministic pointers, host-opt-in
Constants, tests, networking, process, OS or file-I/O examples. Those need
their own admission and oracle, not blanket output normalization. If only
the existing materialized 85-lesson corpus is available, use
`--pinned-snapshot`: the runner compares the full Go file inventory and
selected Git blob IDs to the pinned index instead of asserting the local
directory is a Git commit. File
Paths only exercises lexical operations on strings. Each case builds the
original Go reference, removes its isolated source copies and then checks
native Rust with no Go on PATH. No compiler is rebuilt, and the Go reference
build uses a dry preflight to refuse dependency compilation; point
`GOCACHE` at a suitably warmed cache, or explicitly pass an existing trusted
local read-through command via `RG_GBE_BATCH_GOCACHEPROG`. No toolchain or
package downloads are needed.

Output is `results.jsonl`, `summary.json`, and raw go/debug/release stdout
and stderr under `transcripts/`. Generated source hashes are recorded when
native validation is reached; use `--retain-generated` to keep the complete
emitted Rust crates too. Temporary builds are removed before the next
lesson. This command checks whole-lesson behavior, not every variant of
each Go feature, and does not modify the frozen 85-lesson audit above.

## Exact input-aware replay

The default exact-output batch can run the unchanged Channels, Channel
Buffering and Channel Directions commands. Each has a unique output even
when its implementation uses a real worker, so no schedule normalization is
applied. This is not a claim about all channel schedules or APIs.

The input-aware check runs the unchanged Embed Directive and Line Filters
commands, separately from the fixed 85-example census, pure batch and any
causal-concurrency audit:

    python3 -IB audits/go-by-example/replay-inputs.py \
      /path/to/gobyexample /path/to/go2rust COMPILER_SHA256 /new/scratch/report

Embed Directive uses the three exact auxiliary Git blobs and verifies the
real stderr transcript. Line Filters has four external inputs, including
CRLF, an unterminated final line, Unicode and invalid bytes, and the real
token-size failure after an already emitted line. A streaming case observes
the first output line before sending the rest of stdin and EOF.

The same authenticated compiler emits both programs. Original source and
assets are removed before the Go and Go-free Rust binaries run. The
`input-exact/` qualification artifact records raw stdout, stderr and one
verbatim `stdin.bin` per lesson/case, including the empty Embed input. The
case-to-file manifest binds each input to its byte length, SHA-256 and chunk
lengths. The two chunks of the streaming case straddle its observed first
stdout line. The union verifies the archived bytes against the fixed workloads
and all three profiles' receipts, not merely the receipt digests. Five input
cases do not mean five new lessons; this check does not change the cohort.

The derived `runtime-union.json` counts unique original lesson IDs across
the exact no-input and exact input-aware buckets. It accepts a separate,
validated same-run causal report via `--causal-counts` when present. It does
not count build-only rows, heap-opt-in cases, historical runs or five
input variants as five different originals.

## Separate schedule-aware replay

Extended qualification also runs the unchanged Channel Synchronization, WaitGroups,
and Worker Pools lessons two times each in Go and Go-free Rust debug and release,
using the exact same default compiler as the broad and pure batches. The verifier
checks causal edges, complete worker/job identities and real waits. The
receipt times the first byte and newline of each worker line; Channel
Synchronization separately records its complete opening prefix, first
following byte and newline. Each observation has a monotonic read time and
preceding observed-empty pipe bound. The delay is measured to the first
visible completion byte, not its newline. Worker Pools also checks the
necessary shared FIFO condition: a job number cannot exceed the number
already completed plus the three workers. This does not require concurrent
workers to print their starts in numerical order. It allows 20 ms of read tolerance and 50 ms on the independent
empty-pipe lower bound. Process duration alone is not sufficient. The oracle does not
require Go and Rust to choose the same interleaving. Archive files are under
`behavior/`, with raw streams and per-trial input, compiler and oracle receipts.

The report retains the fixed 85-original build census. The independently
validated causal bucket is included in the final `runtime-union.json` beside
the two exact-output buckets, counted by set union with the same compiler.
`counts.json` also preserves the causal provenance and the partial no-input
exact + causal view. Neither chart claims new compiler capabilities. Opt-in,
build-only and historical runs are excluded from the runtime union.
