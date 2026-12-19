#!/usr/bin/env bash
set -euo pipefail
d=$(pwd -P); c=$(realpath -e "$1")
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
export GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1
sys=$(rustc --print sysroot)/bin
[[ $(go env GOVERSION) = go1.26.3 && $("$sys/rustc" --version | awk '{print $2}') = 1.93.1 ]]
translate() { "$c" translate --source "$1" --package . --tests omit --postprocess none --out "$2"; }
both(){
 local label=$1 src=$2
 (cd "$src"; go run -p 1 .) >"$w/$label.go"
 translate "$src" "$w/$label-rs"; translate "$src" "$w/$label-repeat"
 diff -rq "$w/$label-rs" "$w/$label-repeat"
 for mode in debug release; do
  local opts=(); [[ $mode != release ]] || opts+=(--release)
  (cd "$w/$label-rs"; env PATH="$sys:/usr/bin:/bin" CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$sys/cargo" build --quiet --offline --locked -j1 "${opts[@]}")
  env -i PATH=/nonexistent "$w/$label-rs/target/$mode/go2rust-output" >"$w/$label.$mode"
  cmp "$w/$label.go" "$w/$label.$mode"
 done
}
both shallow "$d/fixtures/maps-clone"
printf 'true false\ncalled once\n1 2 4 0 3 0\n6\n1 0\n16\n' | cmp - "$w/shallow.go"
mkdir "$w/mixed" "$w/order"
cp "$d/fixtures/maps-clone/go.mod" "$w/mixed/"
cp "$d/fixtures/maps-clone/go.mod" "$w/order/"
cat >"$w/mixed/main.go" <<'GO'
package main
import ("bytes";"fmt";"maps";"strconv")
func main(){
 s:="ababa"; n:=bytes.Count([]byte(s),[]byte{'a'})
 c:=maps.Clone(map[string]int{"a":3}); v:=c["a"]
 fmt.Println(n,strconv.Itoa(v))
}
GO
both mixed "$w/mixed"
printf '3 3\n' | cmp - "$w/mixed.go"
cat >"$w/order/main.go" <<'GO'
package main
import ("fmt";"maps")
func seen() int {fmt.Println("before divide");return len(maps.Clone(map[string]int{"a":2}))}
func main(){var k int;fmt.Println(1/k+seen())}
GO
if (cd "$w/order"; go run -p 1 .) >"$w/order.out" 2>"$w/order.err"; then exit 1; fi
printf 'before divide\n' | cmp - "$w/order.out"
grep -Fq 'integer divide by zero' "$w/order.err"
rc=0; translate "$w/order" "$w/atomic" >"$w/refusal" 2>&1 || rc=$?
[[ $rc = 2 && ! -e "$w/atomic" && ! -L "$w/atomic" ]]
grep -Fq 'maps.Clone graph mixes calls with potentially trapping operands' "$w/refusal"
echo 'PASS: nil/empty, single evaluation, shallow alias, unqualified shadow, mixed Count/Itoa, atomic order, Go-free debug/release.'
