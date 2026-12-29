# Original TreeDB selected-leaf query: generated dependency chain

This directory retains the compact public result of [the original TreeDB lower-query experiment](https://github.com/tree-db/rusty-gopher/pull/2295). It is evidence, not compiler implementation or a whole-database claim.

## Actual result

The unchanged original TreeDB source is `2981ed978647a4c197912596e2581eec663cd9fd`. A real selected leaf from the frozen original writer fixture was queried through the handwritten storage reader boundary. The original native Go reference was retained privately. The final generated Rust debug and release executions both matched all 14 native reference rows and the independent physically decoded sorted-key oracle. Every one of three reached generated BlockGeneric calls and five reached generated sharedPrefixLen calls returned its generated result. The five shared-prefix calls were each checked against an independent byte-by-byte oracle and observed descriptor/backing snapshots.

| Exact per-mode observations | Count |
| --- | ---: |
| Native reference query rows matched | 14 |
| Generated BlockWithMeta | 14 |
| Generated BlockGeneric | 3 |
| Generated sharedPrefixLen | 5 |
| BlockWithMeta getUint16At cuts | 186 |
| BlockGeneric getUint16At cuts | 88 |
| compare / direct BE64 / compose | 14 / 12 / 73 |
| Nested BE16 / BE32 / BE64 | 7 / 0 / 0 |
| Live error cuts (both generated roots) | 0 / 0 |
| Linked local / MinLZ Rust sources | 38 / 50 |

The historical native measurement found two mismatches against earlier guessed labels, but zero mismatches against the independently decoded actual leaf keys. Those guesses are not current native/Rust mismatches: all 14 current rows match the measured native and decoded reference. The previous generated-fallback real14 already matched all rows. The final composition replaced only the reached handwritten sharedPrefixLen answer and preserved the same exact aggregate counters. Handwritten storage and initialization remain; real14 did not reach a live error. Separate actual synthetic19 qualification of the original BlockGeneric established its bounded corruption/error behavior, not a general error-identity claim. The independent original sharedPrefixLen69 ordinary native/Rust test is a distinct earlier receipt, not a rerun during the real14 composition.

This is the actual [final dedicated job](https://github.com/tree-db/rusty-gopher/actions/runs/52443497953/job/162232125321), commit `3f725bfef1dee2a862cce7ed220496645ec1b48a`. The exact final normal qualification completed all 25 checks (six successful and nineteen intentionally skipped), with 1,274 first-party Go test roots passed and zero skipped/failing roots ([Core A](https://github.com/tree-db/rusty-gopher/actions/runs/52443497732/job/162232054096)). The source and ABI extraction for sharedPrefixLen used the protected compiler at `35fb0441809f1d769c5dd72b43832343517c67e3`, built with Go 1.26.3 on macOS. Source-only emission passed with actual Linux/amd64 target metadata; no Linux native or Rust program ran on the Mac. The actual hosted Linux real14 Rust execution is the runtime evidence. The separately retained ordinary counterpart and manifests document the extraction without substituting a hand translation.

## What is retained here

- The six exact public output files of the final actual run: compact result, complete linked-source custody, final adapter, two generated shared-prefix source modules, and the actual Cargo lock.
- The five exact public ordinary source-extraction files under `ordinary-source/`.
- [REPRODUCTION.json](REPRODUCTION.json), the immutable source-origin and hash roster for all 38 linked local Rust sources, the pinned dependency/build inputs, exact historical workflow/driver references, and the separate fresh-private recipe.

The full development sequence and qualification scaffolding remain accessible at [the exact historical feature commit](https://github.com/tree-db/rusty-gopher/tree/3f725bfef1dee2a862cce7ed220496645ec1b48a) and its historical PR. This directory does not import those frozen experimental workflows into the active compiler test matrix.

## Reproduce without conflating old and new evidence

1. Authenticate every immutable source reference in REPRODUCTION.json and reconstitute the public source roster. Check all 38 linked source hashes, exact namespace relocation inverses, hand reader extension/inventory transformations, and the deterministic module list. Use the exact pinned lock before any vendoring. The linked source files do not require old public Actions ZIPs.
2. The historical exact driver additionally requires two **private**, fixed-ID inputs: the writer fixture expires January 7, 2027 at 17:56:53 UTC; the native reference expires January 11 at 03:56:57 UTC. Those historical archives, raw pages, query bytes and transcripts are not stored here. A successful historical run is not a promise that the artifacts can be acquired after expiry.
3. After expiry, authenticate the separately pinned writer/native producer source and create a new owner-only private fixture and independent reference. The new fixture/oracle must acquire new custody, and the old fixed-ID/digest gates must not be bypassed to pretend it is the historical fixture. The fresh-private recipe is specified but **not executed** by this compact evidence. Its actual result, including any mismatches, belongs in a separate newly measured receipt.

No compiler, native writer, historical native14, original 69-row helper or prior synthetic workload was replayed in the final generated composition. It reuses the private historical inputs only. No performance comparison, whole-application coverage or universal correctness claim is made.
