#!/usr/bin/env bash
# Replay one original stock named unit, not the whole encoding/base64 suite.
# Usage: bash scripts/verify/verify-stock-base64-testencode.sh BUILT_GO2RUST [NEW_EVIDENCE_DIR]
set -euo pipefail
[[ $# -eq 1 || $# -eq 2 ]] || exit 2
cli=$(realpath -e -- "$1")
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
[[ $(rustc --version) == 'rustc 1.93.1 '* ]]
stock=$(go env GOROOT)/src
w=$(mktemp -d)
evidence=
save_logs() {
  local status=$? log
  if [[ -n $evidence ]]; then
    for log in "$w/"{canonical.go,named.go,translate.log,writer.go,refused.err,debug.test,release.test}; do
      [[ ! -f "$log" ]] || cp -- "$log" "$evidence/$(basename "$log").log"
    done
  fi
  rm -rf -- "$w"
  exit "$status"
}
trap save_logs EXIT
if [[ $# -eq 2 ]]; then
  mkdir -- "$2"
  evidence=$(cd -- "$2" && pwd -P)
fi
mkdir -- "$w/tmp" "$w/tools" "$w/cargo"
export GOENV=off GOWORK=off GOTOOLCHAIN=local GOTELEMETRY=off
export GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0
export GOPROXY=off GOSUMDB=off GOMAXPROCS=1 TMPDIR="$w/tmp" GOTMPDIR="$w/tmp"
unset GODEBUG GOCOMPILEDEBUG GOCACHEPROG
prod="$stock/encoding/base64/base64.go"
tests="$stock/encoding/base64/base64_test.go"
go test -p 1 -count=1 -gcflags=all=-d=variablemakethreshold=0 -run '^TestEncode$' -v encoding/base64 >"$w/canonical.go"
go test -p 1 -count=1 -gcflags=all=-d=variablemakethreshold=0 -run '^TestEncode$' -v "$prod" "$tests" >"$w/named.go"
grep -q '^--- PASS: TestEncode ' "$w/canonical.go"
grep -q '^--- PASS: TestEncode ' "$w/named.go"
named() {
  local want=$1 out=$2 name
  local omissions=()
  while IFS= read -r name; do
    [[ $name == "$want" ]] || omissions+=(--omit-unit-root "$name")
  done < <(sed -n 's/^func \(Test[A-Za-z0-9_]*\)(.*/\1/p' "$tests")
  test "${#omissions[@]}" -eq 32
  "$cli" translate --source "$stock" --package ./encoding/base64 --stock-stdlib \
    --tests named-unit --test-file base64_test.go "${omissions[@]}" \
    --closed-package-init --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$out"
}
named TestEncode "$w/crate" >"$w/translate.log" 2>&1

python3 -IB - "$stock" "$w/crate" <<'PYTHON'
import hashlib, json, sys
from pathlib import Path
source, crate = map(Path, sys.argv[1:])
def load(path):
    return json.loads((crate/path).read_bytes())
expected = {
    "encoding/base64/base64.go": "e6437c7716ecd1ae91c9d10037362cab186e5873a6365b713e2d8c57d8fc32fc",
    "encoding/base64/base64_test.go": "74cca6ef2ce92919dd5a73d6198e702e662fffaae7a51e5e075419680c09f067",
}
rows = load("go2rust-manifest.json")["files"]
assert len(rows) == 2
assert {r["go"]: r["sha256"] for r in rows} == expected
for r in rows:
    assert hashlib.sha256((source/r["go"]).read_bytes()).hexdigest() == r["sha256"]
    assert (crate/r["rust"]).is_file()
selection = load("go2rust-test-selection.json")
units = [x for x in selection["roots"] if x["kind"] == "unit"]
assert len(units) == 17
assert [(x["name"], x["go"]) for x in units if x["selected"]] == [
    ("TestEncode", "encoding/base64/base64_test.go")]
audit = load("go2rust-closed-stock-callable-table.json")
assert audit["rows_in_go_init_order"] == 10 and audit["range_sites"] == 1
assert audit["direct_field_calls"] == 2
assert audit["copy_only_initializer_operands"] is True and audit["read_only_string_callbacks"] is True
assert {t.rsplit(".", 1)[-1] for t in audit["static_targets"]} == {
    "stdRef", "urlRef", "rawRef", "rawURLRef", "funnyRef"}
assert load("go2rust-slices-grow-profile.json")["implementation"] == "slices.Grow"
assert (crate/"src/lib.rs").read_text().startswith("#![cfg(test)]")
PYTHON

go test -p 1 -count=1 -gcflags=all=-d=variablemakethreshold=0 -run '^TestEncoder$' -v "$prod" "$tests" >"$w/writer.go"
grep -q '^--- PASS: TestEncoder ' "$w/writer.go"
status=0
named TestEncoder "$w/refused" >"$w/refused.out" 2>"$w/refused.err" || status=$?
test "$status" -eq 2
test ! -e "$w/refused"
grep -Fq '"code":"closed-package-init"' "$w/refused.err"

sys=$(rustc --print sysroot)/bin
for cmd in rustc rustdoc cargo; do ln -s -- "$sys/$cmd" "$w/tools/$cmd"; done
for cmd in cc gcc as ar ld; do ln -s -- "$(command -v "$cmd")" "$w/tools/$cmd"; done
! PATH="$w/tools" command -v go
native=(env -i "PATH=$w/tools" "HOME=$w" "CARGO_HOME=$w/cargo" "TMPDIR=$w/tmp" CARGO_BUILD_JOBS=1 CARGO_NET_OFFLINE=true)
for profile in debug release; do
  flags=()
  [[ $profile == debug ]] || flags+=(--release)
  (
    cd "$w/crate"
    "${native[@]}" cargo test --offline --locked "${flags[@]}" -- --test-threads=1
  ) >"$w/$profile.test" 2>&1
  grep -Eq '^test (.*::)?g_TestEncode \.\.\. ok$' "$w/$profile.test"
  grep -Fq '1 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out' "$w/$profile.test"
done
if [[ -n $evidence ]]; then
  mkdir -p -- "$evidence/original/encoding/base64" "$evidence/generated"
  cp -- "$prod" "$tests" "$evidence/original/encoding/base64/"
  cp -- "$(go env GOROOT)/LICENSE" "$evidence/LICENSE"
  cp -R -- "$w/crate/src" "$evidence/generated/"
  cp -- "$w/crate/"{Cargo.toml,Cargo.lock,go2rust-*.json} "$evidence/generated/"
  {
    go version
    rustc --version
    sha256sum "$cli"
  } >"$evidence/toolchains.txt"
fi
echo 'Original stock base64 TestEncode passed in Go and Go-free Rust debug/release; TestEncoder refused; only one named unit claimed.'
