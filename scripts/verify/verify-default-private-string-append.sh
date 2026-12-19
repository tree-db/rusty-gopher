#!/usr/bin/env bash
# Requires already-built old and new compilers; never builds either.
set -euo pipefail
[[ $# == 3 || $# == 4 ]]
c=$(realpath -e -- "$1") old=$(realpath -e -- "$2") pin=$(realpath -e -- "$3")
evidence=${4:-}
[[ $(sha256sum "$pin" | cut -d' ' -f1) == 8935053f17369f2769d93460588c725a0d44b0aa474cdf211f468681c16b3586 ]]
[[ $(git hash-object "$pin") == e9939eddbc8e51d88909fee1d061728ba791827d ]]
[[ $(go version | awk '{print $3,$4}') == 'go1.26.3 linux/amd64' ]]
sys=$(rustc --print sysroot)/bin
[[ $("$sys/rustc" --version | awk '{print $2}') == 1.93.1 ]]
export GOENV=off GOWORK=off GOTOOLCHAIN=local GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1 GOPROXY=off GOSUMDB=off GOTELEMETRY=off
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
[[ -z $evidence || ( ! -e $evidence && ! -L $evidence ) ]]
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
mkdir "$w"/{cert,tools,home}
for t in cargo rustc rustdoc; do ln -s "$sys/$t" "$w/tools/$t"; done
for t in cc gcc as ar ld; do ln -s "$(realpath -- "$(command -v "$t")")" "$w/tools/$t"; done
if PATH="$w/tools" command -v go >/dev/null; then exit 1; fi
python3 -I - "$pin" "$w" <<'PY'
from pathlib import Path
import sys
src,w=map(Path,sys.argv[1:])
def mod(name,body,f='main.go'):
    d=w/name/'go'; d.mkdir(parents=True)
    module='slices' if f=='slices.go' else name
    (d/'go.mod').write_text(f'module example.invalid/gobyexample/{module}\n\ngo 1.26.3\n')
    (d/f).write_bytes(body)
def cmd(body,decl=''):
    return f'package main\nimport "fmt"\n{decl}\nfunc main() {{ {body} }}\n'.encode()
for mode in ('original-default','original-heap'):
    mod(mode,src.read_bytes(),'slices.go')
mod('independent',cmd(r'''
  var n []string
  fmt.Println("nil:",n,n==nil,len(n)==0,cap(n))
  n=append(n,"first")
  fmt.Println("non-nil:",n,n==nil,len(n))
  s:=make([]string,1,5)
  s[0]="zero"
  fmt.Println("before:",s,len(s),cap(s))
  s=append(s,"\xff","a\x00b")
  s=append(s,"e\u0301","\u00e9")
  dst:=make([]string,len(s))
  copy(dst,s)
  v:=s[1:4]
  overlap:=s[:3]
  s[1]="live\xff"
  fmt.Println("mid:",v,overlap,dst)
  v=s[2:]
  fmt.Println("tail:",v,len(v))
'''))
mod('trap',cmd(r's:=make([]string,1,8); s[0]="x"; s=append(s,"y\xff"); fmt.Println(s); another:=[]int{1}; i:=len(another); item:=another[i]; fmt.Println(item)'))
seed='s:=make([]string,1,8);'
grow='s=append(s,"x");'
for key,body,decl in [
    ('capacity',seed+grow+'fmt.Println(cap(s))',''),
    ('spare',seed+grow+'l:=s[:3]; fmt.Println(l)',''),
    ('dynamicview',seed+grow+'end:=len(s); l:=s[:end]; fmt.Println(l)',''),
    ('alias',seed+'l:=s;'+grow+'fmt.Println(l)',''),
    ('reuse',seed+grow+'l:=s[:2]; s=append(s,"y"); fmt.Println(l)',''),
    ('viewescape',seed+grow+'l:=s[:2]; fmt.Println(take(l))','func take(v []string)int{return cap(v)}'),
    ('callee',seed+grow+'fmt.Println(take(s))','func take(v []string)int{return len(v)}'),
    ('effect',seed+'s=append(s,effect()); fmt.Println(s)','func effect()string{fmt.Println("effect"); return "x"}'),
    ('closure',seed+grow+'f:=func(){fmt.Println(len(s))}; f()',''),
    ('conditional',seed+'if len(s)>0 {s=append(s,"skip")};'+grow+'fmt.Println(s)',''),
    ('return','fmt.Println(reveal())' ,'func reveal()[]string{'+seed+grow+'return s}'),
    ('grouped',seed+grow+'fmt.Println(len(s)); fmt.Println(wrapped("x"))','func wrapped(s string)int{return (len)(s)}'),
    ('order',seed+grow+'fmt.Println(len(s)); fmt.Println(ordered(2,[]byte{0}))','func mark(x []byte)int{x[0]=7; return 1}\nfunc ordered(d int,x []byte)int{return 2/d+mark(x)}'),
    ('bytecap',seed+grow+'fmt.Println(len(s)); fmt.Println(spare("use"))','//go:noinline\nfunc spare(s string)byte{b:=[]byte(s); b[0]=7; return b[:4][3]+b[0]}'),
]:
    mod('deny-'+key,cmd(body,decl))
PY
translate() { local bin=$1 src=$2 out=$3; shift 3; "$bin" translate --source "$src" --package . --tests omit --postprocess none --out "$out" "$@"; }
native() {
 local k=$1 profile crate="$w/$1/rust"; local -a f=()
 for profile in debug release; do
  f=(); [[ $profile == debug ]] || f+=(--release)
  env -i PATH="$w/tools" HOME="$w/home" CARGO_HOME="$w/home/cargo" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" build --offline --locked --quiet "${f[@]}" --manifest-path "$crate/Cargo.toml"
  local rc=0
  env -i PATH="$w/tools" HOME="$w/home" "$crate/target/$profile/go2rust-output" >"$w/cert/$k-rust-$profile.stdout" 2>"$w/cert/$k-rust-$profile.stderr" || rc=$?
  if [[ $k == trap ]]; then
    [[ $rc == 101 ]]
    grep -Fq panicked "$w/cert/$k-rust-$profile.stderr"
  else
    [[ $rc == 0 && ! -s "$w/cert/$k-rust-$profile.stderr" ]]
  fi
  cmp -- "$w/cert/$k-go.stdout" "$w/cert/$k-rust-$profile.stdout"
  rm -rf -- "$crate/target"
 done
}
deny() {
 local bin=$1 k=$2 path=$3 want=$4 line=${5:-} rc=0
 translate "$bin" "$w/$k/go" "$w/$k/denied" >"$w/cert/$k.refusal.json" 2>&1 || rc=$?
 [[ $rc == 2 && ! -e "$w/$k/denied" && ! -L "$w/$k/denied" ]]
 python3 -I - "$w/cert/$k.refusal.json" "$path" "$want" "$line" <<'PY'
import json,sys
from pathlib import Path
r=json.loads(Path(sys.argv[1]).read_text())
assert r['code']=='unsupported' and r['path']==sys.argv[2] and sys.argv[3] in r['detail'],r
assert not sys.argv[4] or r['line']==int(sys.argv[4]),r
PY
}
deny "$old" original-default slices.go 'unsupported builtin append' 46
mv -- "$w/cert/original-default.refusal.json" "$w/cert/old-default.refusal.json"
heap=go1.26.3-linux-amd64-v1-heap
for k in original-default original-heap independent trap; do
 src="$w/$k/go"; crate="$w/$k/rust"; goflags=(); transflags=()
 if [[ $k == original-heap ]]; then
   goflags+=(-gcflags=all=-d=variablemakethreshold=0)
   transflags+=(--append-profile "$heap")
 fi
 (cd "$src"; go build -p 1 -buildvcs=false "${goflags[@]}" -o "$w/$k/program" .)
 rc=0
 "$w/$k/program" >"$w/cert/$k-go.stdout" 2>"$w/cert/$k-go.stderr" || rc=$?
 if [[ $k == trap ]]; then
  [[ $rc == 2 ]]
  grep -Fq 'index out of range' "$w/cert/$k-go.stderr"
 else
  [[ $rc == 0 && ! -s "$w/cert/$k-go.stderr" ]]
 fi
 translate "$c" "$src" "$crate" "${transflags[@]}"
 if [[ $k == original-heap ]]; then
   translate "$old" "$src" "$w/$k/old" "${transflags[@]}"
   diff -rq -- "$w/$k/old" "$crate"
   [[ -f "$crate/go2rust-append-profile.json" ]]
   ! grep -Fq append_private_strings "$crate/src/go_slice.rs"
 elif [[ $k == original-default ]]; then
   translate "$c" "$src" "$w/$k/repeat"
   diff -rq -- "$w/$k/repeat" "$crate"
   [[ ! -e "$crate/go2rust-append-profile.json" ]]
   [[ $(grep -c append_private_strings "$crate/src/ported/slices.rs") == 2 ]]
   [[ $(sha256sum "$w/cert/$k-go.stdout" | cut -d' ' -f1) == eb4ad3db8677a030a47d572a372555c99b9152a73e446f2b1c545f3d6aede36c ]]
 elif [[ $k == independent ]]; then
   [[ $(grep -c append_private_strings "$crate/src/ported/main.rs") == 3 ]]
   python3 -I - "$w/cert/$k-go.stdout" <<'PYTEST'
from pathlib import Path
import sys
out=Path(sys.argv[1]).read_bytes().splitlines()
assert out[2]==b"before: [zero] 1 5",out
assert out[3]==(b"mid: [live\xff a\0b e\xcc\x81] [zero live\xff a\0b] "
                b"[zero \xff a\0b e\xcc\x81 \xc3\xa9]"),out
PYTEST
 else
   [[ $(grep -c append_private_strings "$crate/src/ported/main.rs") == 1 ]]
   printf '[x y\377]\n' | cmp - "$w/cert/$k-go.stdout"
 fi
 if [[ $k == original-default || $k == original-heap ]]; then
  python3 -I - "$crate/go2rust-manifest.json" <<'PY'
import json,sys
from pathlib import Path
x=json.loads(Path(sys.argv[1]).read_text())["files"]
assert len(x)==1 and x[0]["go"]=="slices.go" and x[0]["rust"]=="src/ported/slices.rs",x
assert x[0]["sha256"]=="8935053f17369f2769d93460588c725a0d44b0aa474cdf211f468681c16b3586",x
PY
 fi
 rm -rf -- "$src" "$w/$k/program"
 native "$k"
done
cmp -- "$w/cert/original-default-go.stdout" "$w/cert/original-heap-go.stdout"
for k in capacity spare dynamicview alias reuse viewescape callee effect closure conditional return grouped order bytecap; do
 dir="deny-$k"
 (cd "$w/$dir/go"; go build -p 1 -buildvcs=false -o "$w/$dir/oracle" .)
 rm -- "$w/$dir/oracle"
 reason='unsupported builtin append'
 case $k in
  closure) reason='local inline closure captures a reassigned binding';;
  grouped) reason='parenthesized builtin is not lowered with contents-only private string slice append';;
  order) reason='contents-only private string slice append graph mixes calls with potentially trapping operands';;
  bytecap) reason='unmodeled slice capacity';;
 esac
 deny "$c" "$dir" main.go "$reason"
done
if [[ -n $evidence ]]; then
 mkdir -- "$evidence"
 cp -a "$w/cert" "$evidence/receipts"
 for k in original-default original-heap independent trap; do cp -a "$w/$k/rust" "$evidence/$k"; done
fi
echo 'PASS unchanged Slices in default and explicit heap; existing heap output byte-identical; 14 atomic controls and a pre-panic output witness.'
