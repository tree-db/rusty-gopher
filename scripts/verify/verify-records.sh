#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
(cd "$d";go build -buildvcs=false -trimpath -o "$w/rusty" .)
g="$w/go";mkdir "$g"
printf 'module example.org/record-trial\ngo 1.26.0\n' >"$g/go.mod"
cat >"$g/types.go" <<'GO'
package main
type record[T any] struct{ Mark int; Value T }
type phantom[T any] struct{ Mark int }
type flat struct {Name string; X int}
type measured struct {F float64}
var table=[]record[flat]{{Mark:2,Value:flat{"a",1}},{3,flat{X:24}}}
func sum(rows []record[flat]) int {
 s:=0
 for _,row:=range rows { row.Value.X++; s+=row.Value.X }
 return s
}
GO
cat >"$g/main.go" <<'GO'
package main
import "fmt"
func main(){
 var nils []record[int]
 empty:=[]record[int]{}
 fmt.Println(nils==nil,empty==nil)
 for i,r:=range table {fmt.Println(i,r.Mark,r.Value.Name,r.Value.X)}
 fmt.Println(sum((table)),sum(table))
 a:=record[int]{1,2}
 b:=a;b.Value=3
 c:=record[int64]{1,3}
 fmt.Println(a.Value,b.Value,c.Value)
 var x phantom[int]
 var y phantom[int64]
 fmt.Println(x.Mark,y.Mark)
 var z record[flat];fmt.Println(z.Value.Name,z.Value.X)
 var u record[byte]
 var v record[uint8]
 fmt.Println(u==v)
 w:=nils; _=w
 s:=make([]record[flat],0,1)
 s=append(s,record[flat]{0,flat{"label",2}},record[flat]{1,flat{"value",3}})
 t:=s;t[0]=record[flat]{0,flat{"aliased",44}}
 fmt.Println(cap(s),s[0].Value.Name,s[0].Value.X)
 zz:=0.0
 non:=record[measured]{Value:measured{F:zz/zz}}
 fmt.Println(non==non)
}
GO
cat >"$g/main_test.go" <<'GO'
package main
import "testing"
func TestTestOnlyType(t *testing.T) {
 var r record[bool]
 if r.Value {t.Errorf("expected %v",false)}
}
GO
(cd "$g";go build -buildvcs=false -gcflags=all=-d=variablemakethreshold=0 -o "$w/test-go" .;go test -buildvcs=false -count=1 .)
"$w/test-go" >"$w/go.out"
for dst in rust repeat; do
 "$w/rusty" translate --source "$g" --append-profile go1.26.3-linux-amd64-v1-heap --out "$w/$dst"
done
diff -ru "$w/rust" "$w/repeat"
python3 - "$w/rust/go2rust-generic-records.json" <<'PY'
import json,sys
r=json.load(open(sys.argv[1]))
assert len(r)==8 and len({x['rust_symbol'] for x in r})==8,r
for name,args in [('record','int'),('record','int64'),('phantom','int'),('phantom','int64'),('record','uint8'),('record','bool')]:
 s=[x for x in r if x['type']==name and x['go_type_args']==[args]]
 assert len(s)==1 and bool(s[0].get('test_only'))==(args=='bool'),s
PY
for mode in debug release;do
 flags=();if [[ "$mode" = release ]];then flags=(--release);fi
 cargo test --offline --locked "${flags[@]}" --manifest-path "$w/rust/Cargo.toml"
 cargo run --quiet --offline --locked "${flags[@]}" --manifest-path "$w/rust/Cargo.toml" >"$w/rust.out"
 cmp "$w/go.out" "$w/rust.out"
done

