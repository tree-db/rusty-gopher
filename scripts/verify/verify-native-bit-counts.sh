#!/usr/bin/env bash
# Usage: ./verify-native-bit-counts.sh [current-go2rust] [pre-mapping-go2rust]
# Optional TREEDB_QUANT_SOURCE: exact TreeDB 22da88099f production snapshot.
set -euo pipefail
(( $# <= 2 )) || { echo "usage: $0 [current-go2rust] [pre-mapping-go2rust]" >&2; exit 2; }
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
src="$d/fixtures/native-bit-counts"
translate() {
 local bin=$1 root=$2 pkg=$3 out=$4; shift 4
 "$bin" translate --source "$root" --package "$pkg" --tests omit --postprocess none --out "$out" "$@"
}
refuse() {
 local bin=$1 root=$2 pkg=$3 name=$4 want=$5 rc=0
 translate "$bin" "$root" "$pkg" "$w/$name" >"$w/$name.log" 2>&1 || rc=$?
 if [[ "$rc" != 2 || -e "$w/$name" || -L "$w/$name" ]] || ! grep -Fq "$want" "$w/$name.log"; then
  cat "$w/$name.log" >&2
  echo "Expected atomic refusal ($name), got $rc" >&2
  exit 1
 fi
}
if [[ -n "$before" ]]; then
 before=$(realpath -e -- "$before")
 refuse "$before" "$src" . old-pop 'nonlocal selector or field/method'
fi
(cd "$src"; go run -p 1 -buildvcs=false .) >"$w/go"
(cd "$src"; go run -p 1 -buildvcs=false -gcflags=example.org/bit-counts=-l .) >"$w/go-noinline"
translate "$c" "$src" . "$w/rust" --stdlib-calls
translate "$c" "$src" . "$w/repeat" --stdlib-calls
diff -rq "$w/rust" "$w/repeat"
translate "$c" "$src" . "$w/unlogged"
ledger=go2rust-stdlib-call-sites.json
[[ ! -e "$w/unlogged/$ledger" ]]
diff -rq --exclude "$ledger" "$w/rust" "$w/unlogged"
python3 -I - "$src" "$w" <<'PY'
import hashlib,json,re,sys
from pathlib import Path
src,w=map(Path,sys.argv[1:])
out=w/'rust'
pop = lambda n: sum((n >> i) & 1 for i in range(16))
nbits = lambda n: next(i for i in range(65) if 2**i > n)
rows=[f'{n} {d} {pop((n+255*256) % 2**d)}' for n in range(256) for d in range(1,17)]
rows += [f'{i} {nbits(2**i-1)} {nbits(2**i)} {nbits(2**i+1)}' for i in range(64)]
rows += ['64']
rows += [f'{n} {next(2**i for i in range(9) if 2**i >= n)}' for n in range(1,130)]
rows += ['1 64 12 53 74 89']
assert len(rows)==4291
(w/'expected').write_text('\n'.join(rows)+'\n')
data=json.loads((out/'go2rust-manifest.json').read_text())
assert [(x['go'],x['rust']) for x in data['files']]==[
 ('fakebits/fake.go','src/ported/fakebits/fake.rs'),('main.go','src/ported/main.rs')],data
for row in data['files']:
    assert row['role']=='production' and row['sha256']==hashlib.sha256((src/row['go']).read_bytes()).hexdigest()
assert not any(out.rglob('*.go'))
ops={'OnesCount8':3,'Len':6}
sites=[]
for line,text in enumerate((src/'main.go').read_text().splitlines(),1):
    for match in re.finditer(r'(?:\(bit\.(OnesCount8|Len)\)|bit\.(OnesCount8|Len))\(',text):
        symbol=match.group(1) or match.group(2)
        sites.append(dict(package='example.org/bit-counts',go='main.go',line=line,column=match.start()+1,
                          symbol='math/bits.'+symbol,kind='rust-primitive'))
calls=json.loads((out/'go2rust-stdlib-call-sites.json').read_text())
assert len(sites)==9 and calls['sites']==sites and calls['counts']==[
    dict(symbol='math/bits.'+symbol,kind='rust-primitive',count=count) for symbol,count in ops.items()],calls
rust=(out/'src/ported/main.rs').read_text()
assert rust.count('u8::count_ones(')==3 and rust.count('u64::leading_zeros(')==6
assert 'g_Len(' in rust and 'g_OnesCount8(' in rust
adapters=json.loads((out/'go2rust-stdlib-adapters.json').read_text())
assert any('math/bits.OnesCount8' in x for x in adapters['provided'])
assert any('math/bits.Len (' in x for x in adapters['provided'])
PY
cmp "$w/expected" "$w/go"
cmp "$w/expected" "$w/go-noinline"
sys=$(rustc --print sysroot)/bin
for name in cargo rustc rustdoc; do ln -s "$sys/$name" "$w/tools/$name"; done
for name in cc gcc as ar ld; do ln -s "$(realpath -- "$(command -v "$name")")" "$w/tools/$name"; done
! PATH="$w/tools" command -v go
native() {
 local bin=$1 profile=$2 mode=()
 if [[ "$profile" == release ]]; then mode=(--release); fi
 (cd "$bin"; env -i PATH="$w/tools" HOME="$w/native-home" TMPDIR="$w/tmp" CARGO_BUILD_JOBS=1 \
  CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" run \
  --quiet --offline --locked "${mode[@]}")
}
for profile in debug release; do
 native "$w/rust" "$profile" >"$w/$profile"
 cmp "$w/expected" "$w/$profile"
done
mutate() {
 local kind=$1 original=$2 mutant=$3
 cp -a "$w/repeat" "$w/$kind"
 sed -i "s/$original/$mutant/g" "$w/$kind/src/ported/main.rs"
 native "$w/$kind" release >"$w/$kind.out"
 if cmp -s "$w/expected" "$w/$kind.out"; then echo "$kind mutant survived" >&2; exit 1; fi
}
mutate wrong-pop 'u8::count_ones(' 'u8::count_zeros('
mutate wrong-len '64 - u64::leading_zeros(' '64 - u64::trailing_zeros('

probe() {
 mkdir -p "$w/$1/cmd/proof"
 printf 'module example.org/bitprobe\n\ngo 1.26.3\n' >"$w/$1/go.mod"
 printf 'package bitprobe\nimport "math/bits"\n%s\n' "$2" >"$w/$1/probe.go"
 printf 'package main\nimport ("fmt";"example.org/bitprobe")\n%s\n' "$3" >"$w/$1/cmd/proof/main.go"
 (cd "$w/$1"; go run -p 1 ./cmd/proof) | cmp - <(printf '%s\n' "$4")
}
touch='func touch(a []byte) int { a[0]=9; return 4 }'
obs='func main(){ a:=[]byte{0}; defer func(){ if recover()!=nil { fmt.Println(a[0]) } }(); bitprobe.Run(0,a) }'
for k in nested-pop nested-len indirect-len dead-pop; do
 case "$k" in
  nested-pop) body='func Run(d int,a []byte) int { return bits.OnesCount8(uint8(10/d + touch(a))) }';;
  nested-len) body='func Run(d int,a []byte) int { return bits.Len(uint(10/d + touch(a))) }';;
  indirect-len) body='func helper(a []byte) int { a[0]=9; return bits.Len(uint(a[0])) }
