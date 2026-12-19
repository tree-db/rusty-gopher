#!/usr/bin/env bash
# Usage: ./verify-wrapped-errors.sh [current-go2rust] [pre-wrapping-go2rust]
set -euo pipefail
(( $# <= 2 )) || { echo "usage: $0 [current-go2rust] [pre-wrapping-go2rust]" >&2; exit 2; }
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
src="$d/fixtures/wrapped-errors"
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
 refuse "$before" "$src" old-wrap 'unsupported format verb'
 grep -Fq '"path":"wrap.go"' "$w/old-wrap.log"
fi
translate "$c" "$src" "$w/rust"
translate "$c" "$src" "$w/repeat"
diff -rq "$w/rust" "$w/repeat"

python3 -I - "$d" "$w" "$src" <<'PY'
import hashlib,json,random,sys
from pathlib import Path
d,w,src=map(Path,sys.argv[1:])
rng=random.Random(0x57524150)
texts=[b'',b'\0',b'\xff',b'q\"%w\r\n','λ👋'.encode(),bytes(range(256))]
texts += [rng.randbytes(n) for n in range(1,65)]
(w/'tape').write_text(''.join(f':{b.hex()}\n' for b in texts))
rows=[]
for body in texts:
    messages=[b'raw ['+body+b'] %',b'nil [%!w(<nil>)] %',b'tag [offset=-72] %',b'args:'+body+b':37']
    rows.append(' '.join(m.hex() for m in messages)+' true false false true true false true false true true false 123')
rows.append('true true true true true')  # retained shared chain tail and original EOF identity
(w/'expected').write_text('\n'.join(rows)+'\n')
assert len(rows)==71
stamp=json.loads((w/'rust/go2rust-manifest.json').read_text())
assert len(stamp['files'])==1 and stamp['files'][0]['go']=='wrap.go',stamp
assert stamp['files'][0]['rust']=='src/ported/wrap.rs'
assert stamp['files'][0]['sha256']==hashlib.sha256((src/'wrap.go').read_bytes()).hexdigest()
assert not any((w/'rust').rglob('*.go'))
module='p_'+hashlib.sha256(b'example.org/wrapped-errors').hexdigest()[:16]
for name in ('rust','repeat'):
    target=w/name/'examples'
    target.mkdir()
    target.joinpath('oracle.rs').write_text((d/'oracle/wrapped_errors/driver.rs.in').read_text().replace('PKG',module))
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
  CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" build \
  --quiet --offline --locked "${opts[@]}" --example oracle)
 (ulimit -s 512; env -i HOME="$w/native-home" PATH="$w/tools" "$where/target/$profile/examples/oracle") <"$w/tape"
}
for profile in debug release; do
 native "$w/rust" "$profile" >"$w/$profile"
 cmp "$w/expected" "$w/$profile"
done
# Exercise a graph with only text causes, which used the smaller legacy
# error representation before wrapping and needs no scalar-tag declarations.
mkdir "$w/plain"
printf 'module example.org/only-text-wrap\n\ngo 1.26.3\n' >"$w/plain/go.mod"
cat >"$w/plain/main.go" <<'GO'
package main
import ("errors";"fmt")
func main() {
 cause:=errors.New("identity")
 w:=fmt.Errorf("<%w>",cause)
 other:=errors.New("identity")
 fmt.Println(w.Error(), errors.Is(w,cause), errors.Is(w,other), errors.Unwrap(w)==cause)
}
GO
(cd "$w/plain"; go run -p 1 .) | cmp - <(printf '<identity> true false true\n')
translate "$c" "$w/plain" "$w/plain-rust"
for profile in debug release; do
 opts=(); [[ "$profile" != release ]] || opts=(--release)
 (cd "$w/plain-rust"; env -i PATH="$w/tools" HOME="$w/native-home" TMPDIR="$w/tmp" CARGO_BUILD_JOBS=1 \
  CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" run \
  --quiet --offline --locked "${opts[@]}") | cmp - <(printf '<identity> true false true\n')
done
sed -i 's/WrappedError { text, cause }/WrappedError { text, cause: None }/' "$w/repeat/src/go_error.rs"
native "$w/repeat" release >"$w/mutated"
if cmp -s "$w/expected" "$w/mutated"; then echo 'Dropped-cause mutant survived' >&2; exit 1; fi

probe() {
 mkdir -p "$w/$1"
 printf 'module example.org/wrap-probe\n\ngo 1.26.3\n' >"$w/$1/go.mod"
 printf 'package probe\n%s\n' "$2" >"$w/$1/probe.go"
 (cd "$w/$1"; go build -p 1 .)
}
probe multiple 'import "fmt"; func W(x,y error)error{return fmt.Errorf("%w %w",x,y)}'
refuse "$c" "$w/multiple" bad-multiple 'requires exactly one bare %w and a builtin error operand'
probe nonerror 'import "fmt"; func W(x int)error{return fmt.Errorf("%w",x)}'
refuse "$c" "$w/nonerror" bad-nonerror 'requires exactly one bare %w and a builtin error operand'
probe otherfunc 'import "fmt"; func W(x error)string{return fmt.Sprintf("%w",x)}'
refuse "$c" "$w/otherfunc" bad-otherfunc 'unsupported format verb'
probe indexed 'import "fmt"; func W(x error)error{return fmt.Errorf("%[1]w",x)}'
refuse "$c" "$w/indexed" bad-indexed 'unsupported format verb'
probe customis 'import("errors";"fmt")
type Tag int64; func(t Tag)Error()string{return "tag"}; func(t Tag)Is(target error)bool{return true}
func W(target error)bool{return errors.Is(fmt.Errorf("%w",error(Tag(3))),target)}'
refuse "$c" "$w/customis" bad-customis 'do not lower custom error Is methods'
probe customunwrap 'import("errors";"fmt")
type Tag int64; func(t Tag)Error()string{return "tag"}; func(t Tag)Unwrap()error{return errors.New("parent")}
func W()error{return errors.Unwrap(fmt.Errorf("%w",error(Tag(3))))}'
refuse "$c" "$w/customunwrap" bad-customunwrap 'do not lower custom error Unwrap methods'
probe parsed 'import("errors";"strconv");func W(s string)error{_,err:=strconv.ParseUint(s,16,16);return errors.Unwrap(err)}'
refuse "$c" "$w/parsed" bad-parsed 'legacy ParseUint or fixture ReadFile adapter which elides Go error causes'
probe capacity 'import "fmt";func W(s string,e error)(error,int){b:=[]byte(s);b[0]=3;return fmt.Errorf("%w",e),cap(b)}'
refuse "$c" "$w/capacity" bad-capacity 'dynamic string-to-byte conversion may expose unmodeled slice capacity'
probe dead 'import "fmt";func dead(e error)bool{return false&&fmt.Errorf("%w",e)!=nil}
func touch(b []byte)int{b[0]=9;return 4}
func Run(d int,b []byte){_=10/d+touch(b)}'
mkdir -p "$w/dead/cmd/proof"
cat >"$w/dead/cmd/proof/main.go" <<'GO'
package main
import ("fmt"; p "example.org/wrap-probe")
func main(){ a:=[]byte{0}; defer func(){ if recover()!=nil { fmt.Println(a[0]) } }(); p.Run(0,a) }
GO
(cd "$w/dead"; go run -p 1 ./cmd/proof) | cmp - <(printf '9\n')
refuse "$c" "$w/dead" bad-dead 'wrapped error graph mixes calls with potentially trapping operands'

probe escaped 'import "fmt";func W()error{return fmt.Errorf("literal %%w")}'
translate "$c" "$w/escaped" "$w/escaped-rust"
[[ ! -e "$w/escaped-rust/src/go_error.rs" ]]
if [[ -n "$before" ]]; then
 translate "$before" "$w/escaped" "$w/escaped-before"
 diff -rq "$w/escaped-before" "$w/escaped-rust"
fi
echo 'PASS: 70 exact raw-message/identity/Is/Unwrap records, 50,000-linked shared chain on a bounded native stack, no-tag wrapping, Go-free debug/release, 9 atomic refusals and dropped-cause mutation detection.'
