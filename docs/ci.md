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

Ordinary Core A jobs have a 42-minute limit. The existing selected runs have a 50-minute limit. The first-party Go package timeout is 30 minutes, matching the existing race-test timeout. The previous 20-minute ordinary package timeout expired on main after 1,456 test roots had passed, without a named test failure; the active test had started about 1.5 seconds before the package deadline. The corresponding successful pull request completed 1,497 test roots with no skipped tests and Core A in about 27 minutes. [Main package timeout](https://github.com/tree-db/rusty-gopher/actions/runs/52682410578/job/163039412443), [#2408 successful Core A](https://github.com/tree-db/rusty-gopher/actions/runs/52677848651/job/163024623555). The earlier job limits were 32 minutes ordinary and 40 minutes selected. Successful comparison jobs on main and #2330 took 19m 50s and 19m 20s. On two runners, #2327 and #2326 reached the previous 25-minute limit after spending 17m 12s and 17m 31s on first-party Go build, vet and tests. The corresponding passing Go steps took 13m 24s and 12m 48s. The interrupted cascade ran for 9 seconds before the job expired, compared with 6–7 seconds on passing runners. The other cancellation occurred before the cascade started. [Main Core A](https://github.com/tree-db/rusty-gopher/actions/runs/52428452690/job/162184153280), [#2330 Core A](https://github.com/tree-db/rusty-gopher/actions/runs/52429909304/job/162186492939), [#2327 Core A](https://github.com/tree-db/rusty-gopher/actions/runs/52428885025/job/162183292523), [#2326 Core A](https://github.com/tree-db/rusty-gopher/actions/runs/52429343989/job/162184668833)

The observed durations for the unfinished steps put those jobs at about 25½ minutes if their remaining steps had completed. The earlier increase from 25 to 32 minutes allowed another six minutes of variation. The current increase retains the same job headroom relative to the longer package deadline. Each replay keeps its own existing deadline. The required check still needs three successful shards with matching checked-out source and compiler identities.
