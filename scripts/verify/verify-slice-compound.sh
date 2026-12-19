#!/usr/bin/env bash
# Usage: ./verify-slice-compound.sh [current-go2rust] [pre-compound-go2rust]
set -euo pipefail
(( $# <= 2 )) || { echo "usage: $0 [current-go2rust] [pre-compound-go2rust]" >&2; exit 2; }
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
w=$(mktemp -d); w=$(cd -- "$w" && pwd -P)
trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w"/{go-home,native-home,tools,tmp}
export HOME="$w/go-home" XDG_CONFIG_HOME="$w/go-home/config" TMPDIR="$w/tmp"
export GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1
unset GOCOMPILEDEBUG GODEBUG CARGO_TARGET_DIR
[[ $(go version | awk '{print $3,$4}') == 'go1.26.3 linux/amd64' ]]
[[ $(rustc --version | awk '{print $2}') == '1.93.1' ]]
go telemetry off
c=${1:-"$w/compiler"}; before=${2:-}
if (( $# == 0 )); then (cd "$d"; go build -p 1 -buildvcs=false -o "$c" .); fi
c=$(realpath -e -- "$c")
src="$d/fixtures/slice-compound"
translate() { "$1" translate --source "$2" --package . --tests omit --postprocess none --out "$3"; }
refuse() {
 local bin=$1 root=$2 name=$3 want=$4 rc=0
 translate "$bin" "$root" "$w/$name" >"$w/$name.log" 2>&1 || rc=$?
 if [[ "$rc" != 2 || -e "$w/$name" || -L "$w/$name" ]] || ! grep -Fq "$want" "$w/$name.log"; then
  cat "$w/$name.log" >&2
  echo "Expected atomic refusal ($name), got $rc" >&2
  exit 1
 fi
}
if [[ -n "$before" ]]; then
 before=$(realpath -e -- "$before")
 refuse "$before" "$src" old-compound 'only simple slice-index assignment'
fi
translate "$c" "$src" "$w/rust"
translate "$c" "$src" "$w/repeat"
diff -rq "$w/rust" "$w/repeat"

python3 -I - "$d" "$w" "$src" <<'PY'
import hashlib,json,random,sys
from pathlib import Path
d,w,src=map(Path,sys.argv[1:])
rng=random.Random(0x4f504153)
cases=[]
for flavor,edges,counts,width in [
    ('s',[-128,-127,-1,0,1,17,126,127],[-9,-1,0,1,7,8,63,(1<<63)-1],8),
    ('u',[0,1,2,31,1<<63,(1<<63)+1,(1<<64)-2,(1<<64)-1],[0,1,7,8,63,64,65,(1<<64)-1],64)]:
    for op in range(11):
        for i in (-1,0,1,2):
            for k,x in enumerate(edges):
                cases.append((flavor,i,op,x,edges[(k+2)%8],counts[k]))
    for _ in range(256):
        val=lambda: rng.randrange(-128,128) if width==8 else rng.getrandbits(64)
        cases.append((flavor,rng.choice([0,0,1,8]),rng.randrange(11),val(),val(),rng.choice(counts)))
(w/'tape').write_text(''.join(' '.join(map(str,row))+'\n' for row in cases))
rows=[]
for flavor,i,op,x,rhs,count in cases:
    width=8 if flavor=='s' else 64; mask=(1<<width)-1
    vals=[x,37]; status='ok'
    if not 0<=i<2: status='bounds'
    elif op in (3,4) and rhs==0: status='divide'
    elif op in (9,10) and count<0: status='shift'
    else:
        a=vals[i]
        if op==0: result=a+rhs
        elif op==1: result=a-rhs
        elif op==2: result=a*rhs
        elif op in (3,4):
            div=(abs(a)//abs(rhs))*(-1 if (a<0)!=(rhs<0) else 1)
            result=div if op==3 else a-div*rhs
        elif op==5: result=a&rhs
        elif op==6: result=a|rhs
        elif op==7: result=a^rhs
        elif op==8: result=a&~rhs
        elif op==9: result=0 if count>=width else a<<count
        else: result=(-1 if a<0 else 0) if count>=width else a>>count
        result &= mask
        if flavor=='s' and result>127: result-=256
        vals[i]=result
    rows.append(f'{flavor} {status} {vals[0]} {vals[1]}')
rows.extend(['calls ok 123 103 2','calls bounds 123 100 2','calls bounds 123 100 2','nil bounds 123',
    'free bounds 1','required divide 0 1','hidden rhs divide 1','hidden index divide 0 1','shared 7 6',
    'float 4010000000000000 8000000000000000 7ff0000000000000 true','named/pack 255 145 138'])
(w/'expected').write_text('\n'.join(rows)+'\n')
assert len(rows)==1227
manifest=json.loads((w/'rust/go2rust-manifest.json').read_text())
assert len(manifest['files'])==1 and manifest['files'][0]['go']=='item.go',manifest
assert manifest['files'][0]['rust']=='src/ported/item.rs'
assert manifest['files'][0]['sha256']==hashlib.sha256((src/'item.go').read_bytes()).hexdigest()
assert not any((w/'rust').rglob('*.go'))
pack=(w/'rust/src/ported/item.rs').read_text().split('fn g_Pack(',1)[1].split('fn ',1)[0]
assert '_g_cmp_slice = &g_a;' in pack and '.compound_at(' in pack,pack
module='p_'+hashlib.sha256(b'example.org/slice-compound').hexdigest()[:16]
for name in ('rust','repeat'):
    out=w/name/'examples'
    out.mkdir()
    out.joinpath('oracle.rs').write_text((d/'oracle/slice_compound/driver.rs.in').read_text().replace('PKG',module))
PY
(cd "$src"; go run -p 1 -buildvcs=false ./cmd/oracle <"$w/tape") >"$w/go"
cmp "$w/expected" "$w/go"
(cd "$src"; go run -p 1 -buildvcs=false -gcflags=example.org/slice-compound=-l ./cmd/oracle <"$w/tape") >"$w/go-noinline"
cmp "$w/expected" "$w/go-noinline"
sys=$(rustc --print sysroot)/bin
for name in cargo rustc rustdoc; do ln -s "$sys/$name" "$w/tools/$name"; done
for name in cc gcc as ar ld; do ln -s "$(realpath -- "$(command -v "$name")")" "$w/tools/$name"; done
if PATH="$w/tools" command -v go >/dev/null; then exit 1; fi
native() {
 local where=$1 profile=$2
 local opts=()
 if [[ "$profile" == release ]]; then opts=(--release); fi
 (cd "$where"; env -i PATH="$w/tools" HOME="$w/native-home" TMPDIR="$w/tmp" CARGO_BUILD_JOBS=1 \
  CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" run \
  --quiet --offline --locked "${opts[@]}" --example oracle) <"$w/tape"
}
for profile in debug release; do
 native "$w/rust" "$profile" >"$w/$profile"
 cmp "$w/expected" "$w/$profile"
done
python3 -I - "$w/repeat/src/go_slice.rs" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
original='assert!(i < self.len, "slice index out of range");\n        let right = rhs();'
assert s.count(original)==1
p.write_text(s.replace(original, 'let right = rhs();\n        assert!(i < self.len, "slice index out of range");'))
PY
native "$w/repeat" release >"$w/mutated"
if cmp -s "$w/expected" "$w/mutated"; then echo 'Free-trap/bounds-order mutant survived' >&2; exit 1; fi

probe() {
 mkdir -p "$w/$1"
 printf 'module example.org/compound-probe\n\ngo 1.26.3\n' >"$w/$1/go.mod"
 printf 'package probe\n%s\n' "$2" >"$w/$1/probe.go"
 (cd "$w/$1"; go build -p 1 .)
}
observer() {
 mkdir -p "$w/$1/cmd/proof"
 printf 'package main\nimport ("fmt"; p "example.org/compound-probe")\n%s\n' "$2" >"$w/$1/cmd/proof/main.go"
 (cd "$w/$1"; go run -p 1 ./cmd/proof) | cmp - <(printf '%s\n' "$3")
}
probe reindex 'func reindex(i *int)int{*i=1;return 9};func W(a []int){i:=0;a[i]+=reindex(&i)}'
observer reindex 'func main(){a:=[]int{1,2};p.W(a);fmt.Println(a)}' '[1 11]'
refuse "$c" "$w/reindex" bad-reindex '"path":"probe.go"'
probe reheader 'type S []int;func rebind(s *S)int{*s=S{200};return 9};func W(a S)S{a[0]+=rebind(&a);return a}'
observer reheader 'func main(){a:=p.S{1,2}; r:=p.W(a);fmt.Println(a,r)}' '[1 2] [209]'
refuse "$c" "$w/reheader" bad-reheader '"path":"probe.go"'
probe mixed 'func effect(a []int)int{a[0]=100;return 4};func W(a []int,i,d int){a[i]+=1/d+effect(a)}'
observer mixed 'func main(){a:=[]int{1,2};defer func(){fmt.Println(a,recover())}();p.W(a,8,0)}' '[100 2] runtime error: index out of range [8] with length 2'
refuse "$c" "$w/mixed" bad-mixed 'mixes calls with potentially trapping'
probe binary32 'func W(a []float32,i int){a[i]+=1.25}'
refuse "$c" "$w/binary32" bad-binary32 'only simple slice-index assignment'
probe capacity '//go:noinline
func W(s string)(int,byte){b:=[]byte(s);b[0]|=2;return cap(b),b[0]}'
observer capacity 'func main(){fmt.Println(p.W("abc"))}' '32 99'
refuse "$c" "$w/capacity" bad-capacity 'dynamic string-to-byte conversion may expose unmodeled slice capacity in a graph using compound slice update'
probe dead 'func dead(a []int){if false {a[0]|=1}}
func mark(b []int)int{b[0]=9;return 4}
func W(d int,b []int){_=10/d+mark(b)}'
observer dead 'func main(){a:=[]int{0};defer func(){if recover()!=nil{fmt.Println(a[0])}}();p.W(0,a)}' '9'
refuse "$c" "$w/dead" bad-dead 'compound slice graph mixes calls with potentially trapping operands'
echo 'PASS: 1,216 operator/boundary cases + 11 typed controls, exact call/read/trap phases, Go-free debug/release, 6 atomic refusals, and phase mutant detected.'
