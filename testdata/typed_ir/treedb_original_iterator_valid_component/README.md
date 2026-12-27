# Original Iterator.Valid: generated declaration and explicit handwritten snapshot

This component replaces exactly the checked original `(*internal/tree.Iterator).Valid` declaration in a candidate physical source roster. It does not activate the full archived owned-resource profile, reader/factory, or an application. The original generated Go counterpart and the separate handwritten read-only same-live-owner scalar/error-nil snapshot have distinct typed ABI receipts. Internal handwritten cursor validity guards remain unchanged.

## Qualified evidence

- Original TreeDB: commit `2981ed978647a4c197912596e2581eec663cd9fd`, tree `71db458e2a0bdf346cfcc62423a7fa4d40a7d608`, Go 1.26.3 linux/amd64/v1, CGO off.
- [Fresh actual source author and physical overlay](https://github.com/tree-db/rusty-gopher/pull/1547): 17 checked declared rows, 13 prior ABI joins, 16 other source rows nonactivated.
- [Compile-only](https://github.com/tree-db/rusty-gopher/pull/1558): fresh locked debug/release compiler/linker, never executed; independent source and dependency evidence.
- [Distinct two-live-cursor witness](https://github.com/tree-db/rusty-gopher/pull/1567): native Go first, then Go-free locked Rust debug/release; actual generated `original_valid::invoke` on two same-parent distinct live cursors, explicit handwritten Next and Seek. All three exited 0, stdout empty, exact stderr:
  ```
  initial true true true true
  next-left false true true true
  seek-left true true true true
  next-right true true false true
  ```
  Four columns respectively left Valid/error nil and right Valid/error nil. Database unchanged (11 files/4 directories). Generated counterpart 1332 bytes, SHA-256 `a78359fcc869a172c97b0e244c2ffa4aba8289ea2e08fff85656bc91cb9e86c7`. The historical evidence is not replayed by ordinary tests.

## Explicit opt-in fresh qualification

Do not use a historical executable or re-run the original writer. Run from a clean tracked compiler checkout in an isolated Linux/amd64 toolchain environment with Go 1.26.3 and the repository's pinned Rust toolchain. Supply fresh absolute canonical directories outside the compiler checkout, with no inherited workspace or Cargo configs. The current hand source inventory and original declaration/ABI pins are verified by the scripts. The actual prior qualification route is also documented by the frozen #1567 workflow.

Prepare the original read-only source checkout at the pinned TreeDB commit and a separate MinLZ checkout at commit `46b55a4e86b79c6a11a69af23345277524996004`. Verify the original tree and `go.mod`/ `go.sum` Git blobs `01d10380cb96f256d108836a4a5dce102752068d` / `fe7fef4db2959524b6e3cd89c721a31c540924ea`. Set shell variables `REPO`, `ORIGINAL`, `MINLZ`, and unused absolute canonical paths `OVERLAY`, `COMPILE_WORK`, `COMPILE_PROOF`, `LIVE_WORK`. These are caller-provided paths, not downloaded executable inputs. Use one fresh disposable original checkout for each full qualification; the live script removes the neutral selector before building its fresh native probe.

```sh
export GOENV=off GOWORK=off GOTOOLCHAIN=local GOOS=linux GOARCH=amd64
export GOAMD64=v1 CGO_ENABLED=0 GOFLAGS='' GOEXPERIMENT='' GOPRIVATE=''
export GONOPROXY=none GOVCS='*:off'
cd "$ORIGINAL"
test -z "$(git status --porcelain --untracked-files=all)"
mkdir cmd/rustygopher_source_author_valid
printf 'package main\n\nimport "treedb.dev/readonly"\n\nvar _ = readonly.Open\n\nfunc main() {}\n' > cmd/rustygopher_source_author_valid/main.go
GOPROXY=https://proxy.golang.org GOSUMDB=sum.golang.org go list -mod=readonly -deps ./cmd/rustygopher_source_author_valid >/dev/null
export GOPROXY=off GOSUMDB=off
cd "$REPO"
RUSTY_GOPHER_ORIGINAL_VALID_FRESH_SOURCE="$ORIGINAL" \
RUSTY_GOPHER_ORIGINAL_VALID_FRESH_PROOF="$OVERLAY" \
go test -count=1 -v ./internal/compiler -run '^TestTypedIRActualOriginalIteratorValidFreshSourceProfile$'
python3 -IB scripts/verify/qualify-original-valid-source-owner-compile.py \
  --repo "$REPO" --overlay "$OVERLAY" --minlz "$MINLZ" \
  --work "$COMPILE_WORK" --proof "$COMPILE_PROOF"
```

The compile command acquires and verifies a fresh locked/vendored Rust dependency set, and uses offline locked debug/release compilation only. Distinct live qualification is explicit and not part of default CI. Its `WRITER_ARCHIVE` input must be the authorized immutable synthetic archive, 23,347,868 bytes, SHA-256 `90b15a64a47f676f4ae3be940fef336cb9b2964acbdbce39c5e725b89998a9c6`; [historical artifact 17790590179](https://github.com/tree-db/rusty-gopher/actions/runs/51638777680/artifacts/17790590179), which currently expires 2027-01-07. If unavailable, stop; do not regenerate or substitute a writer output. Durable DB-only retention is tracked separately. The driver extracts only the required DB input and metadata and verifies its exact freeze.

```sh
python3 -IB scripts/verify/qualify-original-valid-invoke-pair-live.py \
  --repo "$REPO" --original "$ORIGINAL" --overlay "$OVERLAY" \
  --minlz "$MINLZ" --writer "$WRITER_ARCHIVE" --work "$LIVE_WORK"
```

The ordinary Go tests exercise the reusable checked-source renderer and promotion controls; original-source diagnostics require the explicit opt-in environment. The scripts are maintained reproducibility tools, not a new default runtime grant. Existing [compile-custody review limitations](https://github.com/tree-db/rusty-gopher/pull/1558) are open: directly pin/copy every actual MinLZ source/dependency byte and reject inherited ancestor Cargo config or workspace manifests in the next functional qualification. The historical compile/live evidence was obtained under the stated pinned hosted profile; the current driver does not establish those extra custody guarantees. No after-Close, error-identity, full iterator, general hand factory, original application, or unrestricted owner activation is claimed.
