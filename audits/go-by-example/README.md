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

The replay runner automatically selects the checkout-owned approved Cargo
graph helper. Dependency-free Rust projects still use the same direct
Rust compiler route without a Cargo cache. For a generated project using
the already approved locked SHA256 dependency graph, explicitly supply a
freshly verified offline cache. Prepare that one pinned cache separately
from replay, with the pinned toolchain and the exact repository checkout:

    scratch=$(mktemp -d)
    python3 -IB tooling/ci/approved_cargo_graphs.py "$PWD" "$scratch/approved-cargo"
    RG_GBE_APPROVED_CARGO_CACHE="$scratch/approved-cargo" \
      python3 -I audits/go-by-example/replay.py \
      /path/to/gobyexample /path/to/go2rust "$scratch/out"

The separate cache preparation can acquire only the approved pinned
registry graph. Replay itself never downloads dependencies; it verifies
the explicitly supplied cache and invokes Cargo offline and locked when
that graph is admitted. Unknown graphs or missing/invalid caches remain
explicit native-build failures, not raw Rust compiler fallbacks.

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
directory is a Git commit. The snapshot must also include the selected
packages' assets listed in `auxiliary-index.json`, if any. File Paths only
exercises lexical operations on strings; Embed Directive consumes original
build-time assets, not native filesystem inputs at runtime. Each case builds
the original Go reference, removes its isolated source and asset copies,
and checks native Rust with no Go on PATH. No compiler is rebuilt; the Go
reference
build uses a dry preflight to refuse dependency compilation; point
`GOCACHE` at a suitably warmed cache, or explicitly pass an existing trusted
local read-through command via `RG_GBE_BATCH_GOCACHEPROG`. No toolchain or
package downloads are needed.

Output is `results.jsonl`, `summary.json`, and raw go/debug/release stdout
and stderr under `transcripts/`. Batch receipts also record the selected
auxiliary asset Git blob IDs and SHA-256 digests. Generated source hashes
are recorded when
native validation is reached; use `--retain-generated` to keep the complete
emitted Rust crates too. Temporary builds are removed before the next
lesson. This command checks whole-lesson behavior, not every variant of
each Go feature, and does not modify the frozen 85-lesson audit above.
