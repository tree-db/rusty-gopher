# Continuous integration

**Required check name: `Compiler and generated Rust`** (workflow `Rusty Gopher CI`). Runs on every pull request, push to `main`, and merge queue entry. Updating a PR supersedes its old run. The full check runs even for docs-only changes; there is no filtered required check left pending or silently skipped. This repository defines the check. Making it a GitHub merge requirement is an independent administrator setting; these workflows do not change repository rules or claim enforcement.

Core uses three concurrent jobs. The first runs first-party Go build, vet and tests, followed by an assigned replay group; the other two build the same pinned translator and run the remaining groups. Each uses the exact event source and preserves its original replay, checkout and archive steps. The required check aggregates all three results and verifies matching commit, tree and compiler SHA; any missing, skipped, cancelled, stale, or failing shard cannot produce a passing aggregate. The archive names are unchanged; inspect the three shard jobs for detailed replay status.

`tooling/ci/core_shard_topology.json` records the reviewed original and new step inventories. The Core job verifies the installed workflow against it.

For how to attribute and handle an existing finding without waiving a required check, see [Review triage](review-triage.md).

### Official originals

`Official Go originals and generated Rust` remains the check name for the existing path-filtered Official workflow. One job preserves the fixed manifests and archive; a second runs the required original and supplemental replays. A third runs only when a prior same-repository branch selector or manual opt-in selects at least one stock scope. That separation gives the optional original suites their own job budget without changing any existing test, proof predicate, archive name, or retention rule. The standalone probe-only manual mode is unchanged.

The final check verifies that the expected jobs succeeded on the exact event commit and tree and independently built identical compiler bytes. It treats a selected-but-skipped, failed, cancelled, missing, or stale job as a failure. It accepts an optional skip only if no existing stock selector requested it. The checker and its reviewed step ledger are explicit workflow inputs; `python3 -IB tooling/ci/check_official_shard_topology.py self-test` validates the topology and rejects invalid gate outcomes without running a compiler or original workload. Review and update the exact step ledger alongside any later deliberate replay or archive edit.

For CI timing, compare workflow creation-to-final success, each job’s creation-to-start queue and start-to-finish time, and total eligible runner seconds. The split adds a concurrent translator build on ordinary changed-source pull requests and another only on selected scopes. No runtime test or review is waived based on timing.


On Ubuntu/Linux AMD64, `actions/setup-go` installs Go **1.26.3** and restores the Go build/module cache; rustup installs **1.93.1** with its actual Cargo and rustfmt. A cache miss is valid. Official actions are pinned to full commits and run with a read-only contents token. Checkout credentials are not persisted. There are no publish steps, deployment credentials, or `pull_request_target` jobs. The review, source checkout and dependencies are separate from execution.

## Fast feedback

From a tracked checkout with the exact tools and Python 3.12+ on PATH:

```sh
tmp=$(mktemp -d)
python3 -IB tooling/ci/check.py go "$tmp/go2rust"
python3 -IB tooling/ci/check.py parity "$tmp/go2rust"
python3 -IB tooling/ci/test_check.py
python3 -IB tooling/ci/test_cohorts.py
python3 -IB benchmarks/tools/test_check_paired.py
python3 -IB audits/fixed-27/test_replay.py --stock-root "$(go env GOROOT)/src"
```

The first step builds the public root CLI, vets first-party packages and runs original compiler unit tests uncached. The implementation and its tests live in `internal/compiler`; a local `go test .` alone only checks the launcher. Use `go test ./internal/compiler` to run the compiler tests directly. Discovery includes new first-party directories, not pinned snapshots, tests-as-data or deliberately incomplete programs. The second builds a real Go command and runs its two named Go tests. It translates production and test files together through the default postprocessor (rustfmt, **cargo fix**, all-target checking) in each layout. After removing the temporary copy of the Go source, it compiles and executes generated Rust with **no Go on PATH** in Cargo debug and release, checks both original test names actually passed and compares command stdout, stderr and exit status to Go. This catches unused-import fixes that break only sibling-file private test references.

## Extended qualification, not a per-PR gate

`Extended qualification` runs weekly, on manual dispatch, or when a PR changes the extended workflow or its own qualification tools. It is not a required check for ordinary PRs:

- Go by Example: all 85 frozen sources inventoried; every admitted result must build. Report programs merely built separately from ones whose execution matched. Both reviewed safe batches (default and explicit heap profiles) run in native Go and Rust debug/release. Programs outside the runtime allowlist are never executed just to earn a coverage point.
- Fixed packages: 16 pinned Go standard-library + 11 pinned TreeDB packages, each in production and original-suite modes. The public TreeDB revision's Go dependencies are downloaded and verified first. Replay is offline; a missing dependency, failed native test or lost previously confirmed result is a failure. A valid unsupported feature remains an explicit refusal, not a passing program.
- Race detector on all eligible first-party Go packages and tests of isolated parallel qualification.
- Opt-in manual performance: compare the current compiler and the frozen #158 compiler (the same PGX baseline used in the published suite) against original native Go for the same PGX append workloads on the same hosted machine, using six interleaved rounds. Upload raw CSV, medians, checksums, commit IDs and toolchain metadata. VM performance is noisy: **no timing threshold or Go parity gate**.

