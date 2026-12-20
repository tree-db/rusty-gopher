#!/usr/bin/env bash
# Developer regression probes: all edits are in private disposable GOROOTs.
# Usage: bash scripts/verify/verify-stock-base64-callable-controls.sh FIXED_GO2RUST [BEFORE_GO2RUST]
set -euo pipefail
[[ $# -eq 1 || $# -eq 2 ]] || exit 2
cli=$(realpath -e -- "$1")
previous=
if [[ $# -eq 2 ]]; then previous=$(realpath -e -- "$2"); fi
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
goroot=$(go env GOROOT)
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
mkdir -- "$w/tmp"
export GOENV=off GOWORK=off GOTOOLCHAIN=local GOTELEMETRY=off
export GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0
export GOPROXY=off GOSUMDB=off GOMAXPROCS=1 TMPDIR="$w/tmp" GOTMPDIR="$w/tmp"
unset GODEBUG GOCOMPILEDEBUG GOCACHEPROG
(
  cd "$goroot/src/encoding/base64"
  printf '%s  %s\n' \
    e6437c7716ecd1ae91c9d10037362cab186e5873a6365b713e2d8c57d8fc32fc base64.go \
    74cca6ef2ce92919dd5a73d6198e702e662fffaae7a51e5e075419680c09f067 base64_test.go |
    sha256sum --check --strict
)
skeleton() {
  local out=$1 file
  mkdir -p -- "$out/src/encoding"
  for file in "$goroot"/*; do [[ $file == "$goroot/src" ]] || ln -s -- "$file" "$out/"; done
  for file in "$goroot/src"/*; do [[ $file == "$goroot/src/encoding" ]] || ln -s -- "$file" "$out/src/"; done
  for file in "$goroot/src/encoding"/*; do [[ $file == "$goroot/src/encoding/base64" ]] || ln -s -- "$file" "$out/src/encoding/"; done
  cp -R -- "$goroot/src/encoding/base64" "$out/src/encoding/"
}
for variant in effectful recursive dead-helper; do
  overlay="$w/$variant"
  skeleton "$overlay"
  tests="$overlay/src/encoding/base64/base64_test.go"
  python3 -IB - "$tests" "$variant" <<'PYTHON'
import sys
from pathlib import Path
p = Path(sys.argv[1])
text = p.read_text()
variant = sys.argv[2]
identity = "func stdRef(ref string) string {\n\treturn ref\n}"
if variant == "dead-helper":
    text += '\nfunc UncalledTableProbe() {\n\tfor _, row := range encodingTests { _ = row.conv("Zg==") }\n}\n'
else:
    assert text.count(identity) == 1
    body = {
        "effectful": "StdEncoding = URLEncoding; return ref",
        "recursive": 'if ref == "" { return ref }; return stdRef("")',
    }[variant]
    text = text.replace(identity, f"func stdRef(ref string) string {{ {body} }}")
    text += '\nfunc TestStoredCallbackProbe(t *testing.T) {\n\tfor _, row := range encodingTests { _ = row.conv("Zg==") }\n}\n'
p.write_text(text)
PYTHON
  root=TestStoredCallbackProbe
  [[ $variant != dead-helper ]] || root=TestEncode
  GOROOT="$overlay" go test -p 1 -count=1 -gcflags=all=-d=variablemakethreshold=0 -run "^$root$" -v \
    "$overlay/src/encoding/base64/base64.go" "$tests" >"$w/$variant.go.log"
  grep -q "^--- PASS: $root " "$w/$variant.go.log"
  omissions=()
  while read -r name; do
    [[ $name == "$root" ]] || omissions+=(--omit-unit-root "$name")
  done < <(sed -n 's/^func \(Test[A-Za-z0-9_]*\)(.*/\1/p' "$tests")
  args=(translate --source "$overlay/src" --package ./encoding/base64 --stock-stdlib
    --tests named-unit --test-file base64_test.go "${omissions[@]}" --closed-package-init
    --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none)
  status=0
  GOROOT="$overlay" "$cli" "${args[@]}" --out "$w/$variant.rust" >"$w/$variant.log" 2>&1 || status=$?
  if [[ $variant == dead-helper ]]; then
    [[ $status -eq 0 ]] || { cat "$w/$variant.log"; exit 1; }
    python3 -IB - "$w/$variant.rust" <<'PYTHON'
import json, sys
from pathlib import Path
out = Path(sys.argv[1])
ledger = json.loads((out/"go2rust-closed-stock-callable-table.json").read_bytes())
graph = json.loads((out/"go2rust-closed-stock-test-graph.json").read_bytes())
assert ledger["rows_in_go_init_order"] == 10
assert ledger["range_sites"] == 1 and ledger["direct_field_calls"] == 2
assert any(n.endswith(".UncalledTableProbe") for row in graph["omitted_test_helper_declarations"] for n in row["names"])
PYTHON
  else
    [[ $status -eq 2 && ! -e "$w/$variant.rust" ]] || { cat "$w/$variant.log"; exit 1; }
    grep -Fq 'closed stock callable table requires read-only nonrecursive callbacks' "$w/$variant.log"
  fi
  if [[ -n $previous ]]; then
    GOROOT="$overlay" "$previous" "${args[@]}" --out "$w/$variant.before" >"$w/$variant.before.log" 2>&1 ||
      { cat "$w/$variant.before.log"; exit 1; }
    if [[ $variant == dead-helper ]]; then
      python3 -IB - "$w/$variant.before/go2rust-closed-stock-callable-table.json" <<'PYTHON'
import json, sys
from pathlib import Path
ledger = json.loads(Path(sys.argv[1]).read_bytes())
assert ledger["range_sites"] == 2 and ledger["direct_field_calls"] == 3
PYTHON
    fi
  fi
  echo "Go passes; fixed translator handles $variant as expected"
done
