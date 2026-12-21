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
original="$goroot/test/typeparam/issue47684c.go"
witness="$(dirname "$0")/../../oracle/scalar-callable-factory/ordinary.go.in"
original_sha=d4a847b2227cd2f4ca2b93878bbe74e005df90b2965a0dd721f0873798c1fa4a
witness_sha=9e3be24a871450345abbb4d7d6ab3af518ea88654f3d93a68ab2a34d62dff5af
printf '%s  %s\n%s  %s\n' "$original_sha" "$original" "$witness_sha" "$witness" | sha256sum -c
cp -- "$goroot/LICENSE" "$evidence/LICENSE-Go"
cp -- "$original" "$w/stock/issue47684c.go"
cp -- "$witness" "$w/ordinary/main.go"
cp -- "$w/stock/issue47684c.go" "$evidence/stock/"
cp -- "$w/ordinary/main.go" "$evidence/ordinary/"
printf '%s  %s\n%s  %s\n' "$original_sha" stock/issue47684c.go "$witness_sha" ordinary/main.go >"$evidence/INPUTS.sha256"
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
run_logged "$evidence/stock/go-testdir" go test -p 1 -count=1 -v -run '^Test$/^typeparam$/^issue47684c\.go$' cmd/internal/testdir
grep -F -- '--- PASS: Test/typeparam/issue47684c.go ' "$evidence/stock/go-testdir.stdout"
: >"$evidence/stock/expected.stdout"
printf '%s\n' 'before' 'called step' 'first 41' 'called step' 'second 41' 'text 雨' 'deep true' >"$evidence/ordinary/expected.stdout"
for cohort in stock ordinary; do
  printf 'module example.invalid/scalar-callable-factory\n\ngo 1.26.3\n' >"$w/$cohort/go.mod"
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
    ("stock", "issue47684c.go", sys.argv[2]),
    ("ordinary", "main.go", sys.argv[3]),
):
    crate = scratch / f"{cohort}-rust"
    files = json.loads((crate / "go2rust-manifest.json").read_bytes())["files"]
    [row] = files
    assert row["go"] == name and row["sha256"] == digest
    generated = (crate / row["rust"]).resolve(strict=True)
    assert generated.is_relative_to(crate / "src")
    code = generated.read_text()
    assert "_g_callable: fn() -> " in code
    if cohort == "stock":
        assert "fn() -> fn() -> i64" in code and "()()()" in code
PY
rm -r -- "$w/stock" "$w/ordinary"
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
echo 'PASS: unchanged issue47684c.go and separate typed callable-chain witness'
