#!/usr/bin/env bash
set -euo pipefail
(( $# == 2 || $# == 3 )) || { echo 'usage: verify-closed-slice-index.sh /path/to/existing-compiler /path/to/pinned/generics.go [new-evidence-dir]' >&2; exit 2; }
c=$(realpath -e -- "$1")
upstream=$(realpath -e -- "$2")
[[ $(sha256sum "$upstream" | cut -d' ' -f1) == d070bee32f553632b83695063238193edb07d29ba609d12fb478d461dc352563 ]]
[[ $(git hash-object "$upstream") == 470594293dc1e2b477f299265b70665a53e56cdd ]]
evidence=${3:-}
if [[ -n $evidence ]]; then [[ ! -e $evidence && ! -L $evidence && -d $(dirname "$evidence") ]]; fi
sys=$(rustc --print sysroot)/bin
[[ $(go version | awk '{print $3,$4}') == 'go1.26.3 linux/amd64' ]]
[[ $("$sys/rustc" --version | awk '{print $2}') == 1.93.1 ]]
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
export GOWORK=off GOENV=off GOPROXY=off GOSUMDB=off GOOS=linux GOARCH=amd64 GOAMD64=v1 GOTOOLCHAIN=local CGO_ENABLED=0 GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
mkdir -p "$w"/{tools,home,upstream,fixture,negatives}
for t in cargo rustc rustdoc; do ln -s "$sys/$t" "$w/tools/$t"; done
for t in cc gcc as ar ld; do ln -s "$(realpath -- "$(command -v "$t")")" "$w/tools/$t"; done
if PATH="$w/tools" command -v go >/dev/null; then exit 1; fi
native_build() {
 env -i HOME="$w/home" PATH="$w/tools" CARGO_HOME="$w/home/cargo" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" build --offline --locked "$@"
}
printf 'module example.invalid/gobyexample/generics\n\ngo 1.26.3\n' > "$w/upstream/go.mod"
printf 'module example.invalid/gobyexample/closedindex\n\ngo 1.26.3\n' > "$w/fixture/go.mod"
cp -- "$upstream" "$w/upstream/generics.go"
cmp -- "$upstream" "$w/upstream/generics.go"
(cd "$w/upstream"; go build -p 1 -buildvcs=false -o "$w/original-go.bin" .) >"$w/original-go.build" 2>&1
"$w/original-go.bin" >"$w/original-go.stdout" 2>"$w/original-go.stderr"
[[ ! -s "$w/original-go.stderr" ]]
grep -Fxq 'index of zoo: 2' "$w/original-go.stdout"
grep -Fxq 'list: [10 13 23]' "$w/original-go.stdout"
# The first learner-facing declaration is copied byte-for-byte into a
# separate verification command. This is not coverage of the whole lesson.
python3 -I - "$upstream" "$w/fixture/index.go" <<'PY'
import re,sys
from pathlib import Path
source,out=map(Path,sys.argv[1:])
f=re.findall(rb'(?m)^func SlicesIndex\[.*?^\}(?=\n)',source.read_bytes(),re.DOTALL)
assert len(f)==1
out.write_bytes(b'package main\n\n'+f[0]+b'\n')
PY
cat > "$w/fixture/lookup.go" <<'GO'
package main
// A differently named, equivalent Go shape; its equality is commuted.
func Locate[Values ~[]Item, Item comparable](data Values, target Item) int {
 for position := range data {
  if data[position] == target { return position }
 }
 return -1
}
GO
cat > "$w/fixture/a_inference.go" <<'GO'
package main
func inferInt(v []int, key int) int { return SlicesIndex(v,key) }
func inferText(v []string, key string) int { return SlicesIndex(v,key) }
GO
cat > "$w/fixture/z_explicit.go" <<'GO'
package main
func explicitInt(v []int, key int) int { return SlicesIndex[[]int,int](v,key) }
func explicitText(v []string, key string) int { return SlicesIndex[[]string](v,key) }
GO
cat > "$w/fixture/main.go" <<'GO'
package main
import "fmt"
func first(log []int, data []int) []int {
 log[0]++
 return data
}
func second(log []int, data []int) int {
 log[1]=10*log[0]+1
 data[0]=37
 return 37
}
func main() {
 var ints []int
 var words []string
 fmt.Println("nil",inferInt(ints,0),SlicesIndex[[]int,int](nil,7),inferText(words,""))
 fmt.Println("empty",inferInt([]int{},0),explicitText([]string{},""))
 v := []int{6,3,3,-9223372036854775808,3}
 fmt.Println("int",inferInt(v,3),explicitInt(v,-9223372036854775808),inferInt(v,345),Locate(v,3))
 tail:=v[2:]
 short:=v[3:]
 fmt.Println("subview",inferInt(tail,3),explicitInt(short,3))
 s := []string{"\xff", "\uFFFD", "a\x00b", "e\u0301", "\u00e9", "\xff", ""}
 fmt.Println("raw",inferText(s,"\uFFFD"),explicitText(s,"\xff"),inferText(s,"\xfe"))
 fmt.Println("string",inferText(s,"a\x00b"),explicitText(s,"e\u0301"),inferText(s,"\u00e9"),explicitText(s,""))
 log:=[]int{0,0}
 shared:=[]int{8,37,9}
 found:=SlicesIndex(first(log,shared),second(log,shared))
 fmt.Println("effects",found,log[0],log[1],shared[0])
}
GO
(cd "$w/fixture"; go build -p 1 -buildvcs=false -o "$w/fixture-go.bin" .) >"$w/fixture-go.build" 2>&1
"$w/fixture-go.bin" >"$w/fixture-go.stdout" 2>"$w/fixture-go.stderr"
[[ ! -s "$w/fixture-go.stderr" ]]
cat > "$w/expected.stdout" <<'OUT'
nil -1 -1 -1
empty -1 -1
int 1 3 -1 1
subview 0 1
raw 1 0 -1
string 2 3 4 6
effects 0 1 11 37
OUT
cmp -- "$w/fixture-go.stdout" "$w/expected.stdout"
for n in rust repeat; do
 "$c" translate --source "$w/fixture" --package . --tests omit --postprocess none --out "$w/$n"
done
diff -rq -- "$w/rust" "$w/repeat"
cp -a "$w/fixture" "$w/permute"
# The same two concrete types are discovered in reverse inferred/explicit
# filename order. The original per-file Rust counterparts need not match
# after changing their source paths, but the typed instances and names do.
mv "$w/permute/a_inference.go" "$w/permute/inference-swapped.go"
mv "$w/permute/z_explicit.go" "$w/permute/a_explicit.go"
mv "$w/permute/inference-swapped.go" "$w/permute/z_inference.go"
"$c" translate --source "$w/permute" --package . --tests omit --postprocess none --out "$w/permute-rust"
cmp -- "$w/rust/go2rust-specializations.json" "$w/permute-rust/go2rust-specializations.json"
python3 -I - "$w" <<'PY'
from pathlib import Path
import hashlib,json,re,sys
w=Path(sys.argv[1]); r=w/'rust'
rows=json.loads((r/'go2rust-specializations.json').read_text())
want={('Locate',('[]int','int')),('SlicesIndex',('[]int','int')),('SlicesIndex',('[]string','string'))}
assert len(rows)==len(want)
assert {(x['function'],tuple(x['go_type_args'])) for x in rows}==want
for x in rows:
    key=json.dumps([x['package'], x['function'], x['go_type_args']],separators=(',',':')).encode()
    assert x['rust_symbol']=='_g_spec_'+hashlib.sha256(key).hexdigest()
    assert not x.get('test_only')
rs='\n'.join(p.read_text() for p in (r/'src/ported').glob('*.rs'))
assert 'fn g_SlicesIndex' not in rs and 'fn g_Locate' not in rs
assert set(re.findall(r'pub\(crate\) fn (_g_spec_[0-9a-f]{64})\(',rs))=={x['rust_symbol'] for x in rows}
for x in json.loads((r/'go2rust-manifest.json').read_text())['files']:
    assert x['package']=='example.invalid/gobyexample/closedindex' and x['role']=='production'
    assert hashlib.sha256((w/'fixture'/x['go']).read_bytes()).hexdigest()==x['sha256']
    assert (r/x['rust']).is_file() and x['rust']=='src/ported/'+x['go'].removesuffix('.go')+'.rs'
assert len(list((r/'src/ported').glob('*.rs')))==5 and not list(r.rglob('*.go'))
PY
for profile in debug release; do
 flags=(); [[ $profile != release ]] || flags+=(--release)
 native_build --manifest-path "$w/rust/Cargo.toml" "${flags[@]}" >"$w/fixture-$profile.build" 2>&1 || { cat "$w/fixture-$profile.build" >&2; exit 1; }
 env -i PATH="$w/tools" HOME="$w/home" "$w/rust/target/$profile/go2rust-output" >"$w/fixture-$profile.stdout" 2>"$w/fixture-$profile.stderr"
 [[ ! -s "$w/fixture-$profile.stderr" ]]
 cmp -- "$w/fixture-go.stdout" "$w/fixture-$profile.stdout"
 rm -rf -- "$w/rust/target"
done
# The original retains List[int] and element[int]. This default-profile
# command must not be mistaken for the independently translated slice-index
# program. After checked linked-list lowering it needs a qualified heap profile.
rc=0; "$c" translate --source "$w/upstream" --package . --tests omit --postprocess none --out "$w/whole-rust" >"$w/whole-diagnostic.json" 2>&1 || rc=$?
[[ $rc == 2 && ! -e "$w/whole-rust" && ! -L "$w/whole-rust" ]]
python3 -I - "$w/whole-diagnostic.json" <<'PY'
import json,sys
from pathlib import Path
r=json.loads(Path(sys.argv[1]).read_text())
assert r['code']=='unsupported' and r['path']=='generics.go' and r['line']==28, r
assert r['detail'] in {
    'generic record must be a private named type, not an alias',
    'checked generic linked List[int] requires the pinned heap append profile',
}, r
PY
python3 -I - "$w/fixture/index.go" "$w/negatives" <<'PY'
from pathlib import Path
import sys
source,root=map(Path,sys.argv[1:])
index=source.read_text()
(root/'go.mod').write_text('module example.invalid/sliceindexcontrols\n\ngo 1.26.3\n')
good='func main() { _=SlicesIndex([]int{2},2) }\n'
cases={
  'floating': index+'func main() { _=SlicesIndex([]float64{2},2) }\n',
  'interfaces': index+'func main() { _=SlicesIndex([]any{2},any(2)) }\n',
  'named':index+'type Points []int\nfunc main() { _=SlicesIndex(Points{2},2) }\n',
  'assignable':index+'type Points []int\nfunc main() { _=SlicesIndex[[]int,int](Points{2},2) }\n',
  'value': index+'func main() { x:=SlicesIndex[[]int,int]; _=x([]int{2},2) }\n',
  'body':index.replace('return -1','return -2')+good,
  'constraint':index.replace('E comparable','E Bound')+'type Bound interface{comparable}\n'+good,
  'library':index.replace('package main','package library')+'func Run()int { return SlicesIndex([]int{2},2) }\n',
  'order':index+good+'func mark(b []byte)int { b[0]=7; return 1 }\nfunc Order(d int,b []byte)int { return 10/d+mark(b) }\n',
  'grouped':index+good+'func Wrapped(b []byte)int { return (cap)(b) }\n',
  'capacity':index+good+'//go:noinline\nfunc Spare(s string)byte { b:=[]byte(s); b[0]=7; return b[:4][3]+b[0] }\n',
  'unusedgrouped':index+'func Wrapped(s string)int { return (len)(s) }\nfunc main() { _=Wrapped("uninstantiated") }\n',
  'unusedcapacity':index+'//go:noinline\nfunc Spare(s string)byte { b:=[]byte(s); b[0]=7; return b[:4][3]+b[0] }\nfunc main() { _=Spare("use") }\n',
  'unusedorder':index+'func mark(b []byte)int { b[0]=7; return 1 }\nfunc Order(d int,b []byte)int { return 10/d+mark(b) }\nfunc main() { _=Order(3,[]byte{0}) }\n'
}
for name,src in cases.items():
    d=root/name
    d.mkdir()
    (d/'index.go').write_text(src)
PY
for n in floating interfaces named assignable value body constraint library order grouped capacity unusedgrouped unusedcapacity unusedorder; do
 (cd "$w/negatives"; go build -p 1 -buildvcs=false -o "$w/control-go-$n" "./$n")
 rm -f -- "$w/control-go-$n"
 rc=0; out="$w/denied-$n"
 "$c" translate --source "$w/negatives" --package "./$n" --tests omit --postprocess none --out "$out" >"$w/$n.json" 2>&1 || rc=$?
 [[ $rc == 2 && ! -e $out && ! -L $out ]]
 case $n in
  floating|interfaces|named|assignable) want='closed generic slice index requires exact []int or []string';;
  value) want='generic function values are not lowered';;
  body|constraint|library) want='generic function must be a private local function with a body';;
  order) want='closed generic slice index graph mixes calls with potentially trapping operands';;
  grouped) want='parenthesized builtin is not lowered with closed generic slice index';;
  capacity) want='unmodeled slice capacity';;
  unusedgrouped|unusedcapacity|unusedorder) want='closed generic slice index requires at least one selected concrete direct call';;
 esac
 python3 -I - "$w/$n.json" "$n" "$want" <<'PY'
import json,sys
from pathlib import Path
r=json.loads(Path(sys.argv[1]).read_text())
assert r['code']=='unsupported' and r['path']==sys.argv[2]+'/index.go' and sys.argv[3] in r['detail'],r
PY
done
if [[ -n $evidence ]]; then
 mkdir -- "$evidence"
 cp -a -- "$w/rust" "$evidence/generated"
 cp -- "$w"/*.stdout "$w"/*.json "$evidence"
fi
printf 'closed generic slice index: two exact types, byte-exact Go/native debug+release, shape and instance ledgers, 14 atomic refusals; original Generics still refuses under the default profile\n'
