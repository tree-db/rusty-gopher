#!/usr/bin/env bash
# Usage: verify-package-init.sh [CANDIDATE_GO2RUST]
# Without candidate, capture/check the pinned original Go command and test.
set -euo pipefail
[[ $# -le 1 ]] || exit 2
root=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
fixture="$root/oracle/package-init"
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
mkdir -- "$w/src" "$w/tmp" "$w/tools" "$w/cargo"
export GOENV=off GOWORK=off GOTOOLCHAIN=local GOTELEMETRY=off
export GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0
export GOPROXY=off GOSUMDB=off GOMAXPROCS=1 TMPDIR="$w/tmp" GOTMPDIR="$w/tmp"
unset GODEBUG GOCOMPILEDEBUG GOCACHEPROG
for path in first.go second.go init_test.go; do
  cp -- "$fixture/$path.in" "$w/src/$path"
  cmp -- "$fixture/$path.in" "$w/src/$path"
done
printf 'module example.invalid/initfloor\n\ngo 1.26.3\n' >"$w/src/go.mod"
(
  cd "$w/src"
  go build -p 1 -buildvcs=false -o "$w/reference" .
  go test -p 1 -count=1 -run '^TestPublishedInitialization$' -v . >"$w/go-test.log"
)
grep -q '^--- PASS: TestPublishedInitialization ' "$w/go-test.log"
"$w/reference" >"$w/go.stdout" 2>"$w/go.stderr"
test ! -s "$w/go.stdout"
printf 'pair;late;build; 9 7\n10 4 false\n5 true\ntrue 5\n' | cmp - "$w/go.stderr"
if [[ $# == 0 ]]; then
  echo 'Pinned Go: original command and named Go root passed (candidate not exercised).'
  exit 0
fi
cli=$(realpath -e -- "$1")
[[ $(rustc --version) == 'rustc 1.93.1 '* ]]
"$cli" translate --source "$w/src" --package . --tests unit-examples --closed-package-init --postprocess none --out "$w/crate"
python3 -IB - "$w/src" "$w/crate" <<'PY'
import hashlib, json, sys
from pathlib import Path
source, crate = map(Path, sys.argv[1:])
manifest = json.loads((crate/"go2rust-manifest.json").read_bytes())
rows = {row["go"]: row for row in manifest["files"]}
assert set(rows) == {"first.go", "second.go", "init_test.go"}
for path, row in rows.items():
    assert hashlib.sha256((source/path).read_bytes()).hexdigest() == row["sha256"]
    assert (crate/row["rust"]).is_file()
selection = json.loads((crate/"go2rust-test-selection.json").read_bytes())
assert [row["name"] for row in selection["roots"] if row["selected"]] == ["TestPublishedInitialization"]
PY
for case in concurrent library multi-root pointer-order scalar-order; do
  cp -R -- "$w/src" "$w/$case"
done
python3 -IB - "$w" <<'PY'
from pathlib import Path
import sys
w = Path(sys.argv[1])
p = w/"concurrent/first.go"
src = p.read_bytes()
needle = b"func main() {"
assert src.count(needle) == 1
p.write_bytes(src.replace(needle, needle+b"\n\tgo func(){ _ = Published }()", 1))
for p in (w/"library").glob("*.go"):
    source = p.read_bytes()
    assert source.startswith(b"package main\n")
    p.write_bytes(source.replace(b"package main\n", b"package initlib\n", 1))
with (w/"multi-root/init_test.go").open("a") as f:
    f.write("\nfunc TestOtherRoot(t *testing.T) { if Observed != 7 { t.Fatal(\"wrong init\") } }\n")
for case, expr, result, mutation in (
    ("pointer-order", "Published", "*Entry", "Published = nil; return nil"),
    ("scalar-order", "Observed", "int", "Observed = 99; return 99"),
):
    p = w/case/"first.go"
    src = p.read_bytes().decode()
    src = src.replace("func main() {", "func main() {\n"
        f'    if {expr} == reorder() {{ println("same") }} else {{ println("different") }}\n'
        "    return\n", 1)
    src += f"\nfunc reorder() {result} {{ {mutation} }}\n"
    p.write_text(src)

PY
for case in concurrent library multi-root pointer-order scalar-order; do
  (cd "$w/$case"; go test -p 1 -run '^$' .)
  status=0
  "$cli" translate --source "$w/$case" --package . --tests unit-examples --closed-package-init --postprocess none --out "$w/$case.denied" >"$w/$case.out" 2>"$w/$case.err" || status=$?
  test "$status" -eq 2
  test ! -e "$w/$case.denied"
  grep -Fq '"code":"closed-package-init"' "$w/$case.err"
done
for case in pointer-order scalar-order; do
  (cd "$w/$case"; go run .) >"$w/$case.go.stdout" 2>"$w/$case.go.stderr"
  test ! -s "$w/$case.go.stdout"
  printf 'same\n' | cmp - "$w/$case.go.stderr"
  grep -Fq 'separate mutable package or pointer reads from sibling calls' "$w/$case.err"
done
grep -Fq 'goroutines and channel operations' "$w/concurrent.err"
grep -Fq 'library globals are not admitted' "$w/library.err"
grep -Fq 'exactly one original same-package unit root' "$w/multi-root.err"
rm -r -- "$w/src" "$w/concurrent" "$w/library" "$w/multi-root" "$w/pointer-order" "$w/scalar-order"
sys=$(rustc --print sysroot)/bin
for command in rustc rustdoc cargo; do ln -s -- "$sys/$command" "$w/tools/$command"; done
for command in cc gcc as ar ld; do ln -s -- "$(command -v "$command")" "$w/tools/$command"; done
! PATH="$w/tools" command -v go
native=(env -i "PATH=$w/tools" "HOME=$w" "CARGO_HOME=$w/cargo" "TMPDIR=$w/tmp" CARGO_BUILD_JOBS=1 CARGO_NET_OFFLINE=true)
for profile in debug release; do
  flags=()
  [[ $profile == debug ]] || flags+=(--release)
  (
    cd "$w/crate"
    "${native[@]}" cargo test --offline --locked "${flags[@]}" -- --test-threads=1 >"$w/$profile.test"
    "${native[@]}" cargo build --offline --locked "${flags[@]}" --bins
    binary=$("${native[@]}" cargo metadata --offline --locked --format-version 1 --no-deps |
      python3 -IB -c 'import json,sys; (name,)=[t["name"] for p in json.load(sys.stdin)["packages"] for t in p["targets"] if "bin" in t["kind"]]; print(name)')
    "${native[@]}" "target/$profile/$binary" >"$w/$profile.stdout" 2>"$w/$profile.stderr"
  )
  grep -Eq '^test (.*::)?(g_)?(TestPublishedInitialization|test_published_initialization) \.\.\. ok$' "$w/$profile.test"
  cmp -- "$w/go.stdout" "$w/$profile.stdout"
  cmp -- "$w/go.stderr" "$w/$profile.stderr"
done
echo 'Actual candidate: eager package initialization and named root matched Go in Rust debug/release; 5 unsafe scope/order controls refused atomically.'
