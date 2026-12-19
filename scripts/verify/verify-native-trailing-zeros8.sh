#!/usr/bin/env bash
# Usage: ./verify-native-trailing-zeros8.sh [current-go2rust] [pre-mapping-go2rust]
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
src="$d/fixtures/native-trailing-zeros8"
translate() {
 local bin=$1 root=$2 out=$3; shift 3
 "$bin" translate --source "$root" --package . --tests omit --postprocess none --out "$out" "$@"
}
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
 refuse "$(realpath -e -- "$before")" "$src" old-storage 'separate a map, pointer or slice read from sibling calls'
 grep -Fq '"path":"main.go","line":17' "$w/old-storage.log"
fi
(cd "$src"; go run -p 1 -buildvcs=false .) >"$w/go"
translate "$c" "$src" "$w/rust" --stdlib-calls
translate "$c" "$src" "$w/repeat" --stdlib-calls
diff -rq "$w/rust" "$w/repeat"
translate "$c" "$src" "$w/unlogged"
ledger=go2rust-stdlib-call-sites.json
[[ ! -e "$w/unlogged/$ledger" ]]
diff -rq --exclude "$ledger" "$w/rust" "$w/unlogged"

python3 -I - "$src" "$w" <<'PY'
import hashlib,json,re,sys
from pathlib import Path
src,w=map(Path,sys.argv[1:])
rust=w/'rust'
def trailing(n):
    n &= 255
    for k in range(8):
        if (n >> k) & 1:
            return k
    return 8
weights=[2,3,5,7,11,13,17,19]
rows=[f'{n} {trailing(n)} {sum(v for k,v in enumerate(weights) if (n>>k)&1)}' for n in range(256)]
rows += [f'{n} {trailing(n)}' for n in [-257,-256,-129,-128,-1,256,768]]
rows += ['7 1 0 8 73 57']  # once-only argument, live byte read, zero, fake package and method
rows += ['0 3']           # explicit-capacity replacement for the refused Go conversion
(w/'expected').write_text('\n'.join(rows)+'\n')
assert (w/'expected').read_bytes()==(w/'go').read_bytes()
data=json.loads((rust/'go2rust-manifest.json').read_text())
assert [(x['go'],x['rust']) for x in data['files']]==[
    ('fakebits/fake.go','src/ported/fakebits/fake.rs'), ('main.go','src/ported/main.rs')],data
for row in data['files']:
    assert row['role']=='production' and row['sha256']==hashlib.sha256((src/row['go']).read_bytes()).hexdigest(),row
calls=json.loads((rust/'go2rust-stdlib-call-sites.json').read_text())
symbol='math/bits.TrailingZeros8'
sites=[{'package':'example.org/trailing-zeros8','go':'main.go','line':i+1,'column':m.start()+1,
        'symbol':symbol,'kind':'rust-primitive'}
       for i,line in enumerate((src/'main.go').read_bytes().splitlines())
       for m in re.finditer(rb'(?:\(bit\.TrailingZeros8\)|bit\.TrailingZeros8)\(',line)]
assert len(sites)==7 and calls['sites']==sites and calls['counts']==[
    {'symbol':symbol,'kind':'rust-primitive','count':7}],calls
assert (rust/'src/ported/main.rs').read_bytes().count(b'u8::trailing_zeros(')==7
assert not any(rust.rglob('*.go'))
PY

