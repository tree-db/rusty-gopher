#!/usr/bin/env bash
set -euo pipefail
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
c=$(realpath -e "$1")
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
export GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1
sys=$(rustc --print sysroot)/bin
[[ $(go env GOVERSION) = go1.26.3 && $("$sys/rustc" --version | awk '{print $2}') = 1.93.1 ]]
translate() { "$c" translate --source "$1" --package . --tests omit --postprocess none --out "$2"; }
fixture="$d/fixtures/sorted-map-key-range"
(cd "$fixture"; go run -p 1 .) >"$w/go"
python3 -I - "$w/go" <<'PY'
from pathlib import Path
import sys
actual=Path(sys.argv[1]).read_bytes()
expected=b'map evaluated\nmap evaluated\n0 "\\x00"\n1 "z"\n2 "\\xff"\n0\n1\n2\n2\n'
if actual != expected:
    raise SystemExit(actual)
PY
translate "$fixture" "$w/rust"
translate "$fixture" "$w/again"
diff -rq "$w/rust" "$w/again"
for mode in debug release; do
 opts=(); [[ $mode != release ]] || opts+=(--release)
 (cd "$w/rust"; env PATH="$sys:/usr/bin:/bin" CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$sys/cargo" build --quiet --offline --locked -j1 "${opts[@]}")
 env -i PATH=/nonexistent "$w/rust/target/$mode/go2rust-output" >"$w/$mode"
 cmp "$w/go" "$w/$mode"
done
for control in index named; do
 mkdir "$w/$control"
 cp "$fixture/go.mod" "$w/$control/go.mod"
 printf 'package main\nimport("fmt";"maps";"slices")\n' >"$w/$control/main.go"
 if [[ $control = index ]]; then
  echo 'func main(){fmt.Println(slices.Sorted(maps.Keys(map[int]int{3:4}))[0])}' >>"$w/$control/main.go"
  why='generic function values are not lowered'
 else
  echo 'type key int; func main(){for _, k := range slices.Sorted(maps.Keys(map[key]int{3:4})){fmt.Println(k)}}' >>"$w/$control/main.go"
  why='sorted map key range requires builtin integer or string keys'
 fi
 (cd "$w/$control"; go run -p 1 .) | cmp - <(printf '3\n')
 rc=0; translate "$w/$control" "$w/$control-out" >"$w/$control.err" 2>&1 || rc=$?
 [[ $rc = 2 && ! -e "$w/$control-out" && ! -L "$w/$control-out" ]]
 grep -Fq "$why" "$w/$control.err"
done
mkdir "$w/ordering"
cp "$fixture/go.mod" "$w/ordering/go.mod"
cat >"$w/ordering/main.go" <<'GO'
package main
import ("fmt";"maps";"slices")
func H(m map[int]int, b []byte) int {
    for range slices.Sorted(maps.Keys(m)) { b[0] = 7 }
    return len(m)
}
func F(d int, m map[int]int, b []byte) (int,int) { return 1/d,H(m,b) }
func main() {
    b:=make([]byte,1)
    defer func(){ if recover()!=nil { fmt.Println(b[0]) } }()
    F(0,map[int]int{1:4},b)
}
GO
(cd "$w/ordering"; go run .) | cmp - <(printf '7\n')
sed -i '/^func main()/,$d' "$w/ordering/main.go"
sed -i 's/package main/package probe/;s/"fmt";//' "$w/ordering/main.go"
(cd "$w/ordering"; go test . >/dev/null)
rc=0; translate "$w/ordering" "$w/ordering-out" >"$w/ordering.err" 2>&1 || rc=$?
[[ $rc = 2 && ! -e "$w/ordering-out" ]]
grep -Fq 'sorted map key graph mixes calls with potentially trapping operands' "$w/ordering.err" || { cat "$w/ordering.err" >&2; exit 1; }
echo 'PASS: exact range-only Sorted(Keys), sorted snapshot, nil/empty, explicit loop indices, early break, once, and atomic escaping/defined-key refusals'
