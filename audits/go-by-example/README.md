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
