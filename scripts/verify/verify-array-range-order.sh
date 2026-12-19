#!/usr/bin/env bash
# Array ranges must not reverse order among actually evaluated operands.
# Optional first argument: exact old compiler for independent reproduction.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
old=${1:-}
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR
test "$(go env GOVERSION GOOS GOARCH | paste -sd /)" = go1.26.3/linux/amd64
(cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -trimpath -gcflags=example.invalid/go2rust/...=-l -o "$w/gopher" .)
mkdir -p "$w/go" "$w/empty"
printf 'module example.org/array-range-order\ngo 1.26.0\n' >"$w/go/go.mod"
cat >"$w/go/support.go" <<'GO'
package main
import "fmt"
func tick() int {fmt.Println("TICK");return 3}
func need(v int) int {fmt.Println("NEED",v);return v}
func factory() [2]int {fmt.Println("FACTORY");return [2]int{6,7}}
GO
heap=go1.26.3-linux-amd64-v1-heap
go_build() {
 (cd "$w/go"; go build -p 1 -buildvcs=false -gcflags=all=-d=variablemakethreshold=0 -o "$w/go-probe" .)
}
translate() {
 local cli=$1 dest=$2; shift 2
 "$cli" translate --source "$w/go" --package . --postprocess none --out "$w/$dest" "$@"
}
native() {
 local dir=$1 mode=$2 flags=()
 if [[ "$mode" == release ]]; then flags+=(--release); fi
 RUSTFLAGS=-Awarnings cargo build --quiet --offline --locked "${flags[@]}" --manifest-path "$w/$dir/Cargo.toml" || return
 (cd "$w/empty"; env -i PATH="$w/empty" "$w/$dir/target/$mode/go2rust-output")
}
literal() {
 local locals=$1 header=$2 body=$3
 cat >"$w/go/main.go" <<GO
package main
import "fmt"
func main() {
 $locals
 $header { fmt.Println("BODY", $body) }
}
GO
}
for kind in values explicit-blank evaluated-index;do
 case "$kind" in
 values) bindings='i,v:='; body="i,v";;
 explicit-blank) bindings='i,_:='; body="i";;
 evaluated-index) bindings='i:='; body="i";;
 esac
 literal 'z:=0' "for $bindings range [2]int{1/z,tick()}" "$body"
 go_build
 if "$w/go-probe" >"$w/go-trap.out" 2>"$w/go-trap.err";then exit 1;fi
 test "$(cat "$w/go-trap.out")" = TICK
 grep -Fq 'integer divide by zero' "$w/go-trap.err"
 if [[ "$kind" == values && -n "$old" ]]; then
  translate "$old" before
  for mode in debug release;do
   if native before "$mode" >"$w/pre-$mode.out" 2>"$w/pre-$mode.err";then exit 1;fi
   test ! -s "$w/pre-$mode.out"
   grep -Fq 'attempt to divide by zero' "$w/pre-$mode.err"
  done
  echo 'Pre-fix: pinned Go prints TICK; old Rust traps first in both profiles'
 fi
 if translate "$w/gopher" "denied-$kind" >"$w/diag" 2>&1;then exit 1;fi
 grep -Fq 'array range operand mixes calls with potentially trapping operands' "$w/diag"
 test ! -e "$w/denied-$kind"
done
cat >"$w/go/main.go" <<'GO'
package main
import "fmt"
func main(){
 z:=0
 for i:=range [2]int{1/z,7}{fmt.Println("NOEVAL",i)}
 d:=2
 for i,v:=range [2]int{need(10/d),tick()}{fmt.Println("VALUES",i,v)}
 for i,_:=range [2]int{tick(),9}{fmt.Println("BLANK",i)}
 for i:=range factory(){fmt.Println("FACTORY INDEX",i)}
 var i,v int
 for i,v=range factory(){}
 fmt.Println("ASSIGNMENT",i,v)
}
GO
go_build
"$w/go-probe" >"$w/want"
cat >"$w/expected" <<'EXPECTED'
NOEVAL 0
NOEVAL 1
NEED 5
TICK
VALUES 0 5
VALUES 1 3
TICK
BLANK 0
BLANK 1
FACTORY
FACTORY INDEX 0
FACTORY INDEX 1
FACTORY
ASSIGNMENT 1 7
EXPECTED
cmp "$w/expected" "$w/want"
translate "$w/gopher" after
for kind in required explicit-blank;do
 if [[ "$kind" == required ]];then
  literal 'z:=0' 'for i:=range [2]int{need(1/z),tick()}' i
 else
  literal 'z:=0' 'for i,_:=range [2]int{1/z,7}' i
 fi
 go_build
 if "$w/go-probe" >"$w/go-required.out" 2>"$w/go-required.err";then exit 1;fi
 test ! -s "$w/go-required.out"
 grep -Fq 'integer divide by zero' "$w/go-required.err"
 translate "$w/gopher" "kept-$kind" --append-profile "$heap"
done
rm -rf "$w/go"
for mode in debug release;do
 native after "$mode" >"$w/got"
 cmp "$w/want" "$w/got"
 for kind in required explicit-blank;do
  if native "kept-$kind" "$mode" >"$w/got" 2>"$w/trap";then exit 1;fi
  test ! -s "$w/got"
  grep -Fq 'attempt to divide by zero' "$w/trap"
 done
done
echo 'PASS: evaluated array ranges fail closed for ambiguous call order; no-eval, blank, assignment and required operands match pinned Go'
