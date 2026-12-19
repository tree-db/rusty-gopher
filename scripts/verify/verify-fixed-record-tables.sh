#!/usr/bin/env bash
set -euo pipefail
d=$(cd -- "$(dirname "$0")/../.." && pwd -P)
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
export GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOWORK=off GOTOOLCHAIN=local GOENV=off GOFLAGS= GOEXPERIMENT= GOPROXY=off GOMAXPROCS=1
export CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR GOCOMPILEDEBUG GODEBUG
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
test "$(rustc --version | awk '{print $2}')" = 1.93.1
compiler=${1:-"$w/gopher"}
if [[ $# == 0 ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -trimpath -gcflags=example.invalid/go2rust/...=-l -o "$compiler" .)
fi
s="$w/source"
allowed=(ok budget high negative)
refused=(write field address slice runtime dependent reference direct_order hidden_order large table_over string_over)
invalid=(duplicate static_bounds)
for p in keys rows "${allowed[@]}" "${refused[@]}" "${invalid[@]}"; do mkdir -p "$s/$p"; done
printf 'module example.org/record-table\ngo 1.26.0\n' >"$s/go.mod"
cat >"$s/keys/keys.go" <<'GO'
package keys
const Pick = 4
const Low uint8 = 17
GO
cat >"$s/rows/a_table.go" <<'GO'
package rows
import k "example.org/record-table/keys"
type Row struct { Lo, Hi uint8; Set bool; Label string; Weight float64 }
var Table = [9]Row{
 k.Pick+1.0: {Hi: Top, Label: "\x00\xff", Lo: k.Low},
 {1, 2, true, "six", 5.5},
 1: {Hi: 255, Lo: 128},
 {Set: true},
 Pick: (Row{Weight: -1.25, Lo: 33}),
}
var Empty = [0]Row{}
func At(Pick int) Row {return (Table)[Pick]}
GO
cat >"$s/rows/z_keys.go" <<'GO'
package rows
const Pick uint8 = 8
const Top uint8 = 191
GO
cat >"$s/ok/main.go" <<'GO'
package main
import (
 "fmt"
 r "example.org/record-table/rows"
)
func dump(i int, row r.Row) {
 fmt.Println(i,row.Lo,row.Hi,row.Set,fmt.Sprintf("%q",row.Label),row.Weight == 5.5,row.Weight == -1.25)
}
func index() int {fmt.Println("index evaluated"); return 5}
func main() {
 fmt.Println(len(r.Table),cap(r.Table),len(r.Empty))
 for i, x := range r.Table {dump(i,x)}
 x := r.Table[index()]
 dump(-1,x)
 copyOfTable := r.Table
 copyOfTable[5] = r.Row{Lo: 99}
 fmt.Println(copyOfTable[5].Lo,r.Table[5].Lo)
 y := r.At(8)
 dump(-2,y)
}
GO
cat >"$w/expected" <<'LINES'
9 9 0
0 0 0 false "" false false
1 128 255 false "" false false
2 0 0 true "" false false
3 0 0 false "" false false
4 0 0 false "" false false
5 17 191 false "\x00\xff" false false
6 1 2 true "six" true false
7 0 0 false "" false false
8 33 0 false "" false true
index evaluated
-1 17 191 false "\x00\xff" false false
99 17
-2 33 0 false "" false true
LINES
cat >"$s/budget/main.go" <<'GO'
package main
import ("fmt"; "strings")
type Word struct{ A,B int64 }
type Text struct{ A,B,C string; N int64 }
type Pair struct{ Lo,Hi byte }
type Cell struct{ X int64 }
var words = [4096]Word{4095: {A: 456,B: 42}}
var texts = [819]Text{818: {A: "warm", C: "cold:ice", N: 11}}
var pairs = [32768]Pair{32767: {7,255}}
var table = [1]Cell{{X: 5}}
func localTable() int64 { table := [1]Cell{{X:33}}; return table[0].X }
func shadowParam(table int64) int64 { return table }
func main() {
 w := words[len(words)-1]
 copyOfWords := words
 copyOfWords[4095] = Word{A: 12}
 fmt.Println(w.A,w.B,copyOfWords[4095].A,words[4095].A)
 t := texts[len(texts)-1]
 a,b,found := strings.Cut(t.C,":")
 fmt.Println(t.A,t.B,a,b,found,t.N)
 p := pairs[len(pairs)-1]
 fmt.Println(p.Lo,p.Hi)
 x := localTable()
 y := shadowParam(19)
 fmt.Println(x,y,table[0].X)
}
GO
printf '456 42 12 456\nwarm  cold ice true 11\n7 255\n33 19 5\n' >"$w/budget-expected"
cat >"$s/large/main.go" <<'GO'
package main
import "fmt"
type Row struct{ A,B int64 }
var table = [1048576]Row{1048575: {A:456, B:42}}
func main(){ n:=len(table)-1; fmt.Println(table[n].A,table[n].B) }
GO
cat >"$s/table_over/main.go" <<'GO'
package main
import "fmt"
type Row struct{ A,B int64 }
var table = [4097]Row{4096: {A:456, B:42}}
func main(){ n:=len(table)-1; fmt.Println(table[n].A,table[n].B) }
GO
cat >"$s/string_over/main.go" <<'GO'
package main
import "fmt"
type Row struct{ A,B,C string; N int64 }
var table = [820]Row{819: {A:"warm",C:"cold",N:11}}
func main(){ n:=len(table)-1; fmt.Println(table[n].A,table[n].C,table[n].N) }
GO
for p in high negative; do
 n=9; [[ $p != negative ]] || n=-1
 cat >"$s/$p/main.go" <<GO
package main
import ("fmt"; r "example.org/record-table/rows")
func index() int {fmt.Println("index once"); return $n}
func main(){ _=r.Table[index()] }
GO
done
for p in write field address slice; do
 case "$p" in
  write) body='r.Table[0] = r.Row{Lo: 42}';;
  field) body='r.Table[0].Lo = 42';;
  address) body='p := &r.Table[0]; p.Lo = 42';;
  slice) body='v := r.Table[:]; v[0] = r.Row{Lo: 42}';;
 esac
 printf 'package main\nimport r "example.org/record-table/rows"\nfunc main(){%s}\n' "$body" >"$s/$p/main.go"
