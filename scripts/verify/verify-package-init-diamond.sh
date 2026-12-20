#!/usr/bin/env bash
# Usage: bash scripts/verify/verify-package-init-diamond.sh BUILT_GO2RUST
set -euo pipefail
[[ $# -eq 1 ]] || exit 2
cli=$(realpath -e -- "$1")
root=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
[[ $(rustc --version) == 'rustc 1.93.1 '* ]]
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
mkdir -- "$w/source" "$w/tmp" "$w/tools" "$w/cargo"
export GOENV=off GOWORK=off GOTOOLCHAIN=local GOTELEMETRY=off
export GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0
export GOPROXY=off GOSUMDB=off GOMAXPROCS=1 TMPDIR="$w/tmp" GOTMPDIR="$w/tmp"
unset GODEBUG GOCOMPILEDEBUG GOCACHEPROG
python3 -IB - "$root/oracle/package-init-diamond" "$w" <<'PYTHON'
from pathlib import Path
import shutil
import sys
fixture, work = map(Path, sys.argv[1:])
source = work/"source"
for inp in sorted(fixture.rglob("*.go.in")):
    dst = source/inp.relative_to(fixture).with_suffix("")
    dst.parent.mkdir(parents=True, exist_ok=True)
    shutil.copyfile(inp, dst)
(source/"go.mod").write_text("module example.invalid/rginit\n\ngo 1.26.3\n")
for case in ("concurrent", "recover", "multi-test"):
    shutil.copytree(source, work/case)
with (work/"concurrent/y_state/state.go").open("a") as f:
    f.write("\nfunc worker() { go func(){ _ = Published }() }\n")
with (work/"recover/c_reader/reader.go").open("a") as f:
    f.write('''
func catches() { defer func(){ _ = recover() }(); panic("caught") }
''')
(work/"multi-test/main_test.go").write_text("""package main

import "testing"

func TestReadied(t *testing.T) {
    if observed != "ready;state;writer;reader;" { t.Fatal(observed) }
}
""")
PYTHON
(cd "$w/source"; go build -p 1 -buildvcs=false -o "$w/go-bin" .)
"$w/go-bin" >"$w/go.stdout" 2>"$w/go.stderr"
test ! -s "$w/go.stdout"
# b_ready is a blank import. Go's sorted-ready order puts it before y_state,
# although DFS rooted at a_writer would traverse y_state first.
printf 'ready;state;writer;reader; 4\n2 true true true\n7 2 true false\n19 19 7\ntrue\n' | cmp - "$w/go.stderr"
"$cli" translate --source "$w/source" --package . --tests omit --closed-package-init \
  --postprocess none --out "$w/crate"
python3 -IB - "$w/source" "$w/crate" <<'PYTHON'
import hashlib, json, sys
from pathlib import Path
source, crate = map(Path, sys.argv[1:])
rows = json.loads((crate/"go2rust-manifest.json").read_bytes())["files"]
expected = {str(p.relative_to(source)) for p in source.rglob("*.go")}
assert len(rows) == len(expected) == 6
assert {row["go"] for row in rows} == expected
for row in rows:
    assert hashlib.sha256((source/row["go"]).read_bytes()).hexdigest() == row["sha256"]
    assert (crate/row["rust"]).is_file()
PYTHON
for case in concurrent recover multi-test; do
  mode=omit
  if [[ $case == multi-test ]]; then
    mode=unit-examples
    (cd "$w/$case"; go test -p 1 -count=1 -run '^TestReadied$' .)
  else
    (cd "$w/$case"; go build -p 1 -buildvcs=false -o "$w/$case.go" .)
  fi
  status=0
  "$cli" translate --source "$w/$case" --package . --tests "$mode" --closed-package-init \
    --postprocess none --out "$w/$case.denied" >"$w/$case.out" 2>"$w/$case.err" || status=$?
  test "$status" -eq 2
  test ! -e "$w/$case.denied"
  grep -Fq '"code":"closed-package-init"' "$w/$case.err"
done
grep -Fq 'goroutines and channel operations' "$w/concurrent.err"
grep -Fq 'defer and recover are outside the closed dependency profile' "$w/recover.err"
grep -Fq 'the closed dependency profile requires omitted tests' "$w/multi-test.err"
rm -r -- "$w/source" "$w/concurrent" "$w/recover" "$w/multi-test"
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
    "${native[@]}" cargo build --offline --locked "${flags[@]}" --bins
    "${native[@]}" "target/$profile/go2rust-output" >"$w/$profile.stdout" 2>"$w/$profile.stderr"
  )
  cmp -- "$w/go.stdout" "$w/$profile.stdout"
  cmp -- "$w/go.stderr" "$w/$profile.stderr"
done
echo 'Six-package dependency diamond matches Go sorted-ready order, one published slot and alias/rebind behavior in both Go-free Rust profiles; three unsupported scopes refuse atomically.'
