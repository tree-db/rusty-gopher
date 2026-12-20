#!/usr/bin/env bash
# Scoped differential; not qualification of the full Go by Example JSON lesson.
set -euo pipefail
[[ $# == 2 ]] || { echo "usage: $0 GO2RUST FRESH-OUTPUT" >&2; exit 2; }
bin=$(realpath -e -- "$1")
root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd)
fixtures="$root/oracle/json-v2-buffer"
mkdir -- "$2"
out=$(realpath -e -- "$2")
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
mkdir "$w/src" "$w/tools" "$w/home"
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOTOOLCHAIN=local
export GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOMAXPROCS=1
export GOPROXY=off GOSUMDB=off GOTELEMETRY=off
unset GODEBUG GOCOMPILEDEBUG GOCACHEPROG
if [[ -n "${RG_JSON_V2_BUFFER_CACHEPROG:-}" ]]; then
  export GOCACHEPROG="$RG_JSON_V2_BUFFER_CACHEPROG"
fi
[[ "$(go version)" == 'go version go1.26.3 linux/amd64' ]]
[[ "$(rustc --version | awk '{print $2}')" == 1.93.1 ]]
printf 'module example.invalid/jsonv2buffer\n\ngo 1.26.3\n' >"$w/src/go.mod"

sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s -- "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s -- "$(realpath -- "$(command -v "$x")")" "$w/tools/$x"; done
! PATH="$w/tools" command -v go >/dev/null
translate() {
  "$bin" translate --source "$w/src" --package . --tests omit --postprocess none --out "$1"
}
go_run() { (cd "$w/src"; go run -p 1 -buildvcs=false .); }
rust_cargo() {
  env -i HOME="$w/home" PATH="$w/tools" CARGO_HOME="$w/home/cargo" TMPDIR="$w" \
    CARGO_INCREMENTAL=0 CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_TARGET_DIR="$w/target" \
    "$w/tools/cargo" "$@"
}
snapshot() { (cd "$1"; find . -type f -print0 | LC_ALL=C sort -z | xargs -0 sha256sum); }
for name in prefilled escaped marshal-map mixed-int-maps legacy-v1; do
  caseout="$out/$name"
  mkdir "$caseout"
  cp -- "$fixtures/$name.go.in" "$w/src/main.go"
  experiment=jsonv2
  if [[ "$name" == legacy-v1 ]]; then experiment=; fi
  GOEXPERIMENT="$experiment" go_run >"$caseout/go.stdout"
  GOEXPERIMENT="$experiment" translate "$caseout/native"
  manifest="$caseout/native/Cargo.toml"
  test -f "$caseout/native/Cargo.lock"
  snapshot "$caseout/native" >"$caseout/emitted.sha256"
  for profile in debug release; do
    mode=()
    if [[ "$profile" == release ]]; then mode=(--release); fi
    rust_cargo run --quiet --offline --locked --manifest-path "$manifest" "${mode[@]}" >"$caseout/rust-$profile.stdout"
  done
  snapshot "$caseout/native" >"$caseout/after-runs.sha256"
  cmp -- "$caseout/emitted.sha256" "$caseout/after-runs.sha256"
done

python3 -I -B - "$out" <<'PY'
import json
from pathlib import Path
import sys

out = Path(sys.argv[1])
allowed = {
    "prefilled": {b'keep|{"a":-2,"z":3}|tail\n', b'keep|{"z":3,"a":-2}|tail\n'},
    "escaped": {("wire|" + json.dumps({'id"\\<>&': 0}, separators=(",", ":")) + "|end\n").encode("ascii")},
    "marshal-map": {b'map|{"a":-34,"z":12}|tail\n{}\n', b'map|{"z":12,"a":-34}|tail\n{}\n'},
    "mixed-int-maps": {(json.dumps({'quoted"': 0}, separators=(",", ":")) + '\nold|{"next":-3}\n').encode("ascii")},
    "legacy-v1": {b"true false\n"},
}
pins = {
    "encoding/json/v2": 13, "encoding/json/jsontext": 11,
    "encoding/json/internal": 1, "encoding/json/internal/jsonflags": 1,
    "encoding/json/internal/jsonopts": 1, "encoding/json/internal/jsonwire": 3,
}
for name, choices in allowed.items():
    for mode in ("go", "rust-debug", "rust-release"):
        result = (out / name / f"{mode}.stdout").read_bytes()
        assert result in choices, (name, mode, result)
    native = out / name / "native"
    profile_path = native / "go2rust-json-v2-buffer-profile.json"
    runtime_path = native / "src/go_json_v2_buffer.rs"
    if name == "legacy-v1":
        assert not profile_path.exists() and not runtime_path.exists()
        assert "encoding/json.Valid (JSON v1 syntax)" in (native / "go2rust-stdlib-adapters.json").read_text()
    else:
        assert runtime_path.is_file()
        profile = json.loads(profile_path.read_bytes())
        assert profile["go_experiment"] == "jsonv2"
        assert {p: len(v) for p, v in profile["selected_source_sha256"].items()} == pins
        assert profile["adapter"] == {
            "marshal-map": "encoding/json/v2.Marshal",
            "mixed-int-maps": "encoding/json/v2.MarshalWrite + encoding/json/v2.Marshal",
        }.get(name, "encoding/json/v2.MarshalWrite")
        if name == "marshal-map":
            assert "go_io" not in runtime_path.read_text()
PY

assert_refusal() {
  local name=$1 diagnostic=$2 rc=0
  local path="$out/refused-$name"
  translate "$path" >"$out/$name.refusal.log" 2>&1 || rc=$?
  [[ "$rc" == 2 && ! -e "$path" && ! -L "$path" ]]
  grep -F -- "$diagnostic" "$out/$name.refusal.log" >/dev/null
}
cp -- "$fixtures/grouped-builtin.refused.go.in" "$w/src/main.go"
GOEXPERIMENT=jsonv2 go_run >"$out/grouped-builtin.go.stdout"
GOEXPERIMENT=jsonv2 assert_refusal grouped-builtin 'parenthesized builtin is not lowered with encoding/json/v2.MarshalWrite: len'
cp -- "$fixtures/invalid-key.refused.go.in" "$w/src/main.go"
GOEXPERIMENT=jsonv2 go_run >"$out/invalid-key.go.stdout"
GOEXPERIMENT=jsonv2 assert_refusal invalid-key 'unsupported import encoding/json/v2'
cp -- "$fixtures/prefilled.go.in" "$w/src/main.go"
GOEXPERIMENT= assert_refusal experiment-off '"code":"go-build"'
cp -- "$fixtures/legacy-v1.go.in" "$w/src/main.go"
GOEXPERIMENT=jsonv2 assert_refusal v1-under-v2 'encoding/json.Valid requires stock Go JSON v1'
for name in marshal-capacity marshal-alias; do
  cp -- "$fixtures/$name.refused.go.in" "$w/src/main.go"
  GOEXPERIMENT=jsonv2 go_run >"$out/$name.go.stdout"
  GOEXPERIMENT=jsonv2 assert_refusal "$name" 'unsupported import encoding/json/v2'
done
printf '%s\n' 'PASS: 4 finite v2 int-map witnesses and legacy v1 control in native Go and both Go-free Rust profiles; 6 atomic refusals; full lesson not qualified.'