done
cat >"$s/runtime/main.go" <<'GO'
package main
import "fmt"
type Row struct{ Lo int }
func value() int {fmt.Println("initializer evaluated"); return 7}
var table = [3]Row{2: {Lo: value()}}
func main(){fmt.Println(table[2].Lo)}
GO
cat >"$s/dependent/main.go" <<'GO'
package main
type Row struct{ Lo int }
var row = Row{Lo: 7}
var table = [3]Row{2: row}
func main(){_ = table[2]}
GO
cat >"$s/reference/main.go" <<'GO'
package main
type Row struct{ Contents []byte }
var table = [3]Row{2: {}}
func main(){_ = table[2]}
GO
cat >"$s/direct_order/main.go" <<'GO'
package main
import ("fmt"; r "example.org/record-table/rows")
func mark() int {fmt.Println("direct mark"); return 2}
func run(i int) int {return int(r.Table[i].Lo) + mark()}
func main(){run(9)}
GO
cat >"$s/hidden_order/main.go" <<'GO'
package main
import ("fmt"; r "example.org/record-table/rows")
func read() int {fmt.Println("hidden mark",r.Table[5].Lo); return 3}
func sink(a,b int) {fmt.Println(a,b)}
func run(k int){sink(1/k,read())}
func main(){run(0)}
GO
for p in "${invalid[@]}"; do
 case "$p" in duplicate) row='1: {1}, 1: {2}';; *) row='2: {1}';; esac
 printf 'package main\ntype Row struct{ N int }\nvar table = [2]Row{%s}\nfunc main() { _=table }\n' "$row" >"$s/$p/main.go"
done
for p in "${allowed[@]}" "${refused[@]}"; do
 (cd "$s"; go build -p 1 -buildvcs=false -o "$w/go-$p" "./$p")
done
for p in "${invalid[@]}"; do
 if (cd "$s"; go build -p 1 -buildvcs=false -o "$w/go-$p" "./$p") >"$w/go-$p.log" 2>&1; then exit 1; fi
done
grep -Fq 'duplicate index' "$w/go-duplicate.log"
grep -Fq 'out of bounds' "$w/go-static_bounds.log"
"$w/go-ok" >"$w/go.out"
cmp "$w/expected" "$w/go.out"
(ulimit -s 8192; "$w/go-budget") >"$w/go-budget.out"
cmp "$w/budget-expected" "$w/go-budget.out"
for p in large table_over string_over; do (ulimit -s 8192; "$w/go-$p") >"$w/go-$p.out"; done
for p in large table_over; do printf '456 42\n' | cmp - "$w/go-$p.out"; done
printf 'warm cold 11\n' | cmp - "$w/go-string_over.out"
for p in high negative direct_order hidden_order; do
 if "$w/go-$p" >"$w/go-$p.log" 2>&1; then exit 1; fi
done
for p in high negative; do
 test "$(head -1 "$w/go-$p.log")" = 'index once'
 grep -Fq 'index out of range' "$w/go-$p.log"
done
test "$(head -1 "$w/go-direct_order.log")" = 'direct mark'
test "$(head -1 "$w/go-hidden_order.log")" = 'hidden mark 17'
grep -Fq 'index out of range' "$w/go-direct_order.log"
grep -Fq 'divide by zero' "$w/go-hidden_order.log"
"$w/go-runtime" >"$w/go-runtime.log"
printf 'initializer evaluated\n7\n' | cmp - "$w/go-runtime.log"
translate(){
 "$1" translate --source "$s" --package "./$2" --tests omit --postprocess none --out "$3"
}
if [[ -n ${FIXED_RECORDS_BASELINE:-} ]]; then
 if translate "$FIXED_RECORDS_BASELINE" ok "$w/base" >"$w/base.log" 2>&1; then exit 1; else test "$?" = 2; fi
 grep -Fq 'nonconstant global table element' "$w/base.log"
 test ! -e "$w/base"
