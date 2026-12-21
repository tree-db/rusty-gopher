#!/usr/bin/env bash
# Replay one original named Go stock unit per invocation, not the full codec suite.
# Usage: bash scripts/verify/verify-stock-base32-testencode.sh BUILT_GO2RUST [NEW_EVIDENCE_DIR] [TestEncode|TestWithoutPadding|TestWithCustomPadding|TestEncodedLen|TestDecodedLen]
set -euo pipefail
[[ $# -ge 1 && $# -le 3 ]] || exit 2
root=${3:-TestEncode}
case $root in TestEncode|TestWithoutPadding|TestWithCustomPadding|TestEncodedLen|TestDecodedLen) ;; *) exit 2 ;; esac
cli=$(realpath -e -- "$1")
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
[[ $(rustc --version) == 'rustc 1.93.1 '* ]]
stock=$(go env GOROOT)/src
w=$(mktemp -d)
evidence=
save_logs() {
  local status=$? log
  if [[ -n $evidence ]]; then
    for log in "$w/"{original.go,writer.go,translate.log,refused.err,debug.test,release.test}; do
      [[ ! -f $log ]] || cp -- "$log" "$evidence/$(basename "$log").log"
    done
  fi
  rm -rf -- "$w"
  exit "$status"
}
trap save_logs EXIT
if [[ $# -ge 2 ]]; then
  mkdir -- "$2"
  evidence=$(cd -- "$2" && pwd -P)
fi
mkdir -- "$w/tmp" "$w/tools" "$w/cargo"
export GOENV=off GOWORK=off GOTOOLCHAIN=local GOTELEMETRY=off
export GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0
export GOPROXY=off GOSUMDB=off GOMAXPROCS=1 TMPDIR="$w/tmp" GOTMPDIR="$w/tmp"
unset GODEBUG GOCOMPILEDEBUG GOCACHEPROG
prod="$stock/encoding/base32/base32.go"
tests="$stock/encoding/base32/base32_test.go"
go test -p 1 -count=1 -gcflags=all=-d=variablemakethreshold=0 -run "^$root$" -v \
  "$prod" "$tests" >"$w/original.go"
grep -q "^--- PASS: $root " "$w/original.go"

named() {
  local want=$1 out=$2 name
  local omissions=()
  while IFS= read -r name; do
    [[ $name == "$want" ]] || omissions+=(--omit-unit-root "$name")
  done < <(sed -n 's/^func \(Test[A-Za-z0-9_]*\)(.*/\1/p' "$tests")
  # All other original roots are explicitly listed as omitted, never replaced.
  test "${#omissions[@]}" -eq 50
  "$cli" translate --source "$stock" --package ./encoding/base32 --stock-stdlib \
    --tests named-unit --test-file base32_test.go "${omissions[@]}" \
    --closed-package-init --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$out"
}
named "$root" "$w/crate" >"$w/translate.log" 2>&1
python3 -IB - "$stock" "$w/crate" "$root" <<'PYTHON'
import hashlib, json, re, sys
from pathlib import Path
source, crate = map(Path, sys.argv[1:3])
root = sys.argv[3]
def read(name):
    return json.loads((crate/name).read_bytes())
selection = read("go2rust-test-selection.json")
units = [entry for entry in selection["roots"] if entry["kind"] == "unit"]
assert len(units) == 26
assert [(entry["name"], entry["go"]) for entry in units if entry["selected"]] == [
    (root, "encoding/base32/base32_test.go")
]
expected = {
    "encoding/base32/base32.go": "3d6d77a6117113a5cd7843f4dd7b0f5aa549b46db6162378c01dc8f5afb18e17",
    "encoding/base32/base32_test.go": "ffd4bf290defbd44004d92f5a109f249984e988866967e46ff6f23b00a02eed4",
}
rows = read("go2rust-manifest.json")["files"]
assert len(rows) == len(expected)
assert {r["go"]: r["sha256"] for r in rows} == expected
for row in rows:
    assert hashlib.sha256((source/row["go"]).read_bytes()).hexdigest() == row["sha256"]
    assert (crate/row["rust"]).is_file()
production = "encoding/base32/base32.go"
go_lines = (source/production).read_text().splitlines()
decls = {}
for line, text in enumerate(go_lines, 1):
    found = re.match(r"^(func|type) (?:\([^)]*\) )?(\w+)", text)
    if found:
        decls[line] = found.groups()
ledger = read("go2rust-closed-stock-test-graph.json")
omitted = ledger["omitted_production_declarations"]
assert all(row["go"] == production and row["line"] in decls and
           decls[row["line"]][0] == row["kind"] and len(row["names"]) == 1 and
           row["names"][0].endswith(decls[row["line"]][1]) for row in omitted)
keep = {"Encoding", "NewEncoding", "Encode", "EncodedLen", "EncodeToString"}
grow = crate/"go2rust-slices-grow-profile.json"
if root in {"TestEncodedLen", "TestDecodedLen"}:
    keep = {"Encoding", "NewEncoding", "WithPadding", root.removeprefix("Test")}
    if root == "TestDecodedLen":
        keep.add("decodedLen")
    assert not grow.exists()
    test_rust = crate / next(row["rust"] for row in rows if row["go"].endswith("_test.go"))
    code = test_rust.read_text()
    assert "crate::go_ptr::Ptr<" in code and "g_WithPadding" in code
    assert "g_" + root.removeprefix("Test") in code
elif root == "TestEncode":
    keep.add("AppendEncode")
    assert "slices.Grow" == read(grow.name)["implementation"]
else:
    keep.add("WithPadding")
    assert not grow.exists()
    test_rust = crate / next(row["rust"] for row in rows if row["go"].endswith("_test.go"))
    code = test_rust.read_text()
    assert "g_WithPadding" in code
    assert ".with(|_g_record_value| _g_record_value.clone())" in code
    if root == "TestWithoutPadding":
        assert "_g_trim_host" in code
    else:
        assert "crate::go_std::strings_replace(_g_sr_source, _g_sr_old, _g_sr_new, -1i64)" in code
        sources = read("go2rust-string-transforms.json")
        assert sources["go_profile"] == "go1.26.3-linux-amd64-v1"
        assert hashlib.sha256((source/"strings/strings.go").read_bytes()).hexdigest() == sources["strings/strings.go"]
assert {r["line"] for r in omitted} == {n for n, (_, name) in decls.items() if name not in keep}
assert (crate/"src/lib.rs").read_text().startswith("#![cfg(test)]")
PYTHON

if [[ $root != TestEncodedLen && $root != TestDecodedLen ]]; then
# A real other original root invokes the dynamically chosen writer.
# Verify that Go runs it and our test-only graph refuses rather than hiding it.
go test -p 1 -count=1 -gcflags=all=-d=variablemakethreshold=0 -run '^TestEncoder$' -v \
  "$prod" "$tests" >"$w/writer.go"
grep -q '^--- PASS: TestEncoder ' "$w/writer.go"
status=0
named TestEncoder "$w/refused" >"$w/refused.out" 2>"$w/refused.err" || status=$?
test "$status" -eq 2
test ! -e "$w/refused"
grep -Fq '"code":"closed-package-init"' "$w/refused.err"
grep -Fq 'interface method dispatch is outside the closed stock test graph' "$w/refused.err"
fi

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
  grep -Eq "^test (.*::)?g_$root [.][.][.] ok$" "$w/$profile.test"
  grep -Fq '1 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out' "$w/$profile.test"
done
if [[ -n $evidence ]]; then
  mkdir -p -- "$evidence/original/encoding/base32" "$evidence/generated"
  cp -- "$prod" "$tests" "$evidence/original/encoding/base32/"
  cp -- "$(go env GOROOT)/LICENSE" "$evidence/LICENSE"
  cp -R -- "$w/crate/src" "$evidence/generated/"
  cp -- "$w/crate/"{Cargo.toml,Cargo.lock,go2rust-*.json} "$evidence/generated/"
  {
    go version
    rustc --version
    sha256sum "$cli"
  } >"$evidence/toolchains.txt"
fi
echo "Actual unchanged stock base32 $root passed in Go and Go-free Rust debug/release; only the named test graph qualified."