# Generic records stay private even through named Go slices and wrappers.
mkdir -p "$w/visibility"
printf 'module example.org/visibility\ngo 1.26.0\n' >"$w/visibility/go.mod"
cat >"$w/visibility/r.go" <<'GO'
package visibility
type r[T any] struct{V T}
type Rows []r[int]
type Box struct{Inner Rows}
func RowsOf() Rows {return Rows{{1}} }
func BoxOf() Box {return Box{Inner:RowsOf()}}
func (r Rows) Len() int{return len(r)}
func Count() int{b:=BoxOf();return b.Inner.Len()+b.Inner[0].V-1}
GO
printf 'package visibility\nimport "testing"\nfunc TestCount(t *testing.T){if Count()!=1{t.Errorf("count")}}\n' >"$w/visibility/r_test.go"
(cd "$w/visibility";go test -buildvcs=false -count=1 ./...)
"$w/rusty" translate --source "$w/visibility" --out "$w/vis-rust"
RUSTFLAGS=-Dprivate_interfaces cargo check --offline --locked --manifest-path "$w/vis-rust/Cargo.toml"
cargo test --offline --locked --manifest-path "$w/vis-rust/Cargo.toml"
pkg=$(sed -n 's/^pub mod \(p_[a-f0-9]*\);$/\1/p' "$w/vis-rust/src/lib.rs")
test -n "$pkg"
mkdir "$w/vis-rust/examples"
printf 'fn main(){assert_eq!(go2rust_output::%s::g_Count(),1); }\n' "$pkg" >"$w/vis-rust/examples/downstream.rs"
cargo run --offline --locked --manifest-path "$w/vis-rust/Cargo.toml" --example downstream
for symbol in g_RowsOf g_BoxOf _g_slice_526f7773_4c656e;do
 printf 'fn main(){let _ = go2rust_output::%s::%s;}\n' "$pkg" "$symbol" >"$w/vis-rust/examples/downstream.rs"
 if cargo check --offline --locked --manifest-path "$w/vis-rust/Cargo.toml" --example downstream >"$w/private.log" 2>&1;then exit 1;fi
 grep -Eq "(function|function import) .*($symbol).* is private" "$w/private.log"
done

mkdir "$w/bad"
printf 'module example.org/record-refuse\ngo 1.26.0\n' >"$w/bad/go.mod"
for case in store alias expose forward method tagged pointer typealias impure cmp; do
 case "$case" in
 store) src='type r[T any]struct{V T};var rows=[]r[int]{{1}};func f(x []r[int]){for range x{};x[0].V=0};func main(){f(rows)}' ;;
 alias) src='type r[T any]struct{V T};var rows=[]r[int]{{1}};func main(){x:=rows;_=x}' ;;
 expose) src='type r[T any]struct{V T};var rows=[]r[int]{{1}};func f(x []r[int])[]r[int]{for range x{};return x};func main(){_=f(rows)}' ;;
 forward) src='type r[T any]struct{V T};var rows=[]r[int]{{1}};func g(x []r[int]){};func f(x []r[int]){for range x{};g(x)};func main(){f(rows)}' ;;
 method) src='type r[T any]struct{V T};func(v r[T])F()T{return v.V};func main(){_=r[int]{1}.F()}' ;;
 tagged) src='type r[T any]struct{V T `json:"v"`};func main(){_=r[int]{1}}' ;;
 pointer) src='type r[T any]struct{V T};func main(){_=r[*int]{nil}}' ;;
 typealias) src='type r[T any]struct{V T};type alias=r[int];func main(){_=alias{}}' ;;
 impure) src='type r[T any]struct{V T};func f() int{return 1};var rows=[]r[int]{{f()}};func main(){for range rows{}}' ;;
 cmp) src='import "cmp";func main(){_=cmp.Compare(1.0,2.0)}' ;;
 esac
 printf 'package main\n%s\n' "$src" >"$w/bad/main.go"
 (cd "$w/bad";go build -buildvcs=false -o "$w/go-bad" .)
 if "$w/rusty" translate --source "$w/bad" --out "$w/$case" >"$w/$case.log" 2>&1; then exit 1;fi
 grep -q '"code":"unsupported"' "$w/$case.log"
 test ! -e "$w/$case"
done
echo 'PASS: concrete generic record identity and native equality; read-only record tables and copy/alias semantics; 10 stock-Go-valid refusal controls'