func Run(d int,a []byte) int { return 10/d + helper(a) }';;
  dead-pop) body='func Run(d int,a []byte) int {
 if false && bits.OnesCount8(8) != 0 { return 1 }
 return 10/d + touch(a)
}';;
 esac
 probe "$k" "$touch"$'\n'"$body" "$obs" '9'
 refuse "$c" "$w/$k" . "bad-$k" 'native bit count graph mixes calls with potentially trapping operands'
done
probe alias 'func touch(a []byte) byte { a[0]=5; return 3 }
func Run(a []byte) int { return int(a[0])+bits.OnesCount8(touch(a)) }' \
 'func main(){fmt.Println(bitprobe.Run([]byte{1}))}' '7'
refuse "$c" "$w/alias" . bad-alias 'separate a map, pointer or slice read from sibling calls'

for k in capacity-pop dead-capacity-len; do
 case "$k" in
  capacity-pop) body='return bits.OnesCount8(byte(cap(b))),cap(b)'; expected='1 32';;
  dead-capacity-len) body='if false && bits.Len(uint(len(b))) != 0 { return 1,1 }; return len(b),cap(b)'; expected='3 32';;
 esac
 probe "$k" "//go:noinline
func Run(s string)(int,int) { b:=[]byte(s); b[0]=3; $body }" \
 'func main(){fmt.Println(bitprobe.Run("abc"))}' "$expected"
 refuse "$c" "$w/$k" . "bad-$k" 'dynamic string-to-byte conversion may expose unmodeled slice capacity in a graph using native bit counts'
done

if [[ -n "${TREEDB_QUANT_SOURCE:-}" ]]; then
 pinned=$(realpath -e -- "$TREEDB_QUANT_SOURCE")
 (cd "$pinned"; sha256sum -c <<'SHA'
ee8e9b5100b47decd91b5e128a7806b0cf6ac1a59bd382fd4636a8e697e98065  internal/rabitq/doc.go
af399f79eda2e412a6125ce68dfbfd55c47dc2438965b4079141aad9b1874d55  internal/rabitq/rabitq.go
826ae3385b64f8f64ac826473cf6d4ff0799b71b35f08dda4070d636043c3be6  internal/brq/brq.go
bf4228549ebffc5682254398e4a289f13cc91d16e1131fe8f7cc86e1a6ad3463  internal/brq/doc.go
b2986ca9e0940c3f97020d32f2ffe497f0b4877a8708a5f6f196082955c792a6  go.mod
SHA
 )
 if [[ -n "$before" ]]; then
  refuse "$before" "$pinned" ./internal/rabitq baseline-rabitq 'nonlocal selector or field/method'
  grep -Fq '"path":"internal/rabitq/rabitq.go","line":418' "$w/baseline-rabitq.log"
 fi
 refuse "$c" "$pinned" ./internal/rabitq candidate-rabitq 'Go binary32 formatting not lowered'
 grep -Fq '"path":"internal/rabitq/rabitq.go","line":437' "$w/candidate-rabitq.log"
 refuse "$c" "$pinned" ./internal/brq candidate-brq 'non-scalar or named type: []byte'
 grep -Fq '"path":"internal/brq/brq.go","line":362' "$w/candidate-brq.log"
 cat "$w/candidate-rabitq.log" "$w/candidate-brq.log"
fi
echo 'PASS: 4,291 byte/word/shift observations, 9 exact typed call sites, 7 Go-valid atomic refusals, Go-free debug/release, two mutants killed.'
