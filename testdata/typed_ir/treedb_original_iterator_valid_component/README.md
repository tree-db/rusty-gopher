# Original Iterator generated observation and owned-copy components

The maintained checked-source compiler candidates cover three real methods from the pinned original TreeDB `internal/tree.Iterator`: `Valid`, `KeyCopy`, and `ValueCopy`. They are emitted at their actual original source counterpart `src/go/internal/tree/iterator.rs`, with explicit typed caller boundaries. This is a bounded component, not the whole original application or an activated archive/owner transaction.

- `Valid` uses a separate same-live-owner bool/error-nil snapshot. Internal handwritten validity guards remain unchanged.
- `KeyCopy` shares the checked sample/nil/spread-append grammar with `ValueCopy`; the original `UnsafeKey` direct getter is independently checked, with a valid-only explicit hand snapshot. No borrowed view escapes.
- `ValueCopy` has the same checked upper copy grammar, but its original `UnsafeValue` lower is explicitly **mutable** (`parent_read_child_write`). Its lazy implementation remains handwritten; actual valid-only read bytes are sampled and owned within the exclusive checked borrow. No general error identity, invalid cursor, escaping view, or lifecycle/Close parity.

## Qualified actual evidence

- [Source-author and hand/candidate physical custody](https://github.com/tree-db/rusty-gopher/pull/1547): 17 checked source rows, 13 prior ABI joins, eight original hand-source assets, other source rows nonactivated.
- [Original Valid compile-only](https://github.com/tree-db/rusty-gopher/pull/1558) and [distinct two-live-cursor native/Go-free Rust debug and release](https://github.com/tree-db/rusty-gopher/pull/1567): actual generated `invoke`, same-parent distinct children, exact four guarded rows, unchanged database. Generated counterpart 1332 B SHA-256 `a78359fcc869a172c97b0e244c2ffa4aba8289ea2e08fff85656bc91cb9e86c7`.
- [Actual KeyCopy native/Go-free Rust debug and release](https://github.com/tree-db/rusty-gopher/pull/1586): actual nil destination alpha/0000 length 10 capacity 16; sufficient preallocation length 3 capacity 24 reused backing (length 10), caller alias and tail preserved, independent old saved copies after cursor moves to alpha/0001. Exact joined counterpart 4275 B SHA-256 `1726588d4ef73ca6e819f1e7968203927d868cdae7f34700b08c50dde202adb6`, exact stderr SHA-256 `474e05fb4bd6cc7915684f4378ad0662e581d02aa16e4d8110143a60ec491f35`.
- [Actual ValueCopy mutable-lower native/Go-free Rust debug and release](https://github.com/tree-db/rusty-gopher/pull/1595): inline 10/cap 16, compressible 500/cap 512, binary 512 into a fresh sufficient caller backing cap 1024, exact alias/tail and independently saved copies. Native selected **non-nil adequate empty destination reuse** (nil destination stays nil; nonnil len 0 cap 1024 shares caller backing). All six guarded observations equal in three profiles, unchanged DB. Exact joined counterpart 6845 B SHA-256 `f6869ebfc9e6c8103557cff844b07f01a5d685058fd0285b97ace904af72e4c8`, exact stderr SHA-256 `f9bf7bb3f8890bc2cec98ba48d883330c25af69bc1606716db21cf8a2d0e46cb`. The actual work directory included spaces. Both Rust profiles linked 14 component sources and 50 actual copied MinLZ source prerequisites in their own dep-info. No old Valid or KeyCopy application is invoked by ValueCopy.

These are component observations under the exact pinned inputs and lower boundaries, not a performance or full TreeDB translation claim. Ordinary tests exercise checked-source and pure custody controls. The expensive historical application witnesses are not automatically replayed.

## Explicit opt-in fresh qualification

Use a clean tracked compiler checkout, isolated Linux/amd64 Go 1.26.3/v1, CGO disabled, and Rust 1.93.1. Supply fresh absolute canonical locations outside the compiler checkout for each chosen command: `REPO`, `ORIGINAL`, `MINLZ`, unused `OVERLAY`, `COMPILE_WORK`, `COMPILE_PROOF`, `LIVE_WORK`, and an unused `SOURCE_JSON` file. No inherited Cargo config/workspace in build ancestors. Native and Rust subprocesses have explicit checked tool paths; Rust qualification PATH excludes Go.

The pinned original TreeDB commit is `2981ed978647a4c197912596e2581eec663cd9fd`, tree `71db458e2a0bdf346cfcc62423a7fa4d40a7d608`, `go.mod` Git blob `01d10380cb96f256d108836a4a5dce102752068d`, `go.sum` Git blob `fe7fef4db2959524b6e3cd89c721a31c540924ea`. MinLZ commit `46b55a4e86b79c6a11a69af23345277524996004`, tree `b6980d45264f6c9950c6780bcb576e6d26f6fa07`. Dependency locks are freshly authored, not historically reconstructed. The copy qualification checks the actual 164 pinned MinLZ blobs and its eight workspace manifests, then binds actual Cargo metadata/source dependency files to that copy. SDK byte growth uses the independently verified exact stock Go size-class source.

Set `COMPONENT` to `valid`, `keycopy`, or `valuecopy` for the chosen source/qualification. Use a separate original checkout per complete live invocation. Each live driver removes the exact temporary neutral selector before its own new native build.

```sh
set -euo pipefail
export GOENV=off GOWORK=off GOTOOLCHAIN=local GOOS=linux GOARCH=amd64
export GOAMD64=v1 CGO_ENABLED=0 GOFLAGS='' GOEXPERIMENT='' GOPRIVATE=''
export GONOPROXY=none GOVCS='*:off'
cd "$ORIGINAL"
test -z "$(git status --porcelain --untracked-files=all)"
```

For a distinct **KeyCopy** run only, capture the direct checked original source receipt before creating the neutral author selector:

```sh
GOPROXY=https://proxy.golang.org GOSUMDB=sum.golang.org go list -mod=readonly -deps ./internal/tree >/dev/null
cd "$REPO"
GOPROXY=off GOSUMDB=off RUSTY_GOPHER_ORIGINAL_KEY_COPY_SOURCE="$ORIGINAL" \
  go test -count=1 -json ./internal/compiler -run '^TestTypedIRActualOriginalIteratorKeyCopySource$' | tee "$SOURCE_JSON"
cd "$ORIGINAL"
```

All three components reauthenticate the original source and exact prior hand/owner source profile, without running any application. For **ValueCopy**, set the explicit flag below so the actual fresh source author also returns the checked mutable-lower receipt and preserved KeyCopy source receipt, only after final source custody and atomic publication:

```sh
mkdir cmd/rustygopher_source_author_valid
printf 'package main\n\nimport "treedb.dev/readonly"\n\nvar _ = readonly.Open\n\nfunc main() {}\n' > cmd/rustygopher_source_author_valid/main.go
GOPROXY=https://proxy.golang.org GOSUMDB=sum.golang.org go list -mod=readonly -deps ./cmd/rustygopher_source_author_valid >/dev/null
export GOPROXY=off GOSUMDB=off
cd "$REPO"
export RUSTY_GOPHER_ORIGINAL_VALID_FRESH_SOURCE="$ORIGINAL"
export RUSTY_GOPHER_ORIGINAL_VALID_FRESH_PROOF="$OVERLAY"
if [ "$COMPONENT" = valuecopy ]; then
  export RUSTY_GOPHER_ORIGINAL_VALUE_COPY_CHECKED_SOURCE=1
  go test -count=1 -json ./internal/compiler -run '^TestTypedIRActualOriginalIteratorValidFreshSourceProfile$' | tee "$SOURCE_JSON"
else
  unset RUSTY_GOPHER_ORIGINAL_VALUE_COPY_CHECKED_SOURCE
  go test -count=1 -v ./internal/compiler -run '^TestTypedIRActualOriginalIteratorValidFreshSourceProfile$'
fi
```

The pure standalone path/custody self-test (`--check-toml-paths`) has no Go dependency. The separate Go-enabled pure module path roundtrip (`--check-go-module-path`) is invoked explicitly under the ordinary Go test profile. With an actual source overlay already available, compile-only (no execution):

```sh
python3 -IB scripts/verify/qualify-original-valid-source-owner-compile.py \
  --repo "$REPO" --overlay "$OVERLAY" --minlz "$MINLZ" \
  --work "$COMPILE_WORK" --proof "$COMPILE_PROOF"
```

### Immutable synthetic input for explicit live probes

`WRITER_ARCHIVE` is the existing approved synthetic input archive (not an executable to replay), 23,347,868 bytes SHA-256 `90b15a64a47f676f4ae3be940fef336cb9b2964acbdbce39c5e725b89998a9c6`, [artifact 17790590179](https://github.com/tree-db/rusty-gopher/actions/runs/51638777680/artifacts/17790590179), expiring 2027-01-07. If unavailable, stop; do not regenerate, substitute, or execute an old writer. The drivers extract only the exact database members and required metadata. All 597 synthetic reference values and physical database pins were independently inspected in [#1571](https://github.com/tree-db/rusty-gopher/pull/1571); deterministic DB-only compressed archive metadata was measured in [#1579](https://github.com/tree-db/rusty-gopher/pull/1579), but no durable database payload has been published. A future supported transfer must fully verify gzip EOF/trailer before publication.

For one explicitly chosen component, invoke its live driver; do not rerun old witnesses merely for a newer source change:

```sh
# Valid:
python3 -IB scripts/verify/qualify-original-valid-invoke-pair-live.py \
  --repo "$REPO" --original "$ORIGINAL" --overlay "$OVERLAY" \
  --minlz "$MINLZ" --writer "$WRITER_ARCHIVE" --work "$LIVE_WORK"
# KeyCopy (requires its earlier clean-checkout SOURCE_JSON):
python3 -IB scripts/verify/qualify-original-key-copy-live.py \
  --repo "$REPO" --original "$ORIGINAL" --overlay "$OVERLAY" \
  --minlz "$MINLZ" --writer "$WRITER_ARCHIVE" --source-json "$SOURCE_JSON" --work "$LIVE_WORK"
# ValueCopy (requires the actual fresh author SOURCE_JSON containing both
# post-publication candidate receipts; an actual spaced work path was used):
python3 -IB scripts/verify/qualify-original-value-copy-live.py \
  --repo "$REPO" --original "$ORIGINAL" --overlay "$OVERLAY" \
  --minlz "$MINLZ" --writer "$WRITER_ARCHIVE" --source-json "$SOURCE_JSON" --work "$LIVE_WORK"
```

Fresh native Go must succeed and match explicit allowed observations before any Rust application build/run. ValueCopy uses the observed native empty descriptor, not a guessed one, to select its exact Rust transcript. Rust debug/release are fresh and locked/offline. Physical inputs, authored source bytes, separate hand assets, actual compiler-linked prerequisites, exact output/status, and database invariants are retained as proof metadata. No old executable, invalid cursor, after-Close state, escaped borrowed view, arbitrary Go allocator, original error identity, or full owner/application activation is covered.
