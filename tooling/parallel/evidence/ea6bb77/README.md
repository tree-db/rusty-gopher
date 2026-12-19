# Exact fixed-cohort Rusty Gopher coverage

- Compiler/source intent: GitHub main `ea6bb77bc5866db1da19044a94982c3b056d640f` (#308), Git tree `7d9803cb6411e60969b45add185f36710ccfd386`, shared executable SHA-256 `dc79838c47eafe86094c847705029317b98e795387a92efbee5ad29811ff2ce3`. All replays used the same executable in isolated worktrees and temporary/output roots. Retries of previously blocked rows reused the initial retry's Go cache to avoid repeating cold builds.
- Exact historical 27 packages: 16 stock Go 1.26.3 linux/amd64-v1 and 11 TreeDB from `22da88099fea4148bbf2580222b52508132bce8b` (Git tree `07f100a365fbdf1bf106cbba77f6626e318b99c3`). The recovered #169 ZIP SHA-256 was `104658f64048da4841d97d8760c3eeb373a181ade83aae5d549e46593f7ac5c8`; internal SHA256SUMS verified. Frozen manifest SHA-256s (stock, TreeDB): `8f43652916b27476875783cd367e468d350155fbf38df8886343512800913c94`, `169930a276cd444cee313e57901e7777515062d55b0303ccd2ebef333d0bd96e`.
- The legacy harness always uses explicit heap append semantics. The term `default` in its TSV refers to build tags, not default append. TreeDB `internal/jsonsimd` is the frozen `purego` exception. It is not an added or substituted package.
- Fresh production: **10/27** unchanged packages compiled in Go-free Rust 1.93.1 debug and release (7/16 stock, 3/11 TreeDB), no change from #169. This is compile qualification, not independent output equivalence for library APIs. Zero dependency-unknown production rows after targeted replay with 24 downloaded module zip and mod sums independently checked against frozen TreeDB `go.sum`.
- Fresh full original tests and stdout examples: **5/27** packages (3 stock, 2 TreeDB), up from 4 at #169. The exact same 34 roots passed in original Go, Go-free generated Rust debug, and Rust release: ascii85 9, Hex 18, go/version 3, strictjson 1, jsonsimd 3 (purego). A cold, fully seeded retry timed out for `engine/db`'s test mode; the separate warm-cache retry gave a concrete refusal on its dependency's assembly. The timeout remains in the earlier-attempts table and is not counted as a refusal. All 54 final admission rows are definitive; no dependency or timeout unknowns remain. The original benchmark entry points were not part of unit/example parity.
- Separate **default append** profile on those same 16 stock packages: 4/16 production builds (math/bits, path, ascii85, go/version), 1/16 full original suite (go/version). Hex requires the explicit heap profile for observable slices.Grow capacity. Not a regression against the heap-run counts.
- Separate upstream Go by Example commit `0383d41ee84bd75e07cd5603944af1613477f421`: **21/21** whitelisted default pure commands matched actual native Go exit/stdout/stderr in both Rust modes, plus both named original roots in the distinct test-only lesson. This is not a fresh full 85-case audit or a throughput benchmark.

## Reproduce

Use `qualify_lane.py` with a clean source object for the full compiler SHA
above, an empty scratch root, pinned Go 1.26.3 and native Rust 1.93.1. For
dependencies evaluate only public module zips recorded in
[`verified-modules.tsv`](verified-modules.tsv) using Go's standard proxy and
checksum service; confirm the Go download JSON's `Sum` and `GoModSum`
against the immutable TreeDB commit's `go.sum`. The tables preserve
earlier dependency failures and timeouts separately rather than counting
them as immediate compiler refusals. No modules or tool binaries are vendored.

Within each lane use `GOENV=off GOWORK=off GOFLAGS= GOTOOLCHAIN=local
GOMAXPROCS=1 CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v1
GOPROXY=off`. The package lists are the byte-exact
[`frozen-stock.tsv`](frozen-stock.tsv) and
[`frozen-treedb.tsv`](frozen-treedb.tsv) from the historical measurement. For each package use both `mode=omit` and
`mode=unit-examples`. Example command from the lane's shell:

```sh
"$RG_COMPILER" translate --source "$(go env GOROOT)/src" --stock-stdlib \
  --package ./encoding/hex --tests "$mode" \
  --append-profile go1.26.3-linux-amd64-v1-heap \
  --postprocess none --out "$new_scratch"
```

For stock `encoding/base64` add `--stdlib-dependency internal/byteorder`;
for `go/version` add `--stdlib-dependency internal/gover`. For TreeDB omit
`--stock-stdlib` and use the pinned checkout as the source; for just
`internal/jsonsimd` set `GOFLAGS=-tags=purego` and choose append profile
`go1.26.3-linux-amd64-v1-heap-purego`. For the separate stock-default
table omit `--append-profile` entirely. On each admitted crate run both
`cargo test --lib --offline --locked` and its `--release` equivalent with
no Go on PATH, and compare the selected Go roots in the translation ledger
to the exact passing names reported by Rust. Production rows check the
crate builds and have no original roots. The native Go comparison used
`go test -count=1 -gcflags=all=-d=variablemakethreshold=0 -run '^(Test|Example)' -v`
on the five passing packages, with `-tags=purego` for `internal/jsonsimd`.
The two final admission variants and the native Go and Rust receipts are
adjacent to this document.

Historical comparison: the #169-era receipt (compiler commit dc78eb0c4b494e4f69b72578628b732d51983f7d, Git tree da15a26e28f2c3833ae610c858013f844e872420) used
the same frozen manifests and served as the initial scorecard. The new
evidence is anchored to [#308
main](https://github.com/tree-db/rusty-gopher/commit/ea6bb77bc5866db1da19044a94982c3b056d640f).
