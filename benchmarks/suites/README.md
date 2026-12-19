# Compare several generated workloads on the same two compiler revisions

From a Linux/amd64 checkout containing the two published commits, using Python 3.12+, Go 1.26.3 and Rust 1.93.1:

```sh
python3 -IB benchmarks/tools/sweep.py run \
  --repo . --plan benchmarks/suites/perf-131-158.json --out /tmp/rg-sweep-new
python3 -IB benchmarks/tools/sweep.py verify \
  --repo . --plan benchmarks/suites/perf-131-158.json --out /tmp/rg-sweep-new
python3 -IB benchmarks/tools/test_sweep.py
```

The output directory **must not already exist**. The first command unpacks both exact Git trees in private temporary directories, builds both compiler binaries with the original options for each source layout, and runs the chosen original harnesses **from the later tree** sequentially on one allowed CPU. Each harness supplies its own native Go baseline, deterministic generated Rust before/after, input checksums and separate allocation-count runs. The plan pins distinct commits/trees, Go/Rust versions, input manifests and run counts; this historical plan also locks the exact measured pair of compiler binary hashes. An unexpected binary, missing baseline, unsupported source, changed input, or failed program is an error, never a speedup. The runner neither installs dependencies nor adds CI. A cold compiler cache can require several minutes; memory-backed `TMPDIR` is optional.

`verify` does not start benchmark programs. It checks exact source identities, binary pair and hardware consistency across workloads, the actual captured original Go bytes and exact benchmark drivers, full generated crate digests, and all planned rows, counts, checksums and medians using the existing paired checker. It also recomputes the case-by-case effect ledger and refuses stale saved effects or incomplete runs. It does **not** authenticate the physical measurements or certify semantic correctness independently of package tests. The complete generated Rust for every workload is in `receipts/<workload>/before/` and `after/`; source snapshots, CSVs and compiler provenance accompany it. `effects.json` reports each case separately, without blending different units or imposing a speed threshold. Keep raw results that were flat or slower.

For new comparisons, copy the plan, choose full commit and tree IDs and pick existing workload drivers at the later tree. The supported driver formats are `app-plan` (single-app scale plan) and the older `pgx-append` (target append count); other schemas must be added deliberately. Timing rounds are a multiple of six for the three-lane counterbalance. Choose the cases **before** measuring. The optional top-level `compiler_sha256` and per-case `generated_sha256` locks are intended for exact historical reproduction; for a new compiler/toolchain comparison, omit or replace those locks in a **new** plan and retain the new build provenance. The historical Go/Rust versions are exact, not minimums.

An offline checkout can have identical source trees but different commit metadata. Only in this case use `--before-source <full-local-commit>` and/or `--after-source <full-local-commit>`: the runner still mandates equality to the plan's exact Git trees and records both published and local commit identities. Verification needs Git objects for those trees and their pinned commits or corresponding recorded surrogates. The suite-only patch has no changes to generated-code lowering.


Frozen endpoint evidence: [the #131 Git commit object](https://api.github.com/repos/tree-db/rusty-gopher/git/commits/5d326dad1f28123003d10853555fd9140ebbfbe8) names tree `7a45a870fd74d6e9182424baf701caf0c8bc042a`; [the #158 Git commit object](https://api.github.com/repos/tree-db/rusty-gopher/git/commits/399c1e0e7338259685672416b5b62ae20938b577) names tree `0fe63d41fa0a86331f0ec519fd38a6d5da696711`. The reporter distinguishes a canonical commit object found and checked in this clone from an exact tree checked only through a locally available surrogate. Checking the latter alone does not verify the canonical commit label.

The stored source witness is explicitly `canonical-commit` or `local-tree-surrogate`. In another clone the checker reports which commit objects are actually available. A stored surrogate absent in that clone must already be named in the trusted plan and is reported as unverified there; the real tree must exist. From a verified archive run `python3 -IB benchmarks/tools/test_sweep_archive.py --repo . --plan benchmarks/suites/perf-131-158.json --out /path/to/extracted-archive` for optional negative probes on a temporary copy. No timing required.
