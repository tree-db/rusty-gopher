#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
unset CARGO_TARGET_DIR
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOFLAGS= GOAMD64=v1
(cd "$d"; go build -buildvcs=false -trimpath -o "$w/rusty" .)
mkdir "$w/go"
printf 'module example.org/test-result\ngo 1.26.0\n' >"$w/go/go.mod"
cat >"$w/go/graph.go" <<'GO'
package graph
import "errors"
type Item struct {
 Count int
 Names []string
 IDs map[string]int
}
func open(on bool, p *Item) (*Item,error) {
 if on { return p,nil }
 return nil,errors.New("BAD GRAPH")
}
GO
cat >"$w/go/require_test.go" <<'GO'
package graph
import "testing"
func require(t *testing.T, on bool, p *Item) *Item {
 t.Helper()
 q,err:=open(on,p)
 if err!=nil {t.Fatal(err)}
 return q
}
func forward(on bool, p *Item, t *testing.T) (q *Item) {
 t.Helper()
 if on {q=require(t,true,p)}
 return
}
GO
src="$w/go/behavior_test.go"
cat >"$src" <<'GO'
package graph
import "testing"
func TestPointer(t *testing.T) {
 p:=&Item{Count:3,Names:[]string{"front"},IDs:map[string]int{"old":1}}
 q:=forward(true,p,t)
 if q==nil {t.Fatal("pointer result disappeared")}
 q.Count=4
 q.Names[0]="changed"
 q.IDs["old"]=2
 if p.Count!=4 || p.Names[0]!="changed" || p.IDs["old"]!=2 {t.Fatal("result detached from caller")}
 old:=*q
 q.Names=[]string{"new"}
 q.IDs=map[string]int{"new":9}
 if old.Names[0]!="changed" || old.IDs["old"]!=2 {t.Fatal("copied record adopted a rebound header")}
 if forward(false,p,t)!=nil || require(t,true,nil)!=nil {t.Fatal("nil result became nonnil")}
}
GO
native() { (cd "$w/go";go test -buildvcs=false -count=1 -v "$@" .); }
translate() { "$w/rusty" translate --source "$w/go" --out "$w/$1"; }
rust() {
 local flags=()
 if [[ $2 == release ]];then flags=(--release);fi
 cargo test --offline --locked --manifest-path "$w/$1/Cargo.toml" "${flags[@]}" -- --test-threads=1 --nocapture
}
native >"$w/valid-go" 2>&1
translate valid
translate repeat
diff -ru "$w/valid" "$w/repeat"
cargo build --offline --locked --manifest-path "$w/valid/Cargo.toml"
for mode in debug release;do
 rust valid "$mode" >"$w/valid-$mode" 2>&1 || { cat "$w/valid-$mode";exit 1; }
 grep -Fq '1 passed; 0 failed' "$w/valid-$mode"
done

cat >"$w/go/fatal_test.go" <<'GO'
package graph
import ("fmt";"testing")
func TestFatal(t *testing.T) {
 a:=t.Run("fatal",func(c *testing.T){
  p:=require(c,false,nil)
  fmt.Println("SHOULD-NOT-RETURN", p==nil)
 })
 b:=t.Run("next",func(c *testing.T){
  p:=require(c,true,&Item{Count:9})
  fmt.Println("NEXT-COUNT", p.Count)
 })
 fmt.Println("RESULTS",a,b)
}
GO
if native >"$w/fail-go" 2>&1;then exit 1;fi
translate failure
for mode in debug release;do
 if rust failure "$mode" >"$w/fail-$mode" 2>&1;then exit 1;fi
 grep -Fq '1 passed; 1 failed' "$w/fail-$mode"
done
for f in "$w/fail-go" "$w/fail-debug" "$w/fail-release";do
 grep -Fq 'BAD GRAPH' "$f"
 grep -Fq 'NEXT-COUNT 9' "$f"
 grep -Fq 'RESULTS false true' "$f"
 if grep -Fq 'SHOULD-NOT-RETURN' "$f";then exit 1;fi
done

for tc in tuple escape nilhandle iface;do
 case "$tc" in
  tuple) code='func bad(t *testing.T) (int,int) {t.Helper();return 1,2}'; msg='supports one result only' ;;
  escape) code='func TestEscape(t *testing.T) {_=require}'; msg='test helper may only be invoked directly' ;;
  nilhandle) code='func TestNilHandle(t *testing.T) {_=require(nil,true,nil)}'; msg='only receive the active testing.T handle' ;;
  iface) code='type Good struct{n int};func(g Good)Get()int{return g.n};func bad(t *testing.T) interface{Get() int} {t.Helper();return Good{}}'; msg='non-scalar or named type' ;;
 esac
 printf 'package graph\nimport "testing"\n%s\n' "$code" >"$w/go/fatal_test.go"
 native -run '^$' >"$w/no-run-go" 2>&1
 if translate "$tc" >"$w/diag" 2>&1;then exit 1;fi
 grep -Fq '"code":"unsupported"' "$w/diag"
 grep -Fq "$msg" "$w/diag" || { cat "$w/diag";exit 1; }
 test ! -e "$w/$tc"
done
echo 'PASS: direct cross-file helper results preserve pointers, nil, header and record copies; typed fatal, four refusals'
