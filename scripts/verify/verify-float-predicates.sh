#!/usr/bin/env bash
# Usage: ./verify-float-predicates.sh [current-go2rust] [pre-mapping-go2rust]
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
src="$d/fixtures/native-float-predicates"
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
 refuse "$(realpath -e -- "$before")" "$src" old-classifier 'nonlocal selector or field/method'
 grep -Fq '"path":"class.go"' "$w/old-classifier.log"
fi
translate "$c" "$src" "$w/rust"
translate "$c" "$src" "$w/repeat"
diff -rq "$w/rust" "$w/repeat"
python3 -I - "$d" "$w" "$src" <<'PY'
import hashlib,json,random,sys
from pathlib import Path
d,w,src=map(Path,sys.argv[1:])
rust=w/'rust'
edge=[0,1,0x000fffffffffffff,0x0010000000000000,0x3ff0000000000000,0x7fefffffffffffff,
      0x7ff0000000000000,0x7ff0000000000001,0x7ff7ffffffffffff,0x7ff8000000000000,
      0x7fffffffffffffff]
signs=[-(1<<63),-9001,-1,0,1,5,9001,(1<<63)-1]
rng=random.Random(0x49534e414e)
patterns=edge+[(1<<63)|x for x in edge]+[rng.getrandbits(64) for _ in range(512)]
rows=[]
flags=lambda xs: " ".join("true" if v else "false" for v in xs)
with (w/'cases').open('w') as tape:
    for x in patterns:
        for sign in signs:
            tape.write(f'{x:016x} {sign}\n')
            nan=(x&0x7ff0000000000000)==0x7ff0000000000000 and bool(x&0x000fffffffffffff)
            inf=(sign>=0 and x==0x7ff0000000000000) or (sign<=0 and x==0xfff0000000000000)
            zero=x in (0,1<<63)
            rows.append(f'{flags([nan,inf,inf,nan])} 12 121 {flags([zero,sign==5 and zero])}')
rows.append('true false')  # signed infinity with explicit zero/nonzero byte capacity
(w/'expected').write_text('\n'.join(rows)+'\n')
assert len(rows)==4273
md=json.loads((rust/'go2rust-manifest.json').read_text())
assert [(x['go'],x['rust']) for x in md['files']]==[
    ('class.go','src/ported/class.rs'),('fakemath/fake.go','src/ported/fakemath/fake.rs')],md
for x in md['files']:
    assert x['role']=='production' and x['sha256']==hashlib.sha256((src/x['go']).read_bytes()).hexdigest(),x
receipt=json.loads((rust/'go2rust-float-profile.json').read_text())
assert receipt['adapters']==['math.Inf','math.IsInf','math.IsNaN'] and not receipt.get('test_only'),receipt
assert not any(rust.rglob('*.go'))
module='p_'+hashlib.sha256(b'example.org/float-predicates').hexdigest()[:16]
for name in ('rust','repeat'):
    target=w/name/'examples'
    target.mkdir()
    target.joinpath('driver.rs').write_text((d/'oracle/float_predicates/driver.rs.in').read_text().replace('PKG',module))
PY
(cd "$src"; go run -p 1 -buildvcs=false ./cmd/check <"$w/cases") >"$w/go"
cmp "$w/expected" "$w/go"

