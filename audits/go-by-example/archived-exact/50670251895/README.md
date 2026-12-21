# Historical 34/85 exact default command receipts

This is **historical** execution evidence, not a current compiler result. The 34
originals ran in one extended qualification run against the same compiler.
The four receipt files are storage partitions of that one artifact, not
separate CI jobs or executions. The 85-lesson denominator is unchanged.

- GitHub Actions run [50670251895](https://github.com/tree-db/rusty-gopher/actions/runs/50670251895),
  attempt 1, [artifact 17384136502](https://github.com/tree-db/rusty-gopher/actions/runs/50670251895/artifacts/17384136502).
- Verified artifact ZIP SHA-256: `cf5510e888384cdb5e1cc50f2580a896209004266fc1113793407e1b0ee93f15`.
  The ZIP itself is not stored here.
- Tested compiler commit `b712518f1c093eef30f3aa43006e63788e57eaa0`, tree
  `5efb4eea3c4605c3393ab890a08a1dfc34ec925f`; merged commit
  `488ef8b06476d806662a3ba898a0e46e3a2762da` has the same tree.
- Compiler SHA-256: `43da8c795bfb3347bd79fbeaa5ffdbd0ae8d68519c4ca61990d1a7a0785a0ac6`.
  The compiler binary is not stored here.
- Original source: [Go by Example, pinned upstream](https://github.com/mmcgrana/gobyexample/tree/0383d41ee84bd75e07cd5603944af1613477f421),
  copyright Mark McGranaghan, [CC BY 3.0 Unported](https://creativecommons.org/licenses/by/3.0/).
  The receipt records encode the original source and raw streams without altering their bytes.

Each receipt is limited to pinned original default no-input commands with zero
exit status and raw byte-exact split stdout/stderr in Go and Go-free Rust debug
and release. Heap-profile, build-only and checked-other-way evidence are not
part of this archive. To treat these as historical receipts in the full report,
supply each file with `--archived-exact`, not `--current`.

```sh
(cd audits/go-by-example/archived-exact/50670251895/ && sha256sum --check SHA256SUMS)
python3 -IB tooling/ci/tutorial_full_report.py \
  --references audits/go-by-example/executed-evidence.json \
  --archived-exact audits/go-by-example/archived-exact/50670251895/receipt-01.json \
  --archived-exact audits/go-by-example/archived-exact/50670251895/receipt-02.json \
  --archived-exact audits/go-by-example/archived-exact/50670251895/receipt-03.json \
  --archived-exact audits/go-by-example/archived-exact/50670251895/receipt-04.json
```
