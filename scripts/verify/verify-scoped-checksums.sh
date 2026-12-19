#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
test "$(go env GOVERSION GOOS GOARCH | paste -sd /)" = go1.26.3/linux/amd64
mkdir -p "$w/go/core" "$w/empty"
printf 'module example.org/scoped-checksums\ngo 1.26.0\n' >"$w/go/go.mod"
cp "$d/oracle/scoped-checksums/core.go.in" "$w/go/core/core.go"
cp "$d/oracle/scoped-checksums/go.go.in" "$w/go/main.go"
cat >"$w/go/core/bench_test.go" <<'GO'
package core
import (c "hash/crc32"; f "hash/fnv"; "testing")
var payload = []byte("fixed workload; no timing")
func BenchmarkCRC(b *testing.B) {
 t:=c.MakeTable(0)
 for i:=0;i<b.N;i++ { c.Checksum(payload,t) }
}
func BenchmarkFNV(b *testing.B) {
 h:=f.New32()
 for i:=0;i<b.N;i++ { _,_=h.Write(payload); h.Sum32(); h.Reset() }
}
GO
python3 - "$w/data" <<'PY'
from random import Random
from pathlib import Path
import sys
rng=Random(19169)
p=Path(sys.argv[1])
lengths=range(24)
lengths=[*lengths,31,32,33,63,64,65,127,128,255,256,257,1024,4096]
data=[]
for n in lengths:
    for off in range(8):
        for split in [0, min(255,n//2), min(255,n)]:
            for charset in [None,0,255]:
                raw=bytes(rng.randrange(256) if charset is None else charset for _ in range(off+n))
                data.append((bytes([off,split])+raw).hex())
p.write_text("\n".join(data)+"\n")
PY
(cd "$w/go"; go run -p 1 -buildvcs=false . <"$w/data") >"$w/go.out"
test "$(grep -c '^ROW ' "$w/go.out")" -eq 2664
grep -Fq 'ROW 00000000 00000000 811c9dc5 811c9dc5 811c9dc5 811c9dc5 811c9dc5 0 0 0 true' "$w/go.out"
grep -Fq 'CRC nil 1 trap' "$w/go.out"
grep -Fq 'CRC typed 1 trap' "$w/go.out"
grep -Fxq 'ORDER crc 7' "$w/go.out"
grep -Fxq 'ORDER fnv 8' "$w/go.out"
compiler=${SCOPED_HASH_COMPILER:-"$w/gopher"}
if [[ -z ${SCOPED_HASH_COMPILER:-} ]]; then
 (cd "$d"; go build -p 1 -buildvcs=false -trimpath -o "$compiler" .)
fi
translate() {
 local src=$1 dst=$2; shift 2
 "$compiler" translate --source "$w/go" --package "$src" --out "$w/$dst" --postprocess none "$@"
}
translate ./core rust --tests include --bench-replay 7 --append-profile go1.26.3-linux-amd64-v1-heap
grep -Fq 'hash/crc32.MakeTable(0) and Checksum' "$w/rust/go2rust-stdlib-adapters.json"
grep -Fq 'hash/fnv.New32 (scoped FNV-1 Write, Sum32, Reset)' "$w/rust/go2rust-stdlib-adapters.json"
grep -Fq '"iterations": 7' "$w/rust/go2rust-benchmark-replay.json"
module=$(sed -n 's/^.*pub mod \(p_[a-f0-9]*\);$/\1/p' "$w/rust/src/lib.rs")
mkdir "$w/rust/src/bin"
sed "s/SCOPE/$module/" "$d/oracle/scoped-checksums/native.rs" >"$w/rust/src/bin/check.rs"
native() {
 local profile=$1 flags=()
 if [[ "$profile" == release ]]; then flags+=(--release); fi
 local target="$w/target"
 RUSTFLAGS=-Awarnings cargo build --offline --locked --quiet --manifest-path "$w/rust/Cargo.toml" --target-dir "$target" "${flags[@]}" --bin check
 (cd "$w/empty"; env -i PATH="$w/empty" "$target/$profile/check" <"$w/data")
}
for p in debug release; do
 native "$p" >"$w/rust.out"
 cmp "$w/go.out" "$w/rust.out"
 args=(); if [[ "$p" == release ]]; then args+=(--release); fi
 RUSTFLAGS=-Awarnings cargo test --offline --locked --quiet --manifest-path "$w/rust/Cargo.toml" --target-dir "$w/target" "${args[@]}" --lib -- --ignored >"$w/benches.out"
 grep -Fq '2 passed; 0 failed; 0 ignored; 0 measured' "$w/benches.out"
done
sed -i 's/h = h.wrapping_mul(16_777_619) \^ u32::from(b);/h = (h ^ u32::from(b)).wrapping_mul(16_777_619);/' "$w/rust/src/go_std.rs"
native debug >"$w/mutant.out"
if cmp -s "$w/go.out" "$w/mutant.out"; then exit 1; fi
deny() {
 local case=$1 why=$2 snippet=$3
 mkdir -p "$w/go/$case"
 printf 'package core\nimport (c "hash/crc32"; f "hash/fnv")\nfunc anchors(){c.Checksum(nil,nil);h:=f.New32();h.Reset()}\n%s\n' "$snippet" >"$w/go/$case/input.go"
 (cd "$w/go"; go test -p 1 "./$case") >/dev/null
 if translate "./$case" "fail-$case" --tests omit >"$w/error" 2>&1; then echo "unexpected translation of $case" >&2; exit 1; fi
 grep -Fq "$why" "$w/error" || { cat "$w/error"; exit 1; }
 test ! -e "$w/fail-$case"
}
deny nonzero 'CRC MakeTable requires constant zero' 'func Bad(p []byte) uint32 {t:=c.MakeTable(1);return c.Checksum(p,t)}'
deny polymorphic 'CRC Checksum requires exact MakeTable(0)' 'func Bad(p []byte) uint32 {return c.Checksum(p,c.IEEETable)}'
deny tuple 'CRC Checksum requires two positional operands' 'func Bad()uint32{return c.Checksum(pair())};func pair()([]byte,*c.Table){return nil,nil}'
deny alias 'scoped checksum bindings cannot escape' 'func Bad(p []byte)uint32{h:=f.New32(); g:=h;_,_=g.Write(p);return h.Sum32()}'
deny rebound 'scoped checksum bindings cannot escape' 'func Bad()uint32{h:=f.New32();h=f.New32();return h.Sum32()}'
deny capture 'scoped checksum bindings cannot escape' 'func Bad()uint32{h:=f.New32();g:=func()uint32{return h.Sum32()};return g()}'
deny broad-method 'scoped checksum bindings cannot escape' 'func Bad()[]byte{h:=f.New32();return h.Sum(nil)}'
deny table-escape 'scoped checksum bindings cannot escape' 'func Bad(){t:=c.MakeTable(0);t[0]=11;c.Checksum(nil,t)}'
deny crc-order 'scoped checksum sibling expressions mix calls with potentially trapping operands' \
 'func mark(t []byte)[]byte{t[0]=7;return []byte{1}};func Bad(d int,t []byte)(int,uint32){return 1/d,c.Checksum(mark(t),c.MakeTable(0))}'
deny fnv-order 'scoped checksum sibling expressions mix calls with potentially trapping operands' \
 'func mark(t []byte)[]byte{t[0]=8;return []byte{1}};func count(n int,e error)int{return n};func Bad(d int,t []byte)(int,int){h:=f.New32();return 1/d,count(h.Write(mark(t)))}'
cat >"$w/go/main.go" <<'GO'
package main
import ("fmt"; c "example.org/scoped-checksums/crc-order"; f "example.org/scoped-checksums/fnv-order")
func probe(label string, run func([]byte)) {
 trace:=[]byte{0}
 defer func() {if recover()!=nil {fmt.Println(label,trace[0])}}()
 run(trace)
}
func main(){
 probe("crc",func(t []byte){c.Bad(0,t)})
 probe("fnv",func(t []byte){f.Bad(0,t)})
}
GO
(cd "$w/go"; go run -p 1 -buildvcs=false .) >"$w/unstaged"
cmp <(printf 'crc 7\nfnv 8\n') "$w/unstaged"
echo 'PASS: 2,664 exact CRC/FNV corpus rows per Rust profile, nil tables and FNV nil/count/error/reset checks, both fixed-count workloads, FNV-1a mutant caught, and ten typed scope/order refusals'
