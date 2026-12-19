#!/usr/bin/env bash
set -euo pipefail
(( $# <= 1 )) || exit 2
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
[[ "$(go version | awk '{print $3,$4}')" == 'go1.26.3 linux/amd64' ]]
[[ "$(rustc --version | awk '{print $2}')" == 1.93.1 ]]
c=${1:-"$w/rg"}
if (( $# == 0 )); then (cd "$d"; go build -p 1 -trimpath -buildvcs=false -o "$c" .); fi
c=$(realpath -e "$c")
u="$d/upstream/figure1-go-intervals-01097515"
o="$d/oracle/figure1-map-intervals"
profile=go1.26.3-linux-amd64-v1-heap
heap=-gcflags=all=-d=variablemakethreshold=0

python3 -I - "$u" <<'PY'
from pathlib import Path
import hashlib,sys
u=Path(sys.argv[1])
pin='36df306a6c0a14feca75379386513a0a9df3dd6a'
def h(kind,data):
    return hashlib.sha1(kind+b' '+str(len(data)).encode()+b'\0'+data).hexdigest()
tree=[]
seen=set()
for mode,sha,name in map(str.split,(u/'CANONICAL-ROOT').read_text().splitlines()):
    p=u/name
    assert mode=='100644' and p.is_file() and not p.is_symlink() and name not in seen
    assert h(b'blob',p.read_bytes())==sha
    seen.add(name)
    tree.append((name,mode.encode()+b' '+name.encode()+b'\0'+bytes.fromhex(sha)))
assert seen=={'LICENSE','README.md','doc.go','intervals.go','intervals_test.go'}
assert {p.name for p in u.iterdir()}==seen|{'CANONICAL-ROOT'}
assert h(b'tree',b''.join(t for _,t in sorted(tree)))==pin
PY
mkdir -p "$w/go" "$w/tools" "$w/home"
cp -- "$u/"*.go "$w/go/"
printf 'module github.com/Figure1/go-intervals\n\ngo 1.26.3\n' > "$w/go/go.mod"
(cd "$w/go"; go test -p 1 "$heap" -count=1 -run '^Test' -v .) > "$w/go-tests"
for n in TestMapInsert TestMapDelete TestContains TestOverlaps; do
 grep -F -- "--- PASS: $n " "$w/go-tests"
done
[[ $(grep -c '^--- PASS:' "$w/go-tests") == 4 ]]
trans() { "$c" translate --source "$1" --package . --tests "$2" --append-profile "$profile" --postprocess none --out "$3"; }
trans "$w/go" omit "$w/out"
trans "$w/go" omit "$w/twin"
diff -rq "$w/out" "$w/twin"
rc=0; trans "$w/go" unit-examples "$w/original-native-refusal" > "$w/unit-blocker" 2>&1 || rc=$?
[[ $rc == 2 && ! -e "$w/original-native-refusal" && ! -L "$w/original-native-refusal" ]]
grep -Fq 'unsupported import math/rand' "$w/unit-blocker"
python3 -I - "$u" "$w/out" <<'PY'
from pathlib import Path
import hashlib,json,sys
u,r=map(Path,sys.argv[1:])
m=json.loads((r/'go2rust-manifest.json').read_text())
assert {x['go']:x['role'] for x in m['files']}=={'doc.go':'production','intervals.go':'production'}
for x in m['files']:
    assert x['sha256']==hashlib.sha256((u/x['go']).read_bytes()).hexdigest()
    assert x['rust']=='src/ported/'+x['go'].removesuffix('.go')+'.rs'
    assert (r/x['rust']).is_file()
assert not list(r.rglob('*.go'))
PY
for n in doc.go intervals.go intervals_test.go; do cmp "$u/$n" "$w/go/$n"; done
mkdir -p "$w/go/cmd/probe" "$w/out/src/bin"
cp "$o/go.in" "$w/go/cmd/probe/main.go"
mod=$(sed -n 's/^.*pub mod \(p_[a-f0-9]*\);$/\1/p' "$w/out/src/lib.rs")
[[ -n "$mod" ]]
sed "s/MODULE/$mod/" "$o/rust.in" > "$w/out/src/bin/check.rs"
python3 -I "$o/cases.py" > "$w/in"
(cd "$w/go"; go build -p 1 -buildvcs=false -o "$w/go-observer" ./cmd/probe)
"$w/go-observer" < "$w/in" > "$w/expected"
[[ $(wc -l < "$w/expected") == 17524 ]]
printf '%s\n' '37c566f8bb103a01752ed04bd047dac544b78675e6c149102c30fa3522657959  expected' | (cd "$w";sha256sum -c)
"$w/go-observer" < "$w/in" > "$w/go-fresh"
cmp "$w/expected" "$w/go-fresh"
sys=$(rustc --print sysroot)/bin
for t in cargo rustc rustdoc; do ln -s "$sys/$t" "$w/tools/$t"; done
for t in cc gcc as ar ld; do ln -s "$(command -v "$t")" "$w/tools/$t"; done
if PATH="$w/tools" command -v go >/dev/null; then exit 1; fi
mv "$w/go" "$w/removed-go-source"
native() {
 env -i HOME="$w/home" PATH="$w/tools" CARGO_HOME="$w/home/cargo" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@"
}
for mode in debug release; do
 flags=(); if [[ $mode == release ]]; then flags+=(--release); fi
 native run --locked --offline --quiet --manifest-path "$w/out/Cargo.toml" --bin check "${flags[@]}" < "$w/in" > "$w/$mode"
 cmp "$w/expected" "$w/$mode"
done
# Discard the write by replacing precisely the Map::put body rather than bypassing input decoding.
python3 -I - "$w/out/src/go_map.rs" <<'PY'
from pathlib import Path
import re,sys
p=Path(sys.argv[1]);s=p.read_text()
s,n=re.subn(r'pub fn put\(&self,k:K,v:V\)\{[^\n]*?\}', 'pub fn put(&self,_k:K,_v:V){}',s)
assert n==1
p.write_text(s)
PY
native run --locked --offline --quiet --manifest-path "$w/out/Cargo.toml" --bin check < "$w/in" > "$w/mutant"
tail -n +2 "$w/expected" > "$w/expected-state"
tail -n +2 "$w/mutant" > "$w/mutant-state"
if cmp -s "$w/expected-state" "$w/mutant-state"; then echo 'dropped write escaped original Go oracle' >&2; exit 1; fi

new() {
 mkdir "$w/$1"
 printf 'module example.invalid/map/%s\n\ngo 1.26.3\n' "$1" > "$w/$1/go.mod"
}
new alias
cat > "$w/alias/demo.go" <<'GO'
package specimen
type M map[string]int
type N map[string]int
func (m M) Put(k string, n int) {m[k]=n}
func (m N) Put(k string, n int) {m[k]=2*n}
func GoProbe() (int,int,bool,bool) {
 var zero M
 n:=M{"a":1}
 raw:=map[string]int(n)
 alias:=N(raw)
 alias.Put("a",7)
 n.Put("b",9)
 delete(raw,"b")
 return n["a"],len(alias),raw["b"]==0,zero==nil
}
GO
cat > "$w/alias/demo_test.go" <<'GO'
package specimen
import "testing"
func TestAliasProbe(t *testing.T) {
 a,b,c,d:=GoProbe()
 if a!=14 || b!=1 || !c || !d { t.Fail() }
}
GO
(cd "$w/alias";go test -p 1 -count=1 .)
trans "$w/alias" omit "$w/alias-rust"
mod=$(sed -n 's/^.*pub mod \(p_[a-f0-9]*\);$/\1/p' "$w/alias-rust/src/lib.rs")
[[ -n "$mod" ]]
mkdir "$w/alias-rust/src/bin"
cat > "$w/alias-rust/src/bin/check.rs" <<RS
fn main() { assert_eq!(go2rust_output::$mod::g_GoProbe(), (14,1,true,true)); }
RS
native run --locked --offline --quiet --manifest-path "$w/alias-rust/Cargo.toml" --bin check

try_refuse() {
 n=$1; needle=$2
 new "$n"
 cat > "$w/$n/demo.go"
 (cd "$w/$n"; go test -p 1 . >/dev/null)
 rc=0; trans "$w/$n" omit "$w/refused-$n" > "$w/refused-$n.log" 2>&1 || rc=$?
 [[ $rc == 2 && ! -e "$w/refused-$n" && ! -L "$w/refused-$n" ]]
 grep -Fq "$needle" "$w/refused-$n.log" || { cat "$w/refused-$n.log"; exit 1; }
}
try_refuse global 'named package-global maps' <<'GO'
package p
type M map[int]int
var Rows=M{1:7}
func Read()int{return Rows[1]}
GO
try_refuse order 'mixes calls with potentially trapping operands' <<'GO'
package p
type M map[int]int
func mark(m M) int{m[0]=9;return 1}
func Run(d int,m M)int{return 10/d+mark(m)}
GO
try_refuse receiver 'separate a map, pointer or slice read from sibling calls' <<'GO'
package p
type M map[int]int
type R struct { V M }
func(m M) Write(v int){m[0]=v}
func Swap(r *R) int {r.V=M{2:1};return 7}
func Run() (int,int) {
 a:=M{0:3}
 r:=&R{V:a}
 r.V.Write(Swap(r))
 return a[0],r.V[0]
}
GO
try_refuse groupedlen 'parenthesized builtin is not lowered' <<'GO'
package p
type M map[int]int
func Read(s string)int{return (len)([]byte(s))}
GO
try_refuse bytecap 'dynamic string-to-byte conversion may expose unmodeled slice capacity' <<'GO'
package p
type M map[int]int
//go:noinline
func Read(s string)int{b:=[]byte(s);b[0]=7;return int(b[:4][3]+b[0])}
GO
try_refuse floatchars 'type declaration is not a struct' <<'GO'
package p
type M map[float64]int
func Read(m M) int { return m[2] }
GO
try_refuse mapvalues 'type declaration is not a struct' <<'GO'
package p
type M map[int][][]byte
func Read(m M) [][]byte { return m[2] }
GO
if [[ -n ${FIGURE1_ARCHIVE:-} ]]; then
 a="$FIGURE1_ARCHIVE"
 [[ ! -e $a && ! -L $a && -d "$(dirname "$a")" ]]
 stage=$(mktemp -d "$(dirname "$a")/.intervals.XXXXXXXX")
 cp -a -- "$w/twin/." "$stage/"
 mv -nT -- "$stage" "$a"
 [[ ! -e $stage && -d $a ]]
fi
echo "PASS: unchanged Figure1 production, 4 original units in Go only, 17,524 exact Go-free Rust observations/profile, shared-cast/method probe, dropped-write mutant and 7 atomic scope refusals"
