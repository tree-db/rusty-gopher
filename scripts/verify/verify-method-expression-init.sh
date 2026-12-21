#!/usr/bin/env bash
# Replay the whole stock issue4495.go and an independent normal eager-init witness.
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
original="$goroot/test/fixedbugs/issue4495.go"
witness="$(dirname "$0")/../../oracle/method-expression-init/ordinary.go.in"
original_sha=462f0c32b82d6de05370237b329b20ba46676363962fd4d256ecd575cd6b6d12
witness_sha=cb00dfe5c176518d6f531980d3a0daa0644d892e2ecd012845e6ed53e3f1d62f
printf '%s  %s\n%s  %s\n' "$original_sha" "$original" "$witness_sha" "$witness" | sha256sum -c
cp -- "$goroot/LICENSE" "$evidence/LICENSE-Go"
cp -- "$original" "$w/stock/issue4495.go"
cp -- "$witness" "$w/ordinary/main.go"
cp -- "$w/stock/issue4495.go" "$evidence/stock/"
cp -- "$w/ordinary/main.go" "$evidence/ordinary/"
printf '%s  %s\n%s  %s\n' "$original_sha" stock/issue4495.go "$witness_sha" ordinary/main.go >"$evidence/INPUTS.sha256"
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
run_logged "$evidence/stock/go-testdir" go test -p 1 -count=1 -v -run '^Test$/^fixedbugs$/^issue4495\.go$' cmd/internal/testdir
grep -F -- '--- PASS: Test/fixedbugs/issue4495.go ' "$evidence/stock/go-testdir.stdout"
: >"$evidence/stock/expected.stderr"
printf '%s\n' '1 12 13 12' >"$evidence/ordinary/expected.stderr"
for cohort in stock ordinary; do
  : >"$evidence/$cohort/expected.stdout"
  printf 'module example.invalid/method-expression-init\n\ngo 1.26.3\n' >"$w/$cohort/go.mod"
  (cd "$w/$cohort"; run_logged "$evidence/$cohort/go-build" go build -buildvcs=false -p 1 -o "$w/$cohort.go-bin" .)
  run_logged "$evidence/$cohort/go" "$w/$cohort.go-bin"
  for stream in stdout stderr; do
    cmp -- "$evidence/$cohort/expected.$stream" "$evidence/$cohort/go.$stream"
  done
  rc=0
  run_logged "$evidence/$cohort/translate" "$compiler" translate --source "$w/$cohort" --package . \
    --tests omit --rust-layout legacy --closed-package-init --postprocess none --out "$w/$cohort-rust" || rc=$?
  if [[ -d "$w/$cohort-rust" ]]; then cp -R -- "$w/$cohort-rust" "$evidence/$cohort/crate"; fi
  [[ $rc == 0 ]]
done
python3 -B - "$w" "$original_sha" "$witness_sha" <<'PY'
import json
from pathlib import Path
import sys

scratch = Path(sys.argv[1])
for cohort, name, digest in (("stock", "issue4495.go", sys.argv[2]), ("ordinary", "main.go", sys.argv[3])):
    crate = scratch / f"{cohort}-rust"
    files = json.loads((crate / "go2rust-manifest.json").read_bytes())["files"]
    [row] = files
    assert row["go"] == name and row["sha256"] == digest
    assert (crate / row["rust"]).resolve(strict=True).is_relative_to(crate / "src")
    top = (crate / "src/main.rs").read_text()
    assert "fn __rg_init_closed_package()" in top and "__rg_init_closed_package(); " in top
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
    run_logged "$evidence/$cohort/rust-$mode" env -i PATH="$w/rust-only" HOME="$w/home" "$target/$mode/go2rust-output"
    cmp -- "$evidence/$cohort/go.stdout" "$evidence/$cohort/rust-$mode.stdout"
    cmp -- "$evidence/$cohort/go.stderr" "$evidence/$cohort/rust-$mode.stderr"
  done
done
echo 'PASS: unchanged issue4495.go and independent exact method initializer order'
