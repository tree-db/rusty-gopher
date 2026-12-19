# Fixed 27 package audit at merged #331

| Frozen cohort | Whole production builds | Complete original unit / stdout-example suites |
| --- | ---: | ---: |
| Stock Go 1.26.3 | 7/16 | 3/16 |
| TreeDB `22da8809` | 3/11 | 2/11 |
| **Total** | **10/27** | **5/27** |

The 34 named original roots across the successful suites passed independently in
native Go and Go-free Rust debug and release. Production columns mean both native
Rust builds passed; this audit does not claim paired API output for entire packages.
All 54 translation rows ended in emission or an atomic compiler refusal. There
were no missing dependencies, timed-out or otherwise unclassified rows.

This is the frozen **explicit heap** cohort, not ordinary default append or a
percentage of the Go language. The TSV's `default` applies to build tags.
`internal/jsonsimd` is the frozen `purego` exception. The successful RaBitQ
production qualification in #323 uses the separate explicit **no-inline**
profile; it is not credited here. RaBitQ is the only changed first refusal
versus the #308 baseline: the float-diagnostic blocker became a required
no-inline profile. The cohort totals did not move.

The candidate replay used a different executable digest and had the same
admission rows. This receipt is from a complete independent rerun using the
compiler rebuilt from actual merged main `48c836e4`, not a rebased candidate
receipt. Exact inputs, compiler and tool hashes, rows and passing names are
in [summary.json](summary.json), [admission.tsv](admission.tsv),
[native.tsv](native.tsv), and [original-roots.tsv](original-roots.tsv).

## Replay

Provide an existing warm Go build cache, an offline module cache populated
against the pinned TreeDB `go.sum`, a clean checkout of TreeDB
`22da88099fea4148bbf2580222b52508132bce8b`, and the Go/Rust tools listed in the
summary on PATH. Build the compiler from the exact Rusty Gopher source pin
with `CGO_ENABLED=0 GOAMD64=v1 go build -p 2 -trimpath -buildvcs=false`.

```sh
GOMODCACHE=/verified/module-cache python3 -I audits/fixed-27/replay.py \
  --compiler /path/to/go2rust --compiler-ref 48c836e42bc2209f42bbf79a3c2ef818eb6b4a1e \
  --expected-compiler-sha 6b9a9b5e052dba1c53c4d5eac9c7af6ee837808362aa8dce364fd4935be4c58b \
  --treedb /pinned/treedb --go-cache /warm/go-build-cache \
  --native --translate-timeout 140 --native-timeout 180 --out /new/output
```

The replay validates the frozen membership manifests, starts Cargo with
Go absent from PATH, verifies all emitted original root input hashes, and
keeps raw logs outside this repository. Entirely new emitted suites are
reported separately until their execution has been inspected. No generated
Rust crates or compiled binaries are checked into this audit.
