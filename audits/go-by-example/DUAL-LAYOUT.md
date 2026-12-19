# Pinned Go-by-Example dual-layout contract

This is a separate regression runner, not a change to CI, compiler gates,
existing verifiers, or archived output. It compares an exact pre-change
compiler with an exact candidate, pinning both executable SHA-256 values:

```sh
python3 -IB audits/go-by-example/dual_layout.py \
  /local/gobyexample /pinned/baseline/go2rust /pinned/candidate/go2rust /new/scratch \
  --baseline-sha256 BASELINE_DIGEST --candidate-sha256 CANDIDATE_DIGEST \
  --jobs 5 --native arrays,for,hello-world --mutant-check for
```

Use Go 1.26.3 linux/amd64; optional native comparisons also require Rust
1.93.1 x86-64 Linux GNU. Put output and caches outside both source checkouts.
The upstream content comes from the frozen commit and its indexed Git blobs,
not whatever is checked out. No fetch is required or allowed. `--profile
heap` is another explicit 85-row run, not mixed into the default counts.

For each exact source file and hashed auxiliary asset, in private scratch:

- Reference default versus candidate default, then candidate explicit
  legacy, must have identical status, exact generated paths/bytes and exact
  diagnostic structure. Only the per-case source/output paths embedded in
  **diagnostics** are standardized. Generated data is never normalized.
- Candidate readable emitted twice against different absolute Go input
  paths is similarly compared. An admitted readable crate must keep the
  exact native file manifest and agree with its readable sidecar. Rejected
  cases must publish no artifact and carry a structured stable reason.
- `--native` is optional and uses the checked-in pure exact-transcript
  allowlist. It compiles and runs the original Go command, removes both Go
  source copies, then compiles and runs the accepted Rust layouts in debug
  and release with no Go in PATH. Program status, stdout and stderr must
  match exactly. Counts are separate; emission alone does not imply a
  native build or execution. Unsupported readable cases can still yield
  qualified legacy native comparisons.
- `--mutant-check` deliberately changes one Rust counterpart inside a
  disposable **copy** of a readable crate. It must fail the same tree
  comparison on that exact file. Original Go inputs and real outputs are
  never mutated.

`summary.json` records case counts, compiler and toolchain identities,
failures, caught mutations, and wall seconds. `results.jsonl` contains
per-case legacy/readable hashes or normalized refusal details and optional
native transcript hashes. Temporary case trees are removed, so the 85-row
sweep does not retain 425 crates. The runner is for trusted compiler
binaries and is not an OS-level sandbox.

The historical fixed 27 package cohort is separate. It needs profile- and
test-root-aware verification, including readable manifest resolution for
selected original Rust tests. Do not combine that denominator with the 85
examples or reuse the historic package results as a baseline for new code.
