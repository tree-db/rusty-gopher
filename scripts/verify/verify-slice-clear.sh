#!/usr/bin/env bash
# Usage: ./verify-slice-clear.sh [current-go2rust] [pre-clear-go2rust]
set -euo pipefail
(( $# <= 2 )) || { echo "usage: $0 [current-go2rust] [pre-clear-go2rust]" >&2; exit 2; }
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
src="$d/fixtures/clear-slice"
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
 refuse "$before" "$src" old-clear 'unsupported builtin clear'
fi
translate "$c" "$src" "$w/rust"
translate "$c" "$src" "$w/repeat"
diff -rq "$w/rust" "$w/repeat"

python3 -I - "$d" "$w" "$src" <<'PY'
import hashlib,json,random,sys
from pathlib import Path
d,w,src=map(Path,sys.argv[1:])
rng=random.Random(0x434c454152)
cases=[(8,1,3,5,0,5,5),(8,2,0,4,1,1,2),(4,0,4,4,0,4,4),(8,1,3,5,3,5,5)]
for _ in range(252):
    n=rng.randrange(1,81); off=rng.randrange(n+1); cap=rng.randrange(n-off+1)
    ln=rng.randrange(cap+1); max=rng.randrange(cap+1)
    hi=rng.randrange(max+1); lo=rng.randrange(hi+1)
    cases.append((n,off,ln,cap,lo,hi,max))
(w/'tape').write_text(''.join(' '.join(map(str,row))+'\n' for row in cases))
rows=[]
for n,off,ln,cap,lo,hi,max in cases:
    data=bytearray((17+i*31)%256 for i in range(n))
    data[off+lo:off+hi]=bytes(hi-lo)
    rows.append(f'{data.hex()} {ln} {cap} false')
rows += ['true false 0 5', '0a00000d 0a00000d true 5', 'true 292a 51',
         '0 0 0 0 0 0', '0a00000d 1', '0a0b0c0d 12 true']
(w/'expected').write_text('\n'.join(rows)+'\n')
assert len(rows)==262
manifest=json.loads((w/'rust/go2rust-manifest.json').read_text())
assert len(manifest['files'])==1 and manifest['files'][0]['go']=='scrub.go',manifest
assert manifest['files'][0]['rust']=='src/ported/scrub.rs'
assert manifest['files'][0]['sha256']==hashlib.sha256((src/'scrub.go').read_bytes()).hexdigest()
assert not any((w/'rust').rglob('*.go'))
module='p_'+hashlib.sha256(b'example.org/clear-slice').hexdigest()[:16]
for name in ('rust','repeat'):
    out=w/name/'examples'
    out.mkdir()
    out.joinpath('oracle.rs').write_text((d/'oracle/clear_slice/driver.rs.in').read_text().replace('PKG',module))
PY
(cd "$src"; go run -p 1 -buildvcs=false ./cmd/oracle <"$w/tape") >"$w/go"
cmp "$w/expected" "$w/go"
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
sed -i '/\.fill_with(T::default)/s/self.off + self.len/self.off + self.cap/' "$w/repeat/src/go_slice.rs"
native "$w/repeat" release >"$w/mutated"
if cmp -s "$w/expected" "$w/mutated"; then echo 'Mutant clearing capacity rather than length survived' >&2; exit 1; fi

probe() {
 mkdir -p "$w/$1"
 printf 'module example.org/clear-probe\n\ngo 1.26.3\n' >"$w/$1/go.mod"
 printf 'package probe\n%s\n' "$2" >"$w/$1/probe.go"
 (cd "$w/$1"; go build -p 1 .)
}
probe pointer 'func Clear(s []*int) { clear(s) }'
refuse "$c" "$w/pointer" bad-pointer 'non-scalar or named type'
probe global 'var table=[]byte{1,2,3}; func Clear(){clear(table)}'
refuse "$c" "$w/global" bad-global '"path":"probe.go"'
probe capacity '//go:noinline
func Run(s string)(int,byte){b:=[]byte(s);b[0]=3;clear(b);return cap(b),b[0]}'
mkdir -p "$w/capacity/cmd/proof"
cat >"$w/capacity/cmd/proof/main.go" <<'GO'
package main
import ("fmt"; p "example.org/clear-probe")
func main(){ fmt.Println(p.Run("abc")) }
GO
(cd "$w/capacity"; go run -p 1 ./cmd/proof) | cmp - <(printf '32 0\n')
refuse "$c" "$w/capacity" bad-capacity 'dynamic string-to-byte conversion may expose unmodeled slice capacity in a graph using slice clear'
probe dead 'func dead(s []byte){if false {clear(s)}}
func touch(b []byte)int{b[0]=9;return 4}
func Run(d int,b []byte){_=10/d+touch(b)}'
mkdir -p "$w/dead/cmd/proof"
cat >"$w/dead/cmd/proof/main.go" <<'GO'
package main
import ("fmt"; p "example.org/clear-probe")
func main(){ a:=[]byte{0}; defer func(){ if recover()!=nil { fmt.Println(a[0]) } }(); p.Run(0,a) }
GO
(cd "$w/dead"; go run -p 1 ./cmd/proof) | cmp - <(printf '9\n')
refuse "$c" "$w/dead" bad-dead 'slice clear graph mixes calls with potentially trapping operands'

probe map-only 'func Reset(m map[int]int){clear(m)}'
probe shadowed 'func clear(b []byte){b[0]=90};func Run(b []byte){clear(b)}'
for fixed in map-only shadowed; do
 translate "$c" "$w/$fixed" "$w/$fixed-rust"
 if grep -R -q 'clear_elements' "$w/$fixed-rust/src"; then exit 1; fi
 if [[ -n "$before" ]]; then
  translate "$before" "$w/$fixed" "$w/$fixed-before"
  diff -rq "$w/$fixed-before" "$w/$fixed-rust"
 fi
done
echo 'PASS: 256 clear windows + 6 typed controls, nil/cap/content aliases, live named-slice pointer, once-only and pre-panic effects, 4 atomic refusals, unchanged map/shadowed routes, and capacity mutant detected in Go-free Rust.'
