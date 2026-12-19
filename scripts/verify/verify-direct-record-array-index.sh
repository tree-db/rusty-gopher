#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS= GOEXPERIMENT=
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR
compiler=${1:-"$w/gopher"}
if [[ $# == 0 ]]; then (cd "$d"; go build -p 1 -buildvcs=false -o "$compiler" .); fi
mkdir -p "$w/go/ok" "$w/go/bounds" "$w/go/sibling" "$w/tools" "$w/home/tmp"
printf 'module example.org/record-index\ngo 1.26.0\n' >"$w/go/go.mod"
cat >"$w/go/ok/main.go" <<'GO'
package main
import "fmt"
type Name struct{ Text string }
type Row struct{ Name Name; Tag string; Score int }
func data() [4]Row {
 return [4]Row{{Name{"first"},"α",1},{Name{"second"},"β",2},{Name{"third"},"γ",3},{Name{"fourth"},"δ",4}}
}
func index(i int) int {fmt.Println("index called"); return i}
func ReadParam(rows [4]Row, i int) Row {return (rows)[i]}
func ReadLocal(i int) Row {
 rows:=data()
 saved:=rows[index(i)]
 rows[i]=Row{Name{"changed"},"!",9}
 return saved
}
func ReadDynamic(i int) Row {return data()[i]}
func ReadCaptured(rows [4]Row, i int) (Row,Row) {
 get:=func(j int)Row{return rows[j]}
 first:=get(i)
 return first,rows[0]
}
func main() {
 p:=ReadParam(data(),1)
 fmt.Println(p.Name.Text,p.Tag,p.Score)
 l:=ReadLocal(2)
 fmt.Println(l.Name.Text,l.Tag,l.Score)
 q:=ReadDynamic(3)
 fmt.Println(q.Name.Text,q.Tag,q.Score)
 c,d:=ReadCaptured(data(),1)
 fmt.Println(c.Name.Text,c.Tag,c.Score,d.Name.Text,d.Tag,d.Score)
}
GO
cat >"$w/go/bounds/main.go" <<'GO'
package main
import "fmt"
type Row struct{ Label string }
func index() int {fmt.Println("before bounds failure"); return 4}
func read(rows [1]Row) Row {return rows[index()]}
func main() {read([1]Row{{"row"}})}
GO
cat >"$w/go/sibling/main.go" <<'GO'
package main
import "fmt"
type Row struct{ Label string; Score int }
func mark() int {fmt.Println("sibling before bounds failure"); return 1}
func read(rows [1]Row,i int) int {return rows[i].Score+mark()}
func main() {read([1]Row{{"row",0}},4)}
GO
for unit in ok bounds sibling; do
 (cd "$w/go"; go build -p 1 -buildvcs=false -o "$w/$unit-go" "./$unit")
done
"$w/ok-go" >"$w/want"
printf 'second β 2\nindex called\nthird γ 3\nfourth δ 4\nsecond β 2 first α 1\n' | cmp - "$w/want"
for unit in bounds sibling; do
 if "$w/$unit-go" >"$w/$unit-go.log" 2>&1; then exit 1; fi
 grep -Fq 'index out of range' "$w/$unit-go.log"
done
test "$(head -1 "$w/bounds-go.log")" = 'before bounds failure'
test "$(head -1 "$w/sibling-go.log")" = 'sibling before bounds failure'
for unit in ok bounds; do
 "$compiler" translate --source "$w/go" --package "./$unit" --tests omit --postprocess none --out "$w/$unit-rust"
done
if "$compiler" translate --source "$w/go" --package ./sibling --tests omit --postprocess none --out "$w/refused" >"$w/refused.log" 2>&1; then exit 1; fi
grep -Fq 'record array sibling expressions mix calls with potentially trapping operands' "$w/refused.log"
test ! -e "$w/refused"
python3 - "$w/ok-rust/src/ported/ok/main.rs" <<'PY'
from pathlib import Path
import sys
s = Path(sys.argv[1]).read_text()
def body(name):
    return s.split(f'pub fn g_{name}(', 1)[1].split('\npub fn ', 1)[0]
for name in ('ReadParam', 'ReadLocal'):
    f = body(name)
    # The selected element is an independent Go value, but no length-N
    # clone is generated and the index call runs before borrowing it.
    assert 'let _g_record_index = usize::try_from(' in f, f
    assert 'g_rows[_g_record_index].clone()' in f, f
    assert '(g_rows).clone()' not in f, f
assert body('ReadLocal').count('::g_index(') == 1
assert '_g_record_index' not in body('ReadDynamic')
assert '_g_record_index' not in body('ReadCaptured')
assert body('ReadCaptured').count('(g_rows).clone()') == 2
PY
# Source and Go are absent during native compiles and execution.
rm -rf "$w/go"
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
! PATH="$w/tools" command -v go
native(){
 (cd "$1"; shift; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings cargo "$@")
}
for mode in debug release; do
 args=(); [[ "$mode" != release ]] || args+=(--release)
 native "$w/ok-rust" run --offline --locked --quiet "${args[@]}" >"$w/ok-$mode"
 cmp "$w/want" "$w/ok-$mode"
 if native "$w/bounds-rust" run --offline --locked --quiet "${args[@]}" >"$w/bounds-$mode" 2>&1; then exit 1; fi
 test "$(head -1 "$w/bounds-$mode")" = 'before bounds failure'
 grep -Fq 'index out of bounds' "$w/bounds-$mode"
done
echo 'PASS: direct array slot clones only the selected owned element; native Go/Rust debug/release outputs and index-call/bounds trace match; captured/dynamic and ambiguous sibling paths unchanged'
