# Go by Example build-only refresh at #319

[Exact main compiler b728bb0](https://github.com/tree-db/rusty-gopher/commit/b728bb0d5a26b9b9d180b87b8552f648a03a13aa)
on the same [85 unchanged lessons](https://github.com/mmcgrana/gobyexample/tree/0383d41ee84bd75e07cd5603944af1613477f421)
as [#316](https://github.com/tree-db/rusty-gopher/pull/316). The
[per-lesson ledger](ledger.tsv) records every original source blob and
raw Go SHA-256. All match the #316 inputs exactly.

**75 translated and built** as native Go and Go-free Rust debug. **Epoch**
was the only changed admission row; nine lessons still refuse and JSON v2
still fails to load under the pinned Go build constraints. No program or
test was executed by the full sweep; this is not a count of runtime parity.
There is no new release-build claim for that sweep.

A separate run against this compiler used the
[unchanged Epoch verifier](../../../verify-gbe-ambient-epoch.py):
14 timezone environments, 126 exact transition and epoch rows per Rust
profile, and seven fail-closed controls per profile. Native Go was the
reference; the paired Debug/Release runs used Go-free PATH. This is
the only behavioral recheck here.

To replay use the source and toolchain pins in [summary.json](summary.json).
Materialize the indexed upstream `examples/` Git blobs as `upstream/examples/`
next to the pinned `audit.py` and `source-index.json`, install the usual
`native-tools/` linker-tool symlinks, and **omit** `safe-run.txt` entirely
to ensure the generic `verify` mode only builds. Run in a new scratch
directory with one built compiler:

```sh
python3 -I audit.py admit "$compiler" refresh
python3 -I audit.py verify "$compiler" refresh
```

Run the focused Epoch verifier separately from the Rusty Gopher checkout
with the same compiler and an existing verified Go by Example checkout.
No binaries, caches or upstream sources are included in this evidence.