sys=$(rustc --print sysroot)/bin
for name in cargo rustc rustdoc; do ln -s "$sys/$name" "$w/tools/$name"; done
for name in cc gcc as ar ld; do ln -s "$(realpath -- "$(command -v "$name")")" "$w/tools/$name"; done
if PATH="$w/tools" command -v go >/dev/null; then exit 1; fi
native() {
 local bin=$1 profile=$2
 local mode=()
 if [[ "$profile" == release ]]; then mode=(--release); fi
 (cd "$bin"; env -i PATH="$w/tools" HOME="$w/native-home" TMPDIR="$w/tmp" CARGO_BUILD_JOBS=1 \
  CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" run \
  --quiet --offline --locked "${mode[@]}" --example driver) <"$w/cases"
}
for profile in debug release; do
 native "$w/rust" "$profile" >"$w/$profile"
 cmp "$w/expected" "$w/$profile"
done
sed -i 's/_g_classify_sign >= 0/_g_classify_sign == 1/g;s/_g_classify_sign <= 0/_g_classify_sign == -1/g' "$w/repeat/src/ported/class.rs"
native "$w/repeat" release >"$w/mutated"
if cmp -s "$w/expected" "$w/mutated"; then echo 'Unit-sign-only mutant survived' >&2; exit 1; fi

probe() {
 mkdir -p "$w/$1/cmd/proof"
 printf 'module example.org/class-probe\n\ngo 1.26.3\n' >"$w/$1/go.mod"
}
for mode in sibling indirect dead-only; do
 probe "$mode"
 cat >"$w/$mode/probe.go" <<'GO'
package classprobe
import "math"
func touch(a []byte) int { a[0] = 9; return 4 }
GO
 if [[ "$mode" == sibling ]]; then
  cat >>"$w/$mode/probe.go" <<'GO'
func Run(d int, a []byte) {
 _ = math.IsInf(float64(10/d), touch(a))
}
GO
 elif [[ "$mode" == indirect ]]; then
  cat >>"$w/$mode/probe.go" <<'GO'
func helper(a []byte) int { a[0] = 9; if math.IsNaN(1) { return 0 }; return 4 }
func Run(d int, a []byte) { _ = 10/d + helper(a) }
GO
 else
  cat >>"$w/$mode/probe.go" <<'GO'
func Dead(f float64) bool { return false && math.IsNaN(f) }
func Run(d int, a []byte) { _ = 10/d + touch(a) }
GO
 fi
 cat >"$w/$mode/cmd/proof/main.go" <<'GO'
package main
import ("fmt";"example.org/class-probe")
func main(){ a:=[]byte{0}; defer func(){ if recover()!=nil { fmt.Println(a[0]) } }(); classprobe.Run(0,a) }
GO
 (cd "$w/$mode"; go run -p 1 ./cmd/proof) | cmp - <(printf '9\n')
 if [[ "$mode" == sibling ]]; then
  refuse "$c" "$w/$mode" bad-sibling 'mixes calls with potentially trapping operands'
 else
  refuse "$c" "$w/$mode" bad-indirect 'math classification graph mixes calls with potentially trapping operands'
 fi
done

for mode in capacity dead-capacity; do
 probe "$mode"
 if [[ "$mode" == capacity ]]; then
  cat >"$w/$mode/probe.go" <<'GO'
package classprobe
import "math"
//go:noinline
func Run(s string) (bool,int) {
 b:=[]byte(s)
 b[0]=3
 return math.IsInf(math.Inf(1),cap(b)-32), cap(b)
}
GO
 else
  # The only classifier is emitted in a dead arm; its post-emission
  # receipt must still keep the ordinary graph's live capacity check.
  cat >"$w/$mode/probe.go" <<'GO'
package classprobe
import "math"
func Dead(f float64) bool { return false && math.IsNaN(f) }
//go:noinline
func Run(s string) (bool,int) {
 b:=[]byte(s)
 b[0]=3
 return cap(b)==32, cap(b)
}
GO
 fi
 cat >"$w/$mode/cmd/proof/main.go" <<'GO'
package main
import ("fmt";"example.org/class-probe")
func main(){ fmt.Println(classprobe.Run("abc")) }
GO
 (cd "$w/$mode"; go run -p 1 ./cmd/proof) | cmp - <(printf 'true 32\n')
 refuse "$c" "$w/$mode" "bad-$mode" 'dynamic string-to-byte conversion may expose unmodeled slice capacity in a graph using math.IsNaN or math.IsInf'
done
echo 'PASS: 4,272 raw-binary64/sign pairs plus explicit capacity, observable argument order/once-only evaluation, 5 atomic Go-valid refusals including dead-only classification, Go-free debug/release, and unit-sign mutant detected.'