The workflow uploads reports with a 14-day retention. See [Go module layout](https://go.dev/doc/modules/layout), [Actions security](https://docs.github.com/en/actions/reference/security/secure-use), [caching](https://docs.github.com/en/actions/concepts/workflows-and-actions/dependency-caching), and [concurrency](https://docs.github.com/en/actions/how-tos/write-workflows/choose-when-workflows-run/control-workflow-concurrency).

## Core A job allowance

Ordinary Core A jobs have a 32-minute limit. The existing selected runs have a 40-minute limit. Successful comparison jobs on main and #2330 took 19m 50s and 19m 20s. On two runners, #2327 and #2326 reached the previous 25-minute limit after spending 17m 12s and 17m 31s on first-party Go build, vet and tests. The corresponding passing Go steps took 13m 24s and 12m 48s. The interrupted cascade ran for 9 seconds before the job expired, compared with 6–7 seconds on passing runners. The other cancellation occurred before the cascade started. [Main Core A](https://github.com/tree-db/rusty-gopher/actions/runs/52428452690/job/162184153280), [#2330 Core A](https://github.com/tree-db/rusty-gopher/actions/runs/52429909304/job/162186492939), [#2327 Core A](https://github.com/tree-db/rusty-gopher/actions/runs/52428885025/job/162183292523), [#2326 Core A](https://github.com/tree-db/rusty-gopher/actions/runs/52429343989/job/162184668833)

The observed durations for the unfinished steps put those jobs at about 25½ minutes if their remaining steps had completed. The new limit allows another six minutes of variation and raises the maximum runner time for slow ordinary Core A jobs by seven minutes. Each replay keeps its own existing deadline. The required check still needs three successful shards with matching checked-out source and compiler identities.

## Staged library parity

The runner checks Cargo's test artifact before executing it. Debug requires optimization level 0, debug information level 2, and both debug assertions and overflow checks enabled. Release requires optimization level 3, debug information level 0, and both checks disabled. Missing or inconsistent settings invalidate the executable even when its output directory matches the requested profile.

Run the standalone check from a checkout on Linux AMD64 with Python 3.12+, Go 1.26.3 and Rust/Cargo 1.93.1. Pass the freshly built public CLI and a new report directory. The optional `--compiler-ref` records the full commit SHA supplied by the caller who built the CLI.

```sh
python3 -IB tooling/ci/test_library_parity.py
python3 -IB tooling/ci/library_parity.py --compiler "$tmp/go2rust" --out "$tmp/library-parity"
```

The first Go command disables telemetry in the run's private configuration directory. The runner checks the effective mode before starting any suite. It reads only physical regular Rust dependency files and retains them after verifying the linked sources. Once the runner detects a changed Go input, it revokes the whole row's suite credit. A changed generated input revokes both profiles for that backend. Restoring the file does not restore credit. Build and execution observations remain in the report.

The runner checks the staged source hashes and copies them into the report directory. It runs the original Go tests and translates each library through the default backend with `--tests include` and through `--backend typed-ir --tests unit`. Both paths use `--postprocess none`. Rust builds use locked, offline Cargo in debug and release, with a Go-free tool path for both the build and the separately invoked test executable. This check covers the ordinary profiles. Any explicit heap-profile measurements belong in separate rows with their own Go oracle flags.

The four staged libraries contain 17 original test roots. Legacy results require the standard Cargo library test harness. They must link the mapped original test files and match the named libtest outcomes. Typed results must also bind a fresh `GO2RUST_TEST_RECEIPT` from each profile to the original package, file and declaration and match the native root and child events. The independent `test_variants` typed control must pass two original roots, including the external-package root and its child. Its counts are reported separately.

Each profile builds a private copy of the emitted crate. The runner checks its files against the original emission around builds and runs. It rechecks all staged inputs before awarding suite credit. A changed crate invalidates that product in both profiles. A changed Go copy invalidates the whole row. These checks detect file drift in trusted samples and do not sandbox their processes.

`report.json` records the compiler digest, reviewed source inventories, commands, exits, root outcomes and per-profile built, executed and full-suite counts. A process counts as executed when the runner observes completion before forced cleanup, even if its tests failed or buffered output exceeded the per-stream limit. An output-limit failure never earns suite credit. Look beside each product for raw stdout and stderr. A typed compiler refusal keeps a `refused` product status, zero profile totals and a separate normalized reason, stage and source path when supplied by the compiler. Exit zero from the runner means the whole matrix matches the [reviewed baseline](../tooling/ci/library_parity_baseline.json). Check each profile’s passed roots in the scorecard before reporting coverage. Missing evidence, unexpected refusals and lost or newly achieved suites produce a nonzero runner exit.

Each pinned generated crate has one test or library target and no Cargo dependencies. The runner checks the declared target and all dependency declarations, then verifies the complete locked offline resolution before building each copy. These copies use a separate inventory covering the entire output tree. VCS entries, links and nonregular files invalidate the product. A timeout revokes credit even if a process group leaves a pipe open. The runner bounds the additional time spent draining output and reaping its child, and keeps the available logs.

The runner copies the selected compiler into the fresh evidence directory before hashing and executing it. It resolves one SDK executable before changing directories and uses only its bin directory for nested Go calls. The report records the resolved executable identities, modes and digests of the staged compiler, Go, Cargo and rustc. The runner rechecks these around builds and before accepting the report. An observed replacement invalidates all suite passes. This assumes trusted, stable SDK installations. Before each profile build, locked offline Cargo metadata must identify the generated crate as the root and sole member of its workspace. The runner carries forward absolute home and cache locations, Rust toolchain selection and the CPU limit. It pins the Go profile, including `GOFIPS140=off`, and checks the effective GOROOT and caches before running any suite. A changed source copy invalidates the entire row, including any previously observed suite passes. The raw observations remain available for diagnosis.

For a baseline refresh, run the changed compiler into a fresh directory and review the new report and raw logs against the pinned originals. Update `tooling/ci/library_parity_baseline.json` in the same change, record the tested compiler source commit in `reviewed_compiler_source`, and rerun the check. Replace a refusal with `null` after both Rust profiles have passed the unchanged Go roots, and retain that requirement on later runs. For a reviewed change in refusal, record the observed normalized diagnostic and its evidence. Update source pins and the root inventory only with a deliberate reviewed change to the staged originals.

## Coverage scorecards

The debug consumer records four refused imports and a separate rustc diagnostic for each of three private member accesses. Each member row identifies the crate, record and member. Both pull requests and pushes to main run Extended qualification when the shared scorecard or compiler input inventory changes.

The consumer builds from copies of the verified strictjson and go-varint staging directories. It records their source hashes and checks them again after execution. The 16 call comparisons, two regeneration revisions and heap stack int and string clients each have a row per profile. For all 85 lessons, `census.json` binds the replay compiler and tracked revision to both the admission and native ledgers. The publisher checks this receipt independently of both pure batches.

Core checks the hosted build receipt and snapshots the compiler before the first `check.py parity` smoke. The default CLI replay, manual smoke, staged library parity and two-crate Cargo consumer all use that identity. Core checks the snapshot again before publishing the scorecard in the job's Actions summary. The heap stack consumer runs native Go with `-gcflags=all=-d=variablemakethreshold=0` and records the native command and the matching `go1.26.3-linux-amd64-v1-heap` translation profile.

Core A archives `core-parity-<run>-<attempt>-<sha>` for 14 days on success and failure. It copies `parity.log`, scorecard and build receipts, the consumer receipt, library report, and named raw streams and test receipts into a dedicated upload directory. The export accepts physical files at those paths with limits of 8 MiB per file and 32 MiB total. Success requires a nonempty log and both the JSON and Markdown scorecards. On failure it retains the completed evidence within those limits, which may consist of just the parity log. A local replay can retain its report workspace in a fresh directory.

```sh
python3 -IB tooling/ci/check.py parity "$tmp/go2rust" --scorecard-out "$tmp/scorecard"
```

Use a CLI built from the tracked checkout with the pinned Go toolchain. Core binds the compiler digest to its build receipt and identifies the actual run and attempt, source commit and tree, and Go, Rust, Cargo and Python versions. Local invocations identify the checkout and label the compiler source as caller supplied. The checker compares named original roots and status totals to the reviewed expectation and validates the consumer against the same two staged original libraries. Consumer call comparisons, regeneration, and the separate typed positive control have their own rows.

The [Extended qualification workflow](https://github.com/tree-db/rusty-gopher/actions/workflows/qualification.yml) publishes separate `fixed-27-<run>-<attempt>` and `tutorial-<run>-<attempt>` artifacts. Each includes its own `scorecard.md` and `scorecard.json` when publication succeeds. Immediately before publication the scorecard checks the actual tracked bytes and executable modes against the recorded compiler build tree, as well as the commit, binary and build receipt. Raw lane reports remain available if that check fails. Read the embedded identities before comparing runs. A fixed package that only built, an emitted suite awaiting selection, a tutorial command outside the safe runtime selection, and a compiler refusal each have distinct dispositions. Original roots require named test execution. Scheduled reports keep the full 85-source census separate from the reviewed default and heap runtime batches. Manual or hybrid Rust follows the [manual ownership ledger](typed-ir-foundation.md#explicit-mixed-source-dispositions-for-ordinary-manual-hybrid-commands) and receives no generated coverage credit here.

The compiler integration owner reviews and updates the staged library expectations in the change that produces a new pass or a different refusal. Include fresh evidence for the same compiler, original sources, and both Rust profiles. Historical links in the README remain references to the specific finished replays. Use the matching Core or Extended run for current evidence and update a dated README claim when its exact scope has been requalified.
