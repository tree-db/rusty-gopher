#!/usr/bin/env bash
# GitHub downloads data and toolchains before starting this offline stage.
set -euo pipefail
[[ $# == 2 ]] || { echo "usage: $0 tutorial|fixed-27|race|benchmark NEW_SCRATCH_DIR" >&2; exit 2; }
root=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
cd "$root"
lane=$1
mkdir -- "$2"
work=$(cd -- "$2" && pwd -P)
mkdir -- "$work/reports"
export GOENV=off GOWORK=off GOTOOLCHAIN=local GOTELEMETRY=off GOFLAGS= GOEXPERIMENT=
export GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off CARGO_NET_OFFLINE=true
GOMODCACHE=$(go env GOMODCACHE)
export GOMODCACHE
go version
rustc --version
# Bind extended receipts to the observed tracked compiler checkout.
# Local dirty or changing checkouts still execute, but are not countable.
compiler_tree_candidate() {
  local expected=$1 actual
  local -x GIT_NO_REPLACE_OBJECTS=1
  actual=$(git rev-parse --verify 'HEAD^{commit}') || return
  [[ $actual == "$expected" ]] || return 1
  git diff --quiet "$expected" -- || return
  python3 -IB tooling/ci/compiler_tree_inputs.py "$expected" || return
  git rev-parse --verify "$expected^{tree}"
}

confirmed_compiler_tree() {
  local expected=$1 before=$2 after
  [[ -n $before ]] || return 0
  after=$(compiler_tree_candidate "$expected") || return 0
  if [[ $before == "$after" ]]; then
    printf '%s\n' "$after"
  fi
}

sha=$(git --no-replace-objects rev-parse HEAD)
printf '%s\n' "$sha" >"$work/reports/compiler-commit"
compiler_tree_before=
if [[ $lane == tutorial || $lane == fixed-27 ]]; then
  compiler_tree_before=$(compiler_tree_candidate "$sha") || compiler_tree_before=
fi
if [[ $lane == race ]]; then
  python3 -IB tooling/ci/check.py race "$work/go2rust"
  python3 -IB tooling/parallel/test_qualify_lane.py
  exit 0
fi
go build -p 2 -trimpath -buildvcs=false -o "$work/go2rust" .
digest=$(sha256sum "$work/go2rust" | cut -d' ' -f1)
printf '%s\n' "$digest" >"$work/reports/compiler-sha256"
tested_tree=
build_receipt=()
if [[ $lane == tutorial || $lane == fixed-27 ]]; then
  tested_tree=$(confirmed_compiler_tree "$sha" "$compiler_tree_before")
  if [[ -n $tested_tree ]]; then
    printf '%s\n' "$tested_tree" >"$work/reports/compiler-tree"
    python3 -IB tooling/ci/cohort_report.py "$lane" "$work/reports" --record-compiler-build "$work/go2rust"
    build_receipt=(--build-sha256 "$(sha256sum "$work/reports/compiler-build.json" | cut -d' ' -f1)")
  fi
fi
publish_scorecard() {
  if [[ -z $tested_tree ]]; then
    if [[ ${GITHUB_ACTIONS:-} == true ]]; then
      echo "Missing tracked compiler tree for $lane scorecard" >&2
      return 1
    fi
    echo "No $lane scorecard for a dirty or unverified compiler checkout" >&2
    return 0
  fi
  python3 -IB tooling/ci/cohort_report.py "$lane" "$work/reports" --scorecard-compiler "$work/go2rust"
}

case "$lane" in
  tutorial)
    upstream=${RG_CI_TUTORIAL:-"$root/.ci-inputs/tutorial"}
    # The copied audit gets only the explicitly pre-staged graph/cache.
    # An unavailable cache stays an explicit native-build failure for
    # a dependency-bearing row; raw dependency-free cases are unchanged.
    export RG_GBE_APPROVED_CARGO_MODULE="$root/tooling/ci/approved_cargo_graphs.py"
    export RG_GBE_APPROVED_CARGO_CACHE="${RG_GBE_APPROVED_CARGO_CACHE:-}"
    # The original audit has short per-case deadlines; pay startup once, not
    # in the first case's time budget. The verified sources are still unchanged.
    # Oracle preflight requires *only* main to compile. Go cache entries for
    # the heap-capacity profile are distinct from the default profile.
    go build -p 2 -buildvcs=false -trimpath -ldflags='-s -w' std
    go build -p 2 -buildvcs=false -trimpath -ldflags='-s -w' -gcflags='all=-d=variablemakethreshold=0' std
    tutorial_rc=0
    compiler_checkout=()
    if [[ -n $tested_tree ]]; then
      compiler_checkout=(--compiler-commit "$sha" --compiler-tree "$tested_tree" "${build_receipt[@]}")
    fi
    python3 -IB audits/go-by-example/replay.py "$upstream" "$work/go2rust" "$work/all" \
      --expect-compiler-sha "$digest" "${compiler_checkout[@]}" || tutorial_rc=$?
    collect_rc=0
    python3 -IB tooling/ci/collect_tutorial.py all "$work/all" "$work/reports" || collect_rc=$?
    (( tutorial_rc == 0 )) && tutorial_rc=$collect_rc
    if (( tutorial_rc == 0 )); then
      python3 -IB tooling/ci/cohort_report.py tutorial "$work/reports" || tutorial_rc=$?
    fi
    if (( tutorial_rc == 0 )); then
      python3 -IB audits/go-by-example/test_locked_cargo.py --report "$work/reports/native.jsonl" || tutorial_rc=$?
    fi
    # Each pure batch is independent: preserve both reports and the first
    # real failing status instead of losing evidence when a replay fails.
    for profile in default heap; do
      batch_rc=0
      python3 -IB audits/go-by-example/replay.py "$upstream" "$work/go2rust" "$work/batch-$profile" \
        --profile "$profile" --batch all --expect-compiler-sha "$digest" "${compiler_checkout[@]}" || batch_rc=$?
      collect_rc=0
      python3 -IB tooling/ci/collect_tutorial.py "$profile" "$work/batch-$profile" "$work/reports/$profile" || collect_rc=$?
      (( batch_rc == 0 )) && batch_rc=$collect_rc
      if (( tutorial_rc == 0 && batch_rc != 0 )); then tutorial_rc=$batch_rc; fi
    done
    (( tutorial_rc == 0 )) || exit "$tutorial_rc"
    publish_scorecard
    ;;
  fixed-27)
    upstream=${RG_CI_TREEDB:-"$root/.ci-inputs/treedb"}
    go build -p 2 -trimpath -ldflags='-s -w' std
    fixed_rc=0
    python3 -IB audits/fixed-27/replay.py --compiler "$work/go2rust" --compiler-ref "$sha" "${build_receipt[@]}" \
      --expected-compiler-sha "$digest" --treedb "$upstream" --go-cache "$(go env GOCACHE)" \
      --native --warm-engine-db-test-exports --translate-timeout 140 --native-timeout 180 --out "$work/fixed" || fixed_rc=$?
    for report in "$work/fixed"/{*.tsv,metadata.json,completion.json,engine-db-timings.json,engine-db-go-export.stderr}; do
      [[ ! -f "$report" ]] || cp -- "$report" "$work/reports/"
    done
    (( fixed_rc == 0 )) || exit "$fixed_rc"
    python3 -IB tooling/ci/cohort_report.py fixed-27 "$work/reports" --stock-codec-focus
    publish_scorecard
    ;;
  benchmark)
    # Only for workflow_dispatch. Both compilers and native Go run with the
    # same host, pin, original inputs and per-workload checksums. No time gate.
    previous=${RG_CI_PERF_BASELINE:-"$root/.ci-inputs/perf-baseline"}
    parent=$(git -C "$previous" rev-parse HEAD)
    test "$parent" = 399c1e0e7338259685672416b5b62ae20938b577
    test "$(git -C "$previous" rev-parse 'HEAD^{tree}')" = 0fe63d41fa0a86331f0ec519fd38a6d5da696711
    (cd "$previous"; go build -p 2 -trimpath -buildvcs=false -o "$work/before" .)
    python3 -IB benchmarks/pgio-append/run.py --before "$work/before" --after "$work/go2rust" \
      --out "$work/paired" --rounds 6 --calls 300000
    printf '%s\n' "$parent" >"$work/reports/baseline-commit"
    cp -- "$work/paired/"{raw.csv,summary.csv,environment.json} "$work/reports/"
    python3 -IB benchmarks/tools/check_paired.py "$work/reports"
    ;;
  *) echo "unknown qualification lane: $lane" >&2; exit 2;;
esac
