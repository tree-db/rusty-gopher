#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
mkdir -p "$w/go/core" "$w/tools" "$w/home/tmp"
printf 'module example.org/checksum-probe\ngo 1.26.0\n' >"$w/go/go.mod"
cp "$d/oracle/checksum-ieee/core.go.in" "$w/go/core/core.go"
cp "$d/oracle/checksum-ieee/native.go.in" "$w/go/main.go"
python3 - "$w/cases" <<'PY'
from pathlib import Path
from random import Random
import sys
r=Random(437928)
rows=["- 0 0 0 0","~ 0 0 0 0","313233343536373839 0 9 0 65"]
lengths=[1,2,3,7,8,15,16,31,32,63,64,65,127,128,129,255,256,257,511,512,513,1023,1024,1025,2047,2048,4095,4096]
for z in range(1024):
    n=lengths[z%len(lengths)] if z%3==0 else r.randrange(1,512)
    data=bytes(r.randrange(256) for _ in range(n))
    lo=r.randrange(n+1)
    hi=r.randrange(lo,n+1)
    if z%2 and lo<hi:
        idx=r.randrange(lo,hi)
    else:
        idx=r.randrange(n)
    rows.append(f"{data.hex()} {lo} {hi} {idx} {(data[idx]+r.randrange(1,256))%256}")
Path(sys.argv[1]).write_text("\n".join(rows)+"\n")
PY
(cd "$w/go"; go run -p 1 -buildvcs=false . <"$w/cases") >"$w/expected"
test "$(wc -l <"$w/expected")" -eq 1027
test "$(sed -n '3p' "$w/expected" | cut -d ' ' -f 1)" = cbf43926
compiler=${CRC_COMPILER:-"$w/gopher"}
if [[ -z ${CRC_COMPILER:-} ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -gcflags=example.invalid/go2rust/...=-l -o "$compiler" .)
fi
"$compiler" translate --source "$w/go" --package ./core --tests omit --postprocess none --out "$w/rust"
grep -Fq 'hash/crc32.ChecksumIEEE' "$w/rust/go2rust-stdlib-adapters.json"
mod=$(sed -n 's/^.*pub mod \(p_[a-f0-9]*\);$/\1/p' "$w/rust/src/lib.rs")
test -n "$mod"
mkdir "$w/rust/src/bin"
sed "s/PACKAGE/$mod/" "$d/oracle/checksum-ieee/native.rs" >"$w/rust/src/bin/check.rs"
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
! PATH="$w/tools" command -v go
native() {
 (cd "$w/rust"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" \
 CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings \
 "$w/tools/cargo" run --offline --locked --quiet --bin check "$@")
}
for mode in debug release; do
 args=(); [[ "$mode" != release ]] || args+=(--release)
 native "${args[@]}" <"$w/cases" >"$w/actual"
 cmp "$w/expected" "$w/actual"
done
# A correctly implemented but incorrect polynomial must fail the IEEE witness.
sed -i 's/0xedb8_8320/0x82f6_3b78/' "$w/rust/src/go_std.rs"
native <"$w/cases" >"$w/mutant"
if cmp -s "$w/expected" "$w/mutant"; then exit 1; fi
test "$(sed -n '3p' "$w/mutant" | cut -d ' ' -f 1)" != cbf43926
echo 'PASS: exact ChecksumIEEE for nil/empty, slice windows and post-alias writes, 1,027 rows per Rust profile, wrong polynomial detected'