sys=$(rustc --print sysroot)/bin
for name in cargo rustc rustdoc; do ln -s "$sys/$name" "$w/tools/$name"; done
for name in cc gcc as ar ld; do ln -s "$(realpath -- "$(command -v "$name")")" "$w/tools/$name"; done
if PATH="$w/tools" command -v go >/dev/null; then exit 1; fi
native() {
 local bin=$1 profile=$2; shift 2
 local mode=()
 if [[ "$profile" == release ]]; then mode=(--release); fi
 (cd "$bin"; env -i PATH="$w/tools" HOME="$w/native-home" TMPDIR="$w/tmp" CARGO_BUILD_JOBS=1 \
  CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" run \
  --quiet --offline --locked "${mode[@]}" "$@")
}
for profile in debug release; do
 native "$w/rust" "$profile" >"$w/$profile"
 cmp "$w/expected" "$w/$profile"
done
sed -i 's/u8::trailing_zeros(/u8::leading_zeros(/g' "$w/repeat/src/ported/main.rs"
native "$w/repeat" release >"$w/mutated"
if cmp -s "$w/expected" "$w/mutated"; then echo 'Leading-zero mutant survived' >&2; exit 1; fi

# Independent Go callers, never translated: confirm actual observable
# order before checking the atomic error on the unmodified probe package.
probe() {
 mkdir -p "$w/$1/cmd/proof"
 printf 'module example.org/bitprobe\n\ngo 1.26.3\n' >"$w/$1/go.mod"
}
probe alias
cat >"$w/alias/probe.go" <<'GO'
package bitprobe
import "math/bits"
func mutate(a []byte) byte { a[0]=5; return 4 }
func Run(a []byte) int { return int(a[0])+bits.TrailingZeros8(mutate(a)) }
GO
cat >"$w/alias/cmd/proof/main.go" <<'GO'
package main
import ("fmt";"example.org/bitprobe")
func main(){ fmt.Println(bitprobe.Run([]byte{1})) }
GO
(cd "$w/alias"; go run -p 1 ./cmd/proof) | cmp - <(printf '7\n')
refuse "$c" "$w/alias" bad-alias 'separate a map, pointer or slice read from sibling calls'

for kind in nested indirect dead-bit; do
 probe "$kind"
 cat >"$w/$kind/probe.go" <<'GO'
package bitprobe
import "math/bits"
func touch(a []byte) int { a[0]=9; return 4 }
GO
 if [[ "$kind" == nested ]]; then
  cat >>"$w/$kind/probe.go" <<'GO'
func Run(d int,a []byte) int { return bits.TrailingZeros8(uint8(10/d + touch(a))) }
GO
 elif [[ "$kind" == indirect ]]; then
  cat >>"$w/$kind/probe.go" <<'GO'
func helper(a []byte) int { a[0]=9; return bits.TrailingZeros8(a[0]) }
func Run(d int,a []byte) int { return 10/d + helper(a) }
GO
 else
  cat >>"$w/$kind/probe.go" <<'GO'
// The sole native bit site is not evaluated by Go, but the Rust emitter
// still lowers it. Admitting that site must activate ordinary order proof.
func Run(d int,a []byte) int {
 if false && bits.TrailingZeros8(8) != 0 { return 1 }
 return 10/d + touch(a)
}
GO
 fi
 cat >"$w/$kind/cmd/proof/main.go" <<'GO'
package main
import ("fmt";"example.org/bitprobe")
func main(){ a:=[]byte{0}; defer func(){ if recover()!=nil { fmt.Println(a[0]) } }(); bitprobe.Run(0,a) }
GO
 (cd "$w/$kind"; go run -p 1 ./cmd/proof) | cmp - <(printf '9\n')
 refuse "$c" "$w/$kind" "bad-$kind" 'bit trailing-zero graph mixes calls with potentially trapping operands'
done

# Keep capacity checking active for both a live intrinsic and one emitted
# under constant-short-circuit syntax. The post-emission use bit matters
# independently of the graph's preflight order-guard activation.
for kind in capacity dead-capacity; do
 probe "$kind"
 cat >"$w/$kind/probe.go" <<'GO'
package bitprobe
import "math/bits"
//go:noinline
func Run(s string) (int, int) {
 b:=[]byte(s)
 b[0]=3
GO
 if [[ "$kind" == capacity ]]; then
  cat >>"$w/$kind/probe.go" <<'GO'
 return bits.TrailingZeros8(uint8(cap(b))),cap(b)
}
GO
  expected='5 32'
 else
  cat >>"$w/$kind/probe.go" <<'GO'
 if false && bits.TrailingZeros8(8) != 0 { return 1, 1 }
 return len(b),cap(b)
}
GO
  expected='3 32'
 fi
 cat >"$w/$kind/cmd/proof/main.go" <<'GO'
package main
import ("fmt";"example.org/bitprobe")
func main(){ fmt.Println(bitprobe.Run("abc")) }
GO
 (cd "$w/$kind"; go run -p 1 ./cmd/proof) | cmp - <(printf '%s\n' "$expected")
 refuse "$c" "$w/$kind" "bad-$kind" 'dynamic string-to-byte conversion may expose unmodeled slice capacity in a graph using math/bits.TrailingZeros8'
done
echo 'PASS: all 256 unsigned byte inputs and all 256 mask sums, once-only arguments, 7 exact sites, 6 Go-valid ordering/capacity refusals, Go-free debug/release and mutation detection.'
