# Exact-head parallel qualification

The integration owner commits the **combined** candidate locally before running checks.
Use the full ID of that commit, not a floating branch, a dirty compiler checkout,
or a compiler left by an earlier PR. This is a developer tool, not a CI gate.

    head=$(git rev-parse HEAD)
    python3 -I tooling/parallel/qualify_lane.py --repo . --head "$head" \
      --state /absolute/path/to/private-scratch --lane intmin -- \
      sh -ec 'bash scripts/verify/verify-test-only-command.sh "$RG_COMPILER" "$1"' sh \
      /absolute/path/to/gobyexample/examples/testing-and-benchmarking/main_test.go

Set PATH to pinned Linux amd64 Go 1.26.3 and native Rust 1.93.1 when the
verifier needs both. `--state` must be outside the repo on a local filesystem
with flock support. Distinct lanes may run concurrently. A lane gets its own
clean detached checkout, Go cache, module cache, Go temporaries, Cargo target
and scratch. Every lane at one head receives the same already-built
`RG_COMPILER`, `RG_COMPILER_SHA256`, and `RG_HEAD`. A lock covers initial
compiler publication and another serializes same-name lane commands. Dirty
integration inputs aren't implicitly included. The runner fetches only the exact
commit from the local source object database; a pin present only at
`FETCH_HEAD` in a shallow repository is supported without modifying source
refs or contacting its remote. The checked-out HEAD must be
detached, and every tracked file must match the commit's literal blob bytes
and executable bit, including under Git's autocrlf/clean and index shortcuts.
Repositories with tracked symlinks, submodules or unsupported modes are refused.
Lane checkout differences or a compiler hash mismatch fail closed. A preflight checks free space; there
are no disk quotas. Output and receipts belong in `$RG_LANE_SCRATCH`, not
in the checkout. Treat this as an isolation tool for trusted workers, not a
security boundary. Isolate distinct builder toolchains in separate state roots.

The pure-command benchmark is already implemented in
[`replay.py`](../../audits/go-by-example/README.md). For the default allowlist
use the following lane command in the same manner. The initial Go invocation
warms the per-lane oracle cache; a cold cache is not a failed translation.
The output directory must not already exist. Pass `--shard 1/2` and
`--shard 2/2` in two different lanes to split the same reviewed list.

    sh -ec '
      go build -p 2 -trimpath -ldflags="-s -w" fmt errors encoding/base64 strings unicode/utf8 path/filepath sort slices maps strconv
      python3 -I audits/go-by-example/replay.py "$1" "$RG_COMPILER" \
          "$RG_LANE_SCRATCH/result" --batch all --expect-compiler-sha "$RG_COMPILER_SHA256"
    ' sh /absolute/path/to/gobyexample

Standalone fixture/negative validation:

    python3 -I tooling/parallel/test_qualify_lane.py

The test runs two simultaneous lanes; it checks that a dirty source clone
cannot change the built program, different worktrees and caches are used,
the compiler is built only once, and bad refs, a changed checkout, and
tampered binaries are rejected. It probes an attached branch with the same
SHA, clean-looking CRLF materialization, and altered bytes hidden behind
assume-unchanged and skip-worktree flags.
