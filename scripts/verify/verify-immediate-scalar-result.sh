#!/usr/bin/env bash
# Keep the complete stock generic regression and an independent ordinary data witness.
set -euo pipefail
[[ $# == 2 ]]
compiler=$(realpath -e -- "$1")
[[ -x "$compiler" ]]
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOMAXPROCS=1
export CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v1 GOTELEMETRY=off
unset GODEBUG GOCOMPILEDEBUG RUSTFLAGS CARGO_ENCODED_RUSTFLAGS
[[ "$(go version)" == 'go version go1.26.3 linux/amd64' ]]
goroot=$(go env GOROOT)
sys="$(rustc --print sysroot)/bin"
[[ "$("$sys/rustc" -V)" == 'rustc 1.93.1 '* ]]
w=$(mktemp -d)
trap 'rm -r -- "$w"' EXIT
mkdir -- "$2"
evidence=$(realpath -e -- "$2")
mkdir "$w"/{stock,ordinary,rust-only,home} "$evidence"/{stock,ordinary}
original="$goroot/test/typeparam/issue47684.go"
witness="$(dirname "$0")/../../oracle/immediate-scalar-result/ordinary.go.in"
original_sha=83fe879ea510116446fab36edb9f31bdc013a50d527abbc271322184a90050dd
witness_sha=5ac99dd6f7bf669a83b8a45a8dbf34bf4d2784834d422e2c4c9053064ce4372d
printf '%s  %s\n%s  %s\n' "$original_sha" "$original" "$witness_sha" "$witness" | sha256sum -c
cp -- "$goroot/LICENSE" "$evidence/LICENSE-Go"
cp -- "$original" "$w/stock/issue47684.go"
cp -- "$witness" "$w/ordinary/main.go"
cp -- "$w/stock/issue47684.go" "$evidence/stock/"
cp -- "$w/ordinary/main.go" "$evidence/ordinary/"
printf '%s  %s\n%s  %s\n' "$original_sha" stock/issue47684.go "$witness_sha" ordinary/main.go >"$evidence/INPUTS.sha256"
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
: >"$evidence/stock/expected.stdout"
printf '%s\n' '21 true' '27 false' 'weather: rain' 'weather: 雪' >"$evidence/ordinary/expected.stdout"
for cohort in stock ordinary; do
  printf 'module example.invalid/immediate-scalar-result\n\ngo 1.26.3\n' >"$w/$cohort/go.mod"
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
python3 -B - "$w" "$original_sha" "$witness_sha" <<'PY'
import json
from pathlib import Path
import sys

scratch = Path(sys.argv[1])
for cohort, name, digest in (
    ("stock", "issue47684.go", sys.argv[2]),
    ("ordinary", "main.go", sys.argv[3]),
):
    crate = scratch / f"{cohort}-rust"
    files = json.loads((crate / "go2rust-manifest.json").read_bytes())["files"]
    [row] = files
    assert row["go"] == name and row["sha256"] == digest
    generated = (crate / row["rust"]).resolve(strict=True)
    assert generated.is_relative_to(crate / "src")
PY
rm -r -- "$w/stock" "$w/ordinary"
for name in rustc rustdoc cargo; do ln -s -- "$sys/$name" "$w/rust-only/$name"; done
for name in cc gcc as ar ld; do ln -s -- "$(command -v "$name")" "$w/rust-only/$name"; done
! PATH="$w/rust-only" command -v go
cargo_only() {
  local target=$1; shift
  env -i PATH="$w/rust-only" HOME="$w/home" CARGO_HOME="$w/home/cargo" CARGO_TARGET_DIR="$target" \
    CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_NET_OFFLINE=true "$w/rust-only/cargo" "$@"
}
for cohort in stock ordinary; do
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
echo 'PASS: unchanged issue47684.go and separate nested typed scalar-result witness'
