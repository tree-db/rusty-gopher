# Historical coverage artifacts, December 22 and 28, 2026

These are immutable archival copies of three previously published GitHub Actions artifacts, not new runs. The exact original ZIP bytes are encoded in JSON envelopes rather than checked-in `.zip` files; this preserves the original SHA-256, avoids repacking, and follows the repository's archival JSON convention. Each `archive_base64_chunks` field is one base64 stream when concatenated in order. No extracted payload is duplicated here.

| Cohort | Original job / artifact | Executed compiler revision | Results |
| --- | --- | --- | --- |
| Go by Example, main, Dec 22 | [Job 158120216967](https://github.com/tree-db/rusty-gopher/actions/runs/51194066497/job/158120216967), [artifact 17605026533](https://github.com/tree-db/rusty-gopher/actions/runs/51194066497/artifacts/17605026533) | `d8c5808f0e74289a974f4eecde2f58234c352f4f` | 85 unchanged programs, 80 admitted/built, 43 distinct exact default-profile executions. The two heap-profile rows repeat default-profile lessons. |
| Fixed stock and TreeDB packages, Dec 22 | [Job 158120216064](https://github.com/tree-db/rusty-gopher/actions/runs/51194066497/job/158120216064), [artifact 17605900276](https://github.com/tree-db/rusty-gopher/actions/runs/51194066497/artifacts/17605900276) | `d8c5808f0e74289a974f4eecde2f58234c352f4f` | 27 selected packages, 10 production builds, 5 complete original suites, 34 paired original roots. Explicit heap profile. |
| Four selected official Go testdir manifests, Dec 28 PR candidate | [Job 161478132706](https://github.com/tree-db/rusty-gopher/actions/runs/52218341614/job/161478132706), [artifact 18019461394](https://github.com/tree-db/rusty-gopher/actions/runs/52218341614/artifacts/18019461394) | Synthetic merge `9523a53c35360a4c16658a29f4bc2447b48239f5` (workflow head `27ce9a732c57f8c854b965f56169ef7d3617bb6c`) | 36 selected attempts, 35 distinct cases after deduplicating `range.go`; 21 matched debug/release and 14 distinct refusals. |

Do not treat these figures as current main coverage, or combine denominators across cohorts. The selected testdir subset is not the entire Go compiler test suite. Tutorial upstream is `0383d41ee84bd75e07cd5603944af1613477f421`. Official Go SDK is Go 1.26.3, upstream `2dc996f71b0ebafb77e64433e58333e049488a3c`. Collectively, the original archives retain build manifests, transcripts and diagnostic results. The four testdir summary files are `cohort/summary.json`, `supplement/summary.json`, `value-semantics/primary/summary.json`, and `value-semantics/function-values/summary.json`.

Run the local archival verifier (no Go/Rust builds or network operations):

```sh
python3 audits/archived-coverage-receipts/2026-12-22-and-28/verify.py
```

To recover the exact original ZIPs into a new directory, pass `--restore-dir <directory>`. The verifier checks the hard-pinned original sizes/SHA-256, ZIP CRCs, member counts, the historical compiler revision, and the recorded distinct cohort counts. It never executes archived code. Original artifact links may expire, but the stored envelope reconstructs the identical bytes.
