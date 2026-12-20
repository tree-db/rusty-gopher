#!/usr/bin/env bash
set -euo pipefail
[[ $# == 3 ]] || { echo "usage: $0 BASELINE CANDIDATE FRESH_OUTPUT" >&2; exit 2; }
baseline=$1; candidate=$(realpath "$2")
if [[ $baseline != - ]]; then baseline=$(realpath "$baseline"); fi
mkdir "$3"; out=$(realpath "$3")
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
mkdir "$w"/{home,rust-only,stock,control}
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1
export CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local GOTELEMETRY=off
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR RUSTFLAGS CARGO_ENCODED_RUSTFLAGS
[[ $(go version) == "go version go1.26.3 linux/amd64" ]]
[[ $(rustc --version | awk '{print $2}') == 1.93.1 ]]
s="$(go env GOROOT)/src/slices/example_test.go"
[[ $(sha256sum "$s" | cut -d' ' -f1) == 8eb8bbd5ea66aa8c63fcfbb9ca4c1f961a30f4f202f36c175fad993adc7cc3d2 ]]
go test -p 1 -v -count=1 -run '^Example(ContainsFunc|IndexFunc)$' slices >"$out/stock-go.log" 2>&1
for name in ExampleContainsFunc ExampleIndexFunc; do grep -F -- "--- PASS: $name" "$out/stock-go.log"; done
cp "$s" "$w/stock/example_test.go"
printf 'module example.invalid/stock-slices-probe\n\ngo 1.26.3\n' >"$w/stock/go.mod"
printf 'package slices\n' >"$w/stock/stock.go"
if [[ $baseline != - ]]; then
  rc=0
  "$baseline" translate --source "$w/stock" --package . --tests examples --example-root ExampleContainsFunc --example-root ExampleIndexFunc --postprocess none --out "$w/baseline" >"$out/baseline.log" 2>&1 || rc=$?
  [[ $rc == 2 && ! -e "$w/baseline" ]]
fi
for name in "$out/stock" "$w/repeat"; do
    "$candidate" translate --source "$w/stock" --package . --tests examples --example-root ExampleContainsFunc --example-root ExampleIndexFunc --postprocess none --out "$name"
done
diff -rq "$out/stock" "$w/repeat"
python3 -I -B - "$s" "$out/stock" <<'PY'
import hashlib, json, sys
from pathlib import Path
source, out = map(Path, sys.argv[1:])
m = json.loads((out/'go2rust-manifest.json').read_bytes())
r = next(r for r in m['files'] if r['go']=='example_test.go')
assert r['sha256']==hashlib.sha256(source.read_bytes()).hexdigest()
assert r['role']=='test'
generated = (out/r['rust']).read_text()
assert generated.count('crate::go_slices::index_func(')==3
selection=json.loads((out/'go2rust-test-selection.json').read_bytes())
assert sorted(r['name'] for r in selection['roots'] if r['selected'])==['ExampleContainsFunc','ExampleIndexFunc']
PY
printf 'module example.invalid/slice-predicate-oracle\n\ngo 1.26.3\n' >"$w/control/go.mod"
cat >"$w/control/main.go" <<'GO'
package main
import (
 "fmt"
 "slices"
)
func main() {
 s:=[]int{1,2,3}
 alias:=s
 trace:=[]int{0,0,0}
 idx:=slices.IndexFunc(s,func(x int)bool{
   if x==1 { alias[1]=20; trace[0]=1 }
   if x==20 { trace[1]=1 }
   if x==3 { trace[2]=1 }
   return x==20
 })
 fmt.Println(idx, s[1], trace[0],trace[1],trace[2])
 s2:=[]int{1,2,3}
 alias2:=s2
 trace2:=[]int{0,0,0}
 found:=slices.ContainsFunc(s2,func(x int)bool{
   if x==1 { alias2[1]=20; trace2[0]=1 }
   if x==20 { trace2[1]=1 }
   if x==3 { trace2[2]=1 }
   return x==20
 })
 fmt.Println(found, s2[1], trace2[0],trace2[1],trace2[2])
 var n []int
 empty:=[]int{}
 emptyIndex:=slices.IndexFunc(n,nil)
 emptyContains:=slices.ContainsFunc(empty,nil)
 fmt.Println(emptyIndex,emptyContains)
 scan:=[]int{0}
 missing:=slices.IndexFunc(s,func(x int)bool{scan[0]++;return x<0})
 fmt.Println(missing,scan[0])
}
GO
(cd "$w/control"; go run -p 1 .) >"$out/control-go.log"
printf '1 20 1 1 0\ntrue 20 1 1 0\n-1 false\n-1 3\n' | cmp - "$out/control-go.log"
"$candidate" translate --source "$w/control" --package . --tests omit --postprocess none --out "$out/control"
sys="$(rustc --print sysroot)/bin"
for t in cargo rustc rustdoc; do ln -s "$sys/$t" "$w/rust-only/$t"; done
for t in cc gcc ar as ld; do ln -s "$(realpath "$(command -v "$t")")" "$w/rust-only/$t"; done
! PATH="$w/rust-only" command -v go
native() {
    local target=$1; shift
    env -i PATH="$w/rust-only" HOME="$w/home" CARGO_HOME="$w/home/.cargo" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings CARGO_TARGET_DIR="$target" "$w/rust-only/cargo" "$@"
}
for mode in debug release; do
  opt=(); if [[ $mode == release ]]; then opt+=(--release); fi
  native "$w/target-stock" test --quiet --offline --locked --manifest-path "$out/stock/Cargo.toml" --lib "${opt[@]}" >"$out/stock-rust-$mode.log" 2>&1
  grep -F '2 passed; 0 failed' "$out/stock-rust-$mode.log"
  native "$w/target-control" run --quiet --offline --locked --manifest-path "$out/control/Cargo.toml" "${opt[@]}" >"$out/control-rust-$mode.log" 2>"$out/control-build-$mode.log"
  cmp "$out/control-go.log" "$out/control-rust-$mode.log"
done
cp -a "$out/control" "$w/mutant"
python3 - "$w/mutant/src/go_slices.rs" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()
a='    let len = s.len();\n    for i in 0..len {\n        let item = s.get(i as usize);'
assert s.count(a)==1
p.write_text(s.replace(a,'    let items = s.to_vec();\n    for i in 0..items.len() as i64 {\n        let item = items[i as usize].clone();'))
PY
native "$w/target-mutant" run --quiet --offline --locked --manifest-path "$w/mutant/Cargo.toml" >"$out/mutant.log" 2>"$out/mutant-build.log"
awk 'NR==1 { if ($1 != -1) exit 1 } NR==2 { if ($1 != "false") exit 1 } END { if (NR != 4) exit 1 }' "$out/mutant.log"
! cmp -s "$out/control-go.log" "$out/mutant.log"
echo 'PASS: two byte-pinned original slices examples; alias, short-circuit, nil, and snapshot mutant controls'