fi
for p in "${allowed[@]}"; do translate "$compiler" "$p" "$w/rust-$p"; done
translate "$compiler" ok "$w/repeated"
diff -rq "$w/rust-ok" "$w/repeated"
for p in "${refused[@]}" "${invalid[@]}"; do
 if translate "$compiler" "$p" "$w/rust-$p" >"$w/rust-$p.log" 2>&1; then exit 1; else test "$?" = 2; fi
 test ! -e "$w/rust-$p"
done
for p in runtime dependent; do grep -Fq 'nonconstant global table element' "$w/rust-$p.log"; done
for p in write field address slice; do grep -Eq 'global writes|named scalar assignment|address requires a local|reslicing requires supported slice' "$w/rust-$p.log"; done
grep -Fq 'record array sibling expressions mix calls with potentially trapping operands' "$w/rust-direct_order.log"
grep -Fq 'fixed record table graph mixes calls with potentially trapping operands' "$w/rust-hidden_order.log"
grep -Fq 'duplicate index' "$w/rust-duplicate.log"
grep -Fq 'out of bounds' "$w/rust-static_bounds.log"
for p in large table_over string_over; do
 grep -Fq 'populated fixed record table exceeds the 64 KiB native value storage bound' "$w/rust-$p.log"
done
python3 -I - "$w/rust-ok" "$w/rust-budget" <<'PY'
import json,sys
from pathlib import Path
root=Path(sys.argv[1]); manifest=json.loads((root/'go2rust-manifest.json').read_text())
assert set((f['go'],f['rust']) for f in manifest['files']) == {
    (s+'.go','src/ported/'+s+'.rs') for s in ('ok/main','rows/a_table','rows/z_keys','keys/keys')}
for path in ('ok/main','rows/a_table'):
    code=(root/f'src/ported/{path}.rs').read_text()
    assert '.with(|_g_table| _g_table.get(_g_fixed_index).expect("array index out of range").clone())' in code
assert 'let _g_fixed_index = usize::try_from(' in (root/'src/ported/ok/main.rs').read_text()
budget=Path(sys.argv[2]); leaf=(budget/'src/ported/budget/main.rs').read_text()
assert 'static _g_fixed_record_g_table:' in leaf and 'let mut g_table:' in leaf
assert any('_g_fixed_record_g_table as g_table' in f.read_text() for f in (budget/'src/groups').glob('*/mod.rs'))
assert 'pub struct Str(Rc<Vec<u8>>, usize, usize);' in (budget/'src/go_string.rs').read_text()
PY
rm -rf -- "$s"
mkdir -p "$w/tools" "$w/home/tmp"
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
if PATH="$w/tools" command -v go; then exit 1; fi
native(){
 (ulimit -c 0; ulimit -s 8192; cd "$1"; shift; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" \
 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings cargo run --locked --offline --quiet "$@")
}
for profile in debug release; do
 flags=(); [[ $profile != release ]] || flags+=(--release)
 native "$w/rust-ok" "${flags[@]}" >"$w/rust-$profile.out"
 cmp "$w/go.out" "$w/rust-$profile.out"
 native "$w/rust-budget" "${flags[@]}" >"$w/rust-budget-$profile.out"
 cmp "$w/go-budget.out" "$w/rust-budget-$profile.out"
 for p in high negative; do
  if native "$w/rust-$p" "${flags[@]}" >"$w/rust-$p-$profile.out" 2>"$w/rust-$p-$profile.err"; then exit 1; fi
  test "$(cat "$w/rust-$p-$profile.out")" = 'index once'
  grep -Fq 'array index out of range' "$w/rust-$p-$profile.err"
 done
done
if [[ -n ${FIXED_RECORDS_REPLAY_OUT:-} ]]; then
 mkdir -- "$FIXED_RECORDS_REPLAY_OUT"
 cp -- "$w"/{go.out,rust-debug.out,rust-release.out,go-*.out,rust-budget-*.out,go-*.log,rust-*.log,rust-high-*.out,rust-negative-*.out,rust-high-*.err,rust-negative-*.err} "$FIXED_RECORDS_REPLAY_OUT"
 if [[ -f "$w/base.log" ]]; then cp -- "$w/base.log" "$FIXED_RECORDS_REPLAY_OUT"; fi
fi
sha256sum "$w/go.out" "$w/go-budget.out"
echo 'PASS: keyed constant record arrays preserve sparse/zero/copy semantics and local/parameter shadowing; native 64 KiB boundary and two dynamic bounds traces match Go; fourteen atomic refusals'
