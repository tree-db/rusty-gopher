#!/usr/bin/env bash
# Check source-vs-generated-harness identity, not Rust base64 behavior.
# Usage: bash scripts/verify/verify-stock-base64-named-identity.sh BUILT_GO2RUST
set -euo pipefail
[[ $# -eq 1 ]] || exit 2
cli=$(realpath -e -- "$1")
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
stock=$(go env GOROOT)/src
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
mkdir -- "$w/tmp"
export GOENV=off GOWORK=off GOTOOLCHAIN=local GOTELEMETRY=off
export GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0
export GOPROXY=off GOSUMDB=off GOMAXPROCS=1 TMPDIR="$w/tmp" GOTMPDIR="$w/tmp"
unset GODEBUG GOCOMPILEDEBUG GOCACHEPROG
cd "$stock/encoding/base64"
printf '%s  %s\n' \
  e6437c7716ecd1ae91c9d10037362cab186e5873a6365b713e2d8c57d8fc32fc base64.go \
  74cca6ef2ce92919dd5a73d6198e702e662fffaae7a51e5e075419680c09f067 base64_test.go |
  sha256sum --check --strict
go test -p 1 -count=1 -gcflags=all=-d=variablemakethreshold=0 -run '^TestEncode$' -v base64.go base64_test.go >"$w/go.log"
grep -q '^--- PASS: TestEncode ' "$w/go.log"
go list -p 1 -test -deps -gcflags=all=-d=variablemakethreshold=0 -json base64.go base64_test.go >"$w/deps.json"
python3 -IB - "$w/deps.json" <<'PYTHON'
import json, sys
from pathlib import Path
rest = Path(sys.argv[1]).read_text().lstrip()
rows = {}
decode = json.JSONDecoder()
while rest:
    row, used = decode.raw_decode(rest)
    assert row["ImportPath"] not in rows
    rows[row["ImportPath"]] = row
    rest = rest[used:].lstrip()
def imports(key):
    row = rows[key]
    mapping = row.get("ImportMap", {})
    return [mapping.get(edge, edge) for edge in row.get("Imports", [])]
def closure(keys):
    work, seen = list(keys), set(keys)
    while work:
        for dep in imports(work.pop()):
            if dep not in seen:
                seen.add(dep)
                work.append(dep)
    return seen
pkg = "encoding/base64"
named = "command-line-arguments"
main = named + ".test"
assert pkg not in closure([named, f"{named} [{main}]"])
chain = [main, "testing/internal/testdeps", "internal/fuzz", "encoding/json", pkg]
assert all(dst in imports(src) for src, dst in zip(chain, chain[1:]))
print("Go's generated harness only: " + " -> ".join(chain))
PYTHON
omissions=()
while read -r root; do [[ $root == TestEncode ]] || omissions+=(--omit-unit-root "$root"); done \
  < <(sed -n 's/^func \(Test[A-Za-z0-9_]*\)(.*/\1/p' base64_test.go)
test "${#omissions[@]}" -eq 32
status=0
"$cli" translate --source "$stock" --package ./encoding/base64 --stock-stdlib \
  --tests named-unit --test-file base64_test.go "${omissions[@]}" \
  --closed-package-init --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$w/rust" \
  >"$w/translate.out" 2>"$w/translate.err" || status=$?
# This verifies the original named-loader graph only. The separate TestEncode
# verifier compares original Go and executed native Rust.
if [[ $status -eq 0 ]]; then
  test -s "$w/rust/go2rust-named-stock-tests.json"
  echo 'Original TestEncode passed Go and the authenticated named loader generated Rust.'
else
  test "$status" -eq 2
  test ! -e "$w/rust"
  grep -Fq '"code":"closed-package-init","path":"encoding/base64/base64_test.go","line":118,' "$w/translate.err"
  grep -Fq 'indirect calls are outside the closed stock test graph' "$w/translate.err"
  echo 'Original TestEncode passed Go and named package identity, then refused the converter call.'
fi
