#!/usr/bin/env bash
set -euo pipefail
(( $# <= 2 )) || { echo "usage: $0 [candidate] [baseline]" >&2; exit 2; }
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
sys="$(rustc --print sysroot)/bin"
[[ $("$sys/rustc" --version | awk '{print $2}') == 1.93.1 ]]
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w"/{home,tools,tmp}
export HOME="$w/home" TMPDIR="$w/tmp" GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1
unset GOCOMPILEDEBUG GODEBUG CARGO_TARGET_DIR
[[ $(go version | awk '{print $3,$4}') == 'go1.26.3 linux/amd64' ]]
c=${1:-"$w/compiler"}
if (( $# == 0 )); then (cd "$d"; go build -p 1 -buildvcs=false -o "$c" .); fi
c=$(realpath -e "$c")
gr=$(go env GOROOT)
f="$d/fixtures/pointer-zero-tail"
heap=go1.26.3-linux-amd64-v1-heap
stock=(--source "$gr/src" --package ./internal/coverage/slicewriter --stock-stdlib --tests unit-examples)
lower() { "$1" translate --postprocess none --append-profile "$heap" "${@:2}"; }
refuse() {
 local bin=$1 name=$2 want=$3 rc=0; shift 3
 lower "$bin" "$@" --out "$w/$name" >"$w/$name.log" 2>&1 || rc=$?
 if [[ "$rc" != 2 || -e "$w/$name" || -L "$w/$name" ]] || ! grep -Fq "$want" "$w/$name.log"; then
  cat "$w/$name.log" >&2; exit 1
 fi
}
if [[ -n "${2:-}" ]]; then
 refuse "$(realpath -e "$2")" old-stock 'pointer-backed store mixes calls with potentially trapping operands' "${stock[@]}"
fi
(cd "$gr/src"; sha256sum -c <<'SHA'
cbbb7afa787408e79ede968a9501fb22ebcba49a1dbe95d8dbfc1abc8e37b324  internal/coverage/slicewriter/slicewriter.go
9160b52453edd6c8ec00c33193928511d0ac6994a28d40191fc1f414610c2811  internal/coverage/slicewriter/slw_test.go
SHA
go test -count=1 -p 1 -v -gcflags=all=-d=variablemakethreshold=0 internal/coverage/slicewriter
) >"$w/stock-go"
grep -Fq -- '--- PASS: TestSliceWriter (' "$w/stock-go"
lower "$c" "${stock[@]}" --out "$w/stock"
lower "$c" "${stock[@]}" --out "$w/stock-repeat"
diff -rq "$w/stock" "$w/stock-repeat"
lower "$c" --source "$f" --package . --tests omit --out "$w/fixture"
(cd "$f"; go run -p 1 -gcflags=all=-d=variablemakethreshold=0 ./cmd/oracle) >"$w/go"
(cd "$f"; go run -p 1 '-gcflags=all=-l -d=variablemakethreshold=0' ./cmd/oracle) >"$w/go-noinline"
cmp "$w/go" "$w/go-noinline"
python3 -I - "$w" "$d" "$gr" <<'PY'
import hashlib,json,sys
from pathlib import Path
w,d,gr=map(Path,sys.argv[1:])
files=json.loads((w/'stock/go2rust-manifest.json').read_text())['files']
go_paths=['internal/coverage/slicewriter/slicewriter.go','internal/coverage/slicewriter/slw_test.go']
assert [row['go'] for row in files]==go_paths
for row in files:
    name=row['go']
    assert row['sha256']==hashlib.sha256((gr/'src'/name).read_bytes()).hexdigest()
    assert row['rust']=='src/ported/'+name.removesuffix('.go')+'.rs'
assert not list((w/'stock').rglob('*.go'))
go=(w/'go').read_text().splitlines()
assert len(go)==55 and go[:3]==['nil']*3
assert '3 2 ok false 2 2 0200 0102000405060708' in go
assert '2 2 ok false 2 8 0200 0102030405060708' in go
assert '1 ok true 0 0 ' in go
assert 'unsigned live 1125899906842624 grow 2 2 0507' in go
assert 'unsigned live 18446744073709551615 len 2 2 0507' in go
assert 'signed live 281474976710656 grow 2 2 0507' in go
assert 'signed nil -9223372036854775808 nil' in go
pkg='p_'+hashlib.sha256(b'example.org/pointer-zero-tail').hexdigest()[:16]
ex=w/'fixture/examples';ex.mkdir()
ex.joinpath('oracle.rs').write_text((d/'oracle/pointer-zero-tail/driver.rs.in').read_text().replace('PKG',pkg))
# An erroneous zero byte must be caught at the real writer's original test.
path=w/'stock-repeat/src/ported/internal/coverage/slicewriter/slicewriter.rs'
src=path.read_text()
needle='.append_zero_tail('
assert src.count(needle)==1
path.write_text(src.replace(needle,'.append_zero_tail(0*'))
PY
for name in cargo rustc rustdoc; do ln -s "$sys/$name" "$w/tools/$name"; done
for name in cc gcc as ar ld; do ln -s "$(realpath -- "$(command -v "$name")")" "$w/tools/$name"; done
! PATH="$w/tools" command -v go
native() {
 local root=$1; shift
 (cd "$root"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/tmp" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@")
}
for mode in debug release; do
 flags=(); if [[ $mode == release ]]; then flags+=(--release); fi
 native "$w/stock" test --locked --offline "${flags[@]}" >"$w/$mode.log" 2>&1
 grep -Eq '::g_TestSliceWriter \.\.\. ok$' "$w/$mode.log"
 native "$w/fixture" run --locked --offline --quiet "${flags[@]}" --example oracle >"$w/$mode"
 cmp "$w/go" "$w/$mode"
done
if native "$w/stock-repeat" test --locked --offline --release >"$w/mutant.log" 2>&1; then
 echo "zero length mutant survived" >&2; exit 1
fi
grep -Eq '::g_TestSliceWriter \.\.\. FAILED$' "$w/mutant.log"

for name in wrong-field call-tail capacity sibling; do
 mkdir "$w/$name"; cp "$f/go.mod" "$w/$name"; cp "$f/buffer.go" "$w/$name"
 expected='pointer byte zero extension graph mixes calls with potentially trapping operands'
 case $name in
 wrong-field) cat >>"$w/$name/buffer.go" <<'GO'
func Other(a,b *Buffer,n int) { a.store=append(b.store,make([]byte,n)...) }
GO
 ;;
 call-tail) cat >>"$w/$name/buffer.go" <<'GO'
func touch(trace []int) int { trace[0]=9; return 1 }
func Other(a *Buffer,trace []int) { a.store=append(a.store,make([]byte,touch(trace))...) }
GO
 expected='separate a map, pointer or slice read from sibling calls'
 ;;
 capacity) cat >>"$w/$name/buffer.go" <<'GO'
func Capacity(s string) int { b:=[]byte(s); b[0]=3;return cap(b) }
GO
 expected='unmodeled slice capacity in a graph using pointer byte zero extension'
 ;;
 sibling) cat >>"$w/$name/buffer.go" <<'GO'
func touch(trace []int) int { trace[0]=9; return 1 }
func Other(d int,trace []int) int { return 10/d+touch(trace) }
GO
 expected='pointer byte zero extension graph mixes calls with potentially trapping operands'
 ;;
 esac
 (cd "$w/$name"; go build -p 1 .)
 refuse "$c" "bad-$name" "$expected" --source "$w/$name" --package . --tests omit
done
echo 'PASS: unmodified stock writer production + original unit root, 55 paired native alias/capacity/trap rows (including signed and unsigned oversized growth), original test catches zero-tail mutant, four atomic scope refusals.'
