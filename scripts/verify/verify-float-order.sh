#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
mkdir -p "$w/go/core" "$w/tools" "$w/home/tmp"
printf 'module example.org/float-order\ngo 1.26.0\n' >"$w/go/go.mod"
cp "$d/oracle/float_math/order_core.go.in" "$w/go/core/core.go"
cp "$d/oracle/float_math/order_native.go.in" "$w/go/main.go"
for divisor in 0 1; do
 (cd "$w/go"; go run -p 1 -buildvcs=false . "$divisor") >"$w/go-$divisor"
done
grep -Fxq 'Min trap 1' "$w/go-0"
grep -Fxq 'Max trap 2' "$w/go-0"
grep -Fxq 'Abs trap 3' "$w/go-0"
grep -Fxq 'Inf trap 6' "$w/go-0"
grep -Fxq 'Floor trap 5' "$w/go-0"
grep -Fxq 'Required trap 0' "$w/go-0"
grep -Fxq 'Staged trap 0' "$w/go-0"
grep -Fxq 'Pair 4012000000000000 789' "$w/go-0"
grep -Fxq 'Divide 7ff0000000000000 4' "$w/go-0"
grep -Fxq 'DivideAfter fff0000000000000 6' "$w/go-0"
grep -Fxq 'DivideNaN nan 9' "$w/go-0"
grep -Fxq 'DivideIndex trap 4' "$w/go-0"
grep -Fxq 'Divide 4012000000000000 4' "$w/go-1"
grep -Fxq 'DivideAfter bfe0000000000000 6' "$w/go-1"
grep -Fxq 'DivideNaN 0000000000000000 9' "$w/go-1"
python3 - "$w/go" <<'PY'
from pathlib import Path
import re,sys
root=Path(sys.argv[1])
s=(root/"core/core.go").read_text()
chunks=re.split(r"(?m)^func ",s)
body={x[:x.index("(")]: "func "+x for x in chunks[1:]}
preamble=chunks[0]+body["effect"]+body["effectInt"]+body["pass"]
shapes={"Min":"MinTrap","Max":"MaxTrap","Abs":"AbsTrap","Inf":"InfTrap","Floor":"FloorTrap"}
for name,method in shapes.items():
    q=root/"denied"/name.lower()
    q.mkdir(parents=True)
    (q/"value.go").write_text(preamble+body[method])
q=root/"denied/divide-index"
q.mkdir()
(q/"value.go").write_text(preamble+body["DivideIndexTrap"])
q=root/"accept"
q.mkdir()
(q/"value.go").write_text(preamble+"".join(body[x] for x in ("Pair","Required","Staged","Divide","DivideAfter","DivideNaN")))
PY
compiler=${FLOAT_ORDER_COMPILER:-"$w/gopher"}
if [[ -z ${FLOAT_ORDER_COMPILER:-} ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -gcflags=example.invalid/go2rust/...=-l -o "$compiler" .)
fi
for name in Min Max Abs Inf Floor; do
 pkg=$(printf '%s' "$name" | tr '[:upper:]' '[:lower:]')
 if "$compiler" translate --source "$w/go" --package "./denied/$pkg" --tests omit --postprocess none --out "$w/denied-$pkg" >"$w/denied-$pkg.json" 2>&1; then
   echo "unguarded math.$name" >&2
   exit 1
 fi
 grep -Fq "math.$name arguments mix calls with potentially trapping operands" "$w/denied-$pkg.json"
 test ! -e "$w/denied-$pkg"
done
if "$compiler" translate --source "$w/go" --package ./denied/divide-index --tests omit --postprocess none --out "$w/denied-divide-index" >"$w/denied-divide-index.json" 2>&1; then
 echo "binary64 exemption skipped a nested integer/index trap" >&2; exit 1
fi
grep -Fq 'math.Min arguments mix calls with potentially trapping operands' "$w/denied-divide-index.json"
test ! -e "$w/denied-divide-index"
if [[ -n ${FLOAT_ORDER_OLD_COMPILER:-} ]]; then
 if "$FLOAT_ORDER_OLD_COMPILER" translate --source "$w/go" --package ./accept --tests omit --postprocess none --out "$w/old" >"$w/old.json" 2>&1; then
  echo "old translator did not reproduce the false binary64 rejection" >&2; exit 1
 fi
 grep -Fq 'math.Max arguments mix calls with potentially trapping operands' "$w/old.json"
 test ! -e "$w/old"
 echo 'Confirmed old translator refused nontrapping binary64 division'
fi
"$compiler" translate --source "$w/go" --package ./accept --tests omit --postprocess none --out "$w/rust"
mod=$(sed -n 's/^.*pub mod \(p_[a-f0-9]*\);$/\1/p' "$w/rust/src/lib.rs")
test -n "$mod"
mkdir "$w/rust/src/bin"
sed -e "s/MOD/$mod/" -e '/g_MinTrap/d' -e '/g_InfTrap/d' "$d/oracle/float_math/order_native.rs" >"$w/rust/src/bin/check.rs"
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
! PATH="$w/tools" command -v go
native(){
 (cd "$w/rust"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" \
 CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@")
}
for mode in debug release; do
 opts=(); [[ "$mode" != release ]] || opts+=(--release)
 for divisor in 0 1; do
  grep -E '^(Required|Staged|Pair|Divide|DivideAfter|DivideNaN) ' "$w/go-$divisor" >"$w/expected"
  native run --offline --locked --quiet --bin check "${opts[@]}" -- "$divisor" >"$w/actual"
  cmp "$w/expected" "$w/actual"
 done
done
echo 'PASS: six actual Go trap-order witnesses refused; binary64 division, including +/-Inf and NaN with ordered side effects, matches pinned Go in both Rust profiles'
