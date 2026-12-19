#!/usr/bin/env bash
# Reproduce two print features without counting a partially supported lesson.
set -euo pipefail
[[ $# == 3 || $# == 4 ]]
[[ $1 == headers || $1 == both || $1 == both+heap ]]
mode=$1 c=$(realpath -e -- "$2") pin=$(realpath -e -- "$3")
evidence=${4:-}
[[ $(sha256sum "$pin" | cut -d' ' -f1) == 8935053f17369f2769d93460588c725a0d44b0aa474cdf211f468681c16b3586 ]]
[[ $(git hash-object "$pin") == e9939eddbc8e51d88909fee1d061728ba791827d ]]
[[ $(go version | awk '{print $3,$4}') == 'go1.26.3 linux/amd64' ]]
sys=$(rustc --print sysroot)/bin
[[ $("$sys/rustc" --version | awk '{print $2}') == 1.93.1 ]]
export GOENV=off GOWORK=off GOTOOLCHAIN=local GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1 GOPROXY=off GOSUMDB=off GOTELEMETRY=off
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
mkdir "$w"/{cert,tools,home}
if [[ -n $evidence ]]; then [[ ! -e $evidence && ! -L $evidence ]]; fi
for t in cargo rustc rustdoc; do ln -s "$sys/$t" "$w/tools/$t"; done
for t in cc gcc as ar ld; do ln -s "$(realpath -- "$(command -v "$t")")" "$w/tools/$t"; done
if PATH="$w/tools" command -v go >/dev/null; then exit 1; fi
python3 -I - "$pin" "$w" <<'PY'
from pathlib import Path
import sys
src,w=map(Path,sys.argv[1:])
raw=src.read_bytes()
ls=raw.splitlines(keepends=True)
def mod(name,body,filename='slices.go'):
    d=w/name/'go'
    d.mkdir(parents=True)
    (d/filename).write_bytes(body)
    (d/'go.mod').write_text(f'module example.invalid/gobyexample/{name}\n\ngo 1.26.3\n')
def fixture(body,decl=''):
    return (f'package main\nimport "fmt"\n{decl}\nfunc main() {{ {body} }}\n').encode()
mod('original',raw)
assert b'fmt.Println("uninit:", s, s == nil, len(s) == 0)' in ls[17]
assert b'fmt.Println("emp:", s, "len:", len(s), "cap:", cap(s))' in ls[27]
assert b'fmt.Println("2d: ", twoD)' in ls[93]
# These are explicitly independent prefix/ending commands. Preserve
# their executable source bytes, not their claim to be the full program.
mod('header-excerpt',b''.join(ls[:38]).replace(b'\t"slices"\n',b'',1)+b'}\n')
mod('ragged-excerpt',b'package main\nimport "fmt"\nfunc main() {\n'+b''.join(ls[85:94])+b'}\n')
mod('header-controls', fixture(r'''
    var zero []string
    fmt.Println("nil",zero,zero==nil,nil==zero,len(zero)==0,cap(zero))
    v:=make([]string,0,4)
    fmt.Println("empty",v,v!=nil,nil!=v,0==len(v),cap(v),0<cap(v))
    grow:=v[:3:3]
    grow[0]="raw\xff\x00"
    grow[2]="e\u0301"
    fmt.Println("view",grow,cap(grow)==3,4!=len(grow),len(v),cap(v))
    w:=[]int{2,9}
    log:=[]int{0}
    fmt.Println("mixed",w,len(w),cap(w),nonempty(log,w))
    fmt.Println("after",w,log)
''',r'''
    func nonempty(log,v []int) bool {log[0]++; v[0]=8; return true}
'''))
mod('ragged-controls',fixture(r'''
    var nilRows [][]int
    noRows:=make([][]int,0,3)
    fmt.Println("nil",nilRows,len(nilRows),nilRows==nil)
    fmt.Println("empty",noRows,cap(noRows),noRows!=nil)
    rows:=make([][]int,5)
    row:=[]int{7,8,9}
    rows[1]=[]int{}
    rows[2]=row
    rows[3]=row[:2]
    rows[4]=row[1:3:3]
    fmt.Println("live",rows,mutate(rows,row))
    fmt.Println("views",rows,row)
    view:=rows[2:5]
    alias:=rows
    alias[2]=[]int{42}
    fmt.Println("patched",view,alias,row)
''',r'''
    func mutate(a [][]int,v []int) string {
        v[0]=-9
        a[2]=v[:1]
        return "raw\xff\x00"
    }
'''))
mod('header-view-deny',fixture('s:=[]int{2}; fmt.Println(s,len(s[:0]))'))
mod('header-shadow-deny',fixture('s:=[]int{2}; fmt.Println(s,len(s)==1)','func len(a []int) int {return 1}'))
mod('header-trap-deny',fixture('s:=[]int{2}; rows:=[][]int{s}; fmt.Println(s,len(rows[index(rows)]),mark(s))','func index(rows [][]int)int{return 0}\nfunc mark(v []int)int{v[0]=7; return 7}'))
mod('ragged-named-deny',fixture('v:=[][]Item{{1}}; fmt.Println(v)','type Item int\nfunc (Item) String()string{return "custom"}'))
PY
translate() { "$c" translate --source "$1" --package . --tests omit --postprocess none --out "$2" "${@:3}"; }
rust_build() {
  env -i PATH="$w/tools" HOME="$w/home" CARGO_HOME="$w/home/cargo" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" build --offline --locked --quiet "$@"
}
qual() {
  local k=$1 src="$w/$1/go" crate="$w/$1/rust" profile
  shift
  local -a flags=() go_flags=()
  if (( $# )); then go_flags+=(-gcflags=all=-d=variablemakethreshold=0); fi
  (cd "$src"; go build -p 1 -buildvcs=false "${go_flags[@]}" -o "$w/$k/go-bin" .)
  "$w/$k/go-bin" >"$w/cert/$k-go.stdout" 2>"$w/cert/$k-go.stderr"
  [[ ! -s "$w/cert/$k-go.stderr" ]]
  translate "$src" "$crate" "$@"
  if [[ $k == original ]]; then
    python3 -I - "$crate/go2rust-manifest.json" <<'PY'
import json,sys
from pathlib import Path
r=json.loads(Path(sys.argv[1]).read_bytes())['files']
assert len(r)==1 and r[0]['go']=='slices.go' and r[0]['rust']=='src/ported/slices.rs'
assert r[0]['sha256']=='8935053f17369f2769d93460588c725a0d44b0aa474cdf211f468681c16b3586'
PY
  fi
  rm -rf -- "$src" "$w/$k/go-bin"
  for profile in debug release; do
    flags=(); [[ $profile == debug ]] || flags+=(--release)
    rust_build --manifest-path "$crate/Cargo.toml" "${flags[@]}"
    env -i PATH="$w/tools" HOME="$w/home" "$crate/target/$profile/go2rust-output" >"$w/cert/$k-rust-$profile.stdout" 2>"$w/cert/$k-rust-$profile.stderr"
    [[ ! -s "$w/cert/$k-rust-$profile.stderr" ]]
    cmp -- "$w/cert/$k-go.stdout" "$w/cert/$k-rust-$profile.stdout"
    rm -rf -- "$crate/target"
  done
}
deny() {
  local k=$1 line=$2 want=$3 target="$w/$1/denied" rc=0
  translate "$w/$k/go" "$target" >"$w/cert/$k.json" 2>&1 || rc=$?
  [[ $rc == 2 && ! -e $target && ! -L $target ]]
  python3 -I - "$w/cert/$k.json" "$line" "$want" <<'PY'
import json,sys
from pathlib import Path
r=json.loads(Path(sys.argv[1]).read_text())
assert r['code']=='unsupported' and r['path']=='slices.go',r
assert not sys.argv[2] or r['line']==int(sys.argv[2]),r
assert any(x in r['detail'] for x in sys.argv[3].split('|')),r
PY
}
qual header-excerpt
qual header-controls
for k in header-view-deny header-shadow-deny header-trap-deny; do
  (cd "$w/$k/go"; go build -p 1 -buildvcs=false -o "$w/$k/oracle" .)
  rm -- "$w/$k/oracle"
done
deny header-view-deny '' 'with sibling calls requires stable local'
deny header-shadow-deny '' 'with sibling calls requires stable local'
deny header-trap-deny 5 'separate a map, pointer or slice read from sibling calls into separate statements'
# Append is not part of this implementation lane. Never conflate heap
# qualification with default coverage, even if both print surfaces pass.
deny original 46 'unsupported builtin append'
if [[ $mode != headers ]]; then
  qual ragged-excerpt
  qual ragged-controls
  (cd "$w/ragged-named-deny/go"; go build -p 1 -buildvcs=false -o "$w/ragged-named-deny/oracle" .)
  rm -- "$w/ragged-named-deny/oracle"
  deny ragged-named-deny 5 'non-scalar or named type: [][]example.invalid/gobyexample/ragged-named-deny.Item'
fi
if [[ $mode == both+heap ]]; then
  qual original --append-profile go1.26.3-linux-amd64-v1-heap
fi
if [[ -n $evidence ]]; then
  mkdir -- "$evidence"
  cp -a "$w/cert" "$evidence/receipts"
  for m in "$w"/*/rust; do
    cp -a "$m" "$evidence/$(basename "$(dirname "$m")")"
  done
fi
printf 'Slices Println pass: %s (default whole lesson still refuses append at line 46)\n' "$mode"
