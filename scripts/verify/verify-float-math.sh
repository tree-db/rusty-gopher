#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR
mkdir -p "$w/go/probe" "$w/tools" "$w/home/tmp"
printf 'module example.org/float-lib\ngo 1.26.0\n' >"$w/go/go.mod"
cp "$d/oracle/float_math/core.go.in" "$w/go/probe/core.go"
cp "$d/oracle/float_math/native.go.in" "$w/go/main.go"
compiler=${FLOAT_MATH_COMPILER:-"$w/gopher"}
if [[ -z ${FLOAT_MATH_COMPILER:-} ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -gcflags=example.invalid/go2rust/...=-l -o "$compiler" .)
fi
"$compiler" translate --source "$w/go" --package ./probe --tests omit --postprocess none --out "$w/rust"
python3 - "$w/cases" <<'PY'
from pathlib import Path
import itertools,random,sys
edges=[0, 1, 0x000fffffffffffff, 0x0010000000000000, 0x3fefffffffffffff,
       0x3ff0000000000000, 0x7fefffffffffffff, 0x7ff0000000000000,
       0x7ff0000000000011, 0x7ff800000000abad, 0x8000000000000000, 0x8000000000000001,
       0xbff0000000000000, 0xfff0000000000000, 0xfff8000000000001]
# Binary-exact halfway cases for precision 0, 6, 7, and 32, including -0.
import struct
edges += [int.from_bytes(struct.pack(">d", x),"big") for x in [0.5,-0.5, 1.5,2.5, -1.5,-2.5,64.5,0.0078125,0.00390625]]
rng=random.Random(12412)
pairs=list(itertools.product(edges, repeat=2))+[(rng.getrandbits(64),rng.getrandbits(64)) for _ in range(4096)]
signs=[0,1,-1,7,-19,-(1<<63),(1<<63)-1]
Path(sys.argv[1]).write_text("".join(f"{a:016x} {b:016x} {signs[i%len(signs)]}\n" for i,(a,b) in enumerate(pairs)))
PY
(cd "$w/go"; go run -p 1 -buildvcs=false . < "$w/cases") > "$w/expected"
test "$(wc -l <"$w/expected")" -eq 4672
test "$(grep -c ' 12$' "$w/expected")" -eq 4672
mod=$(sed -n 's/^.*pub mod \(p_[a-f0-9]*\);$/\1/p' "$w/rust/src/lib.rs")
test -n "$mod"
mkdir "$w/rust/src/bin"
sed "s/PACKAGE/$mod/" "$d/oracle/float_math/native.rs" >"$w/rust/src/bin/check.rs"
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
! PATH="$w/tools" command -v go
native(){
 (cd "$w/rust"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" \
 CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings \
 "$w/tools/cargo" run --offline --locked --quiet --bin check "$@")
}
native < "$w/cases" >"$w/debug"
native --release < "$w/cases" >"$w/release"
cmp "$w/expected" "$w/debug"
cmp "$w/expected" "$w/release"
python3 - "$w/rust/src/ported/probe/core.rs" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
old='if _g_l == f64::INFINITY || _g_r == f64::INFINITY { f64::INFINITY }'
assert s.count(old)==2
p.write_text(s.replace(old,old.replace('{ f64::INFINITY }', '{ f64::NAN }'),1))
PY
native <"$w/cases" >"$w/mutant"
if cmp -s "$w/expected" "$w/mutant"; then echo "missed deliberate infinity precedence fault"; exit 1; fi
mkdir "$w/go/denied"
printf 'package denied\nimport "fmt"\nfunc F(x float64)string {return fmt.Sprintf("%%.*f", 7, x)}\n' >"$w/go/denied/format.go"
(cd "$w/go"; go test -p 1 -buildvcs=false ./denied) >"$w/negative.go"
if "$compiler" translate --source "$w/go" --package ./denied --tests omit --postprocess none --out "$w/denied" >"$w/negative.rs" 2>&1; then exit 1; fi
grep -Fq 'fixed binary64 format requires %f or a literal precision %.Nf' "$w/negative.rs"
test ! -e "$w/denied"
echo 'PASS: 4,672 Go/Rust math and exact fixed decimal records/profile, normalized NaN bits only, ordered callbacks, infinity mutant and dynamic-precision refusal'
