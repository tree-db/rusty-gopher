#!/usr/bin/env bash
# Replay the full official clear.go and independent binary64 map operation rows,
# or only the witness when the unchanged original is already in the fixed cohort.
set -euo pipefail
[[ $# == 2 || ( $# == 3 && $3 == --witness-only ) ]]
witness_only=${3:-}
compiler=$(realpath -e -- "$1")
[[ -x "$compiler" ]]
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOMAXPROCS=1
export CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v1 GOTELEMETRY=off
unset GODEBUG GOCOMPILEDEBUG RUSTFLAGS CARGO_ENCODED_RUSTFLAGS
[[ "$(go version)" == 'go version go1.26.3 linux/amd64' ]]
sys="$(rustc --print sysroot)/bin"
[[ "$("$sys/rustc" -V)" == 'rustc 1.93.1 '* ]]
w=$(mktemp -d)
trap 'rm -r -- "$w"' EXIT
mkdir -- "$2"
evidence=$(realpath -e -- "$2")
mkdir "$w"/{ordinary,rust-only,home} "$evidence/ordinary"
cohorts=(ordinary)
witness="$(dirname "$0")/../../oracle/binary64-map/ordinary.go.in"
original_sha=06213c5b19720ad376715f3626eb05e49eff900850274ddf6828feac91e8aab6
witness_sha=073e94612822f5d7be773dbb3d2e634f3eb46184bd1e1b037ea8b20caa3e7624
printf '%s  %s\n' "$witness_sha" "$witness" | sha256sum -c
cp -- "$witness" "$w/ordinary/main.go"
cp -- "$w/ordinary/main.go" "$evidence/ordinary/"
if [[ -z $witness_only ]]; then
  cohorts=(stock ordinary)
  goroot=$(go env GOROOT)
  original="$goroot/test/clear.go"
  printf '%s  %s\n' "$original_sha" "$original" | sha256sum -c
  mkdir "$w/stock" "$evidence/stock"
  cp -- "$goroot/LICENSE" "$evidence/LICENSE-Go"
  cp -- "$original" "$w/stock/clear.go"
  cp -- "$w/stock/clear.go" "$evidence/stock/"
  printf '%s  %s\n' "$original_sha" stock/clear.go >"$evidence/INPUTS.sha256"
fi
printf '%s  %s\n' "$witness_sha" ordinary/main.go >>"$evidence/INPUTS.sha256"
(cd "$evidence"; sha256sum -c INPUTS.sha256)
{
  printf 'Compiler SHA-256: %s\n' "$(sha256sum "$compiler" | cut -d ' ' -f 1)"
  go version
  "$sys/rustc" --version --verbose
  "$sys/cargo" --version
} >"$evidence/TOOLCHAINS.txt"
run_logged() {
  local stem=$1 rc=0; shift
  "$@" >"$stem.stdout" 2>"$stem.stderr" || rc=$?
  printf '%s\n' "$rc" >"$stem.exit-status"
  if [[ $rc != 0 ]]; then cat -- "$stem.stdout" "$stem.stderr" >&2; fi
  return "$rc"
}
if [[ -z $witness_only ]]; then
  run_logged "$evidence/stock/go-testdir" go test cmd/internal/testdir -run '^Test$/^clear\.go$' -count=1 -v -p 1
  grep -F -- '--- PASS: Test/clear.go ' "$evidence/stock/go-testdir.stdout"
  : >"$evidence/stock/expected.stdout"
fi
printf '%s\n' 'signed-zero inputs true true' 'zero key 1 22 22 true' 'nan 3 0 false 3' \
  'clear 2 44 55 4 0 0 true' 'reuse and nil 13 1 0 true' 'scalar value two' >"$evidence/ordinary/expected.stdout"
for cohort in "${cohorts[@]}"; do
  printf 'module example.invalid/binary64-map\n\ngo 1.26.3\n' >"$w/$cohort/go.mod"
  (cd "$w/$cohort"; run_logged "$evidence/$cohort/go-build" go build -buildvcs=false -p 1 -o "$w/$cohort.go-bin" .)
  run_logged "$evidence/$cohort/go" "$w/$cohort.go-bin"
  cmp -- "$evidence/$cohort/expected.stdout" "$evidence/$cohort/go.stdout"
  [[ ! -s "$evidence/$cohort/go.stderr" ]]
  rc=0
  run_logged "$evidence/$cohort/translate" "$compiler" translate --source "$w/$cohort" --package . \
    --postprocess none --out "$w/$cohort-rust" || rc=$?
  if [[ -d "$w/$cohort-rust" ]]; then cp -R -- "$w/$cohort-rust" "$evidence/$cohort/crate"; fi
  [[ $rc == 0 ]]
done
python3 -B - "$w" "$original_sha" "$witness_sha" "$witness_only" <<'PY'
import json
from pathlib import Path
import sys

scratch = Path(sys.argv[1])
inputs = [("ordinary", "main.go", sys.argv[3])]
if not sys.argv[4]:
    inputs.insert(0, ("stock", "clear.go", sys.argv[2]))
for cohort, name, digest in inputs:
    crate = scratch / f"{cohort}-rust"
    files = json.loads((crate / "go2rust-manifest.json").read_bytes())["files"]
    [row] = files
    assert row["go"] == name and row["sha256"] == digest
    generated = (crate / row["rust"]).resolve(strict=True)
    assert generated.is_relative_to(crate / "src"), generated
    assert "crate::go_map::Binary64Map<" in generated.read_text()
    runtime = (crate / "src/go_map.rs").read_text()
    assert "struct Binary64Map" in runtime
PY
for cohort in "${cohorts[@]}"; do rm -r -- "$w/$cohort"; done
for name in rustc rustdoc cargo; do ln -s -- "$sys/$name" "$w/rust-only/$name"; done
for name in cc gcc as ar ld; do ln -s -- "$(command -v "$name")" "$w/rust-only/$name"; done
if PATH="$w/rust-only" command -v go; then
  echo 'Go unexpectedly present in the isolated Rust PATH' >&2
  exit 1
fi
cargo_only() {
  local target=$1; shift
  env -i PATH="$w/rust-only" HOME="$w/home" CARGO_HOME="$w/home/cargo" CARGO_TARGET_DIR="$target" \
    CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_NET_OFFLINE=true "$w/rust-only/cargo" "$@"
}
for cohort in "${cohorts[@]}"; do
  target="$w/$cohort-target"
  for mode in debug release; do
    flags=(); [[ $mode == debug ]] || flags+=(--release)
    (cd "$w/$cohort-rust"; run_logged "$evidence/$cohort/rust-$mode-build" \
      cargo_only "$target" build --bins --offline --locked --quiet "${flags[@]}")
    run_logged "$evidence/$cohort/rust-$mode" env -i PATH="$w/rust-only" HOME="$w/home" \
      "$target/$mode/go2rust-output"
    cmp -- "$evidence/$cohort/go.stdout" "$evidence/$cohort/rust-$mode.stdout"
    cmp -- "$evidence/$cohort/go.stderr" "$evidence/$cohort/rust-$mode.stderr"
  done
done
if [[ -n $witness_only ]]; then
  echo 'PASS: ordinary binary64 map key and clear witness'
else
  echo 'PASS: unchanged clear.go and separate ordinary binary64 map key and clear witness'
fi
