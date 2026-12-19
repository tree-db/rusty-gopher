#!/usr/bin/env bash
# Usage: [MONGO_COMPILER=/path/to/compiler] ./verify-mongo-decimal128.sh [before]
# Optionally override the archived inputs via MONGO_SOURCE/MONGO_ORACLES.
set -euo pipefail
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
old=${1:-}; if [[ -n $old ]]; then old=$(realpath -e -- "$old"); fi
src=$(realpath -e -- "${MONGO_SOURCE:-$d/upstream/mongo-decimal128-v2.6.0}")
o=$(realpath -e -- "${MONGO_ORACLES:-$d/oracle/mongo-decimal128}")
sys=$(rustc --print sysroot)/bin
test "$("$sys/rustc" --version | awk '{print $2}')" = '1.93.1'
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir "$w"/{tools,home,native,tmp,targets,results}
export HOME="$w/home" TMPDIR="$w/tmp" XDG_CONFIG_HOME="$w/home/config"
export GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOSUMDB=off GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1
unset GOCOMPILEDEBUG GODEBUG CARGO_TARGET_DIR
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
if PATH="$w/tools" command -v go >/dev/null; then echo 'Go unexpectedly in native tool path' >&2; exit 1; fi
bin=${MONGO_COMPILER:-"$w/gopher"}
if [[ -z ${MONGO_COMPILER:-} ]]; then
 (cd "$d"; GOGC=25 GOMEMLIMIT=550MiB go build -p 1 -buildvcs=false -trimpath -gcflags=example.invalid/go2rust/...=-l -o "$bin" .)
fi
bin=$(realpath -e -- "$bin")
(cd "$src"; sha256sum -c "$o/pins.sha256"; while read -r blob path;do test "$(git hash-object "$path")" = "$blob";done <"$o/pins.git")
translate() {
 local c=$1 from=$2 selector=$3 name=$4
 "$c" translate --source "$from" --package "$selector" --tests omit --postprocess none --out "$w/$name"
}
refuse() {
 local b=$1 from=$2 selector=$3 name=$4 detail=$5 rc=0
 translate "$b" "$from" "$selector" "$name" >"$w/results/$name.log" 2>&1 || rc=$?
 if [[ $rc != 2 || -e "$w/$name" || -L "$w/$name" ]] || ! grep -Fq -- "$detail" "$w/results/$name.log"; then
  cat "$w/results/$name.log" >&2; echo "expected $name atomic refusal, got $rc" >&2; exit 1
 fi
 cat "$w/results/$name.log"
}
native() {
 local dir=$1; shift
 (cd "$w/$dir"; env -i PATH="$w/tools" HOME="$w/native" TMPDIR="$w/tmp" CARGO_HOME="$w/native/cargo" \
    CARGO_TARGET_DIR="$w/targets/$dir" CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 \
    RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@")
}
run_native() { env -i PATH="$w/tools" HOME="$w/native" "$@"; }
leaf=./internal/decimal128
if [[ -n $old ]]; then
 refuse "$old" "$src" "$leaf" before 'separate a map, pointer or slice read from sibling calls'
 grep -Fq '"path":"internal/decimal128/decimal128.go","line":111,"column":10' "$w/results/before.log"
fi
(cd "$src"; go test -p 1 -count=1 -buildvcs=false "$leaf") | tee "$w/results/original-test-status.log"
grep -Fq '[no test files]' "$w/results/original-test-status.log"
translate "$bin" "$src" "$leaf" decimal
translate "$bin" "$src" "$leaf" repeated
diff -rq "$w/decimal" "$w/repeated"
if [[ -d "$d/generated/mongo-decimal128-v2.6.0" ]]; then
 diff -rq "$w/decimal" "$d/generated/mongo-decimal128-v2.6.0"
fi
python3 -I - "$src" "$w/decimal" <<'PY'
import hashlib,json,sys
from pathlib import Path
src, d = map(Path,sys.argv[1:])
manifest = json.loads((d/"go2rust-manifest.json").read_text())
(f,) = manifest["files"]
assert f["go"] == "internal/decimal128/decimal128.go" and f["role"] == "production"
assert f["rust"] == "src/ported/internal/decimal128/decimal128.rs"
assert hashlib.sha256((src/f["go"]).read_bytes()).hexdigest() == f["sha256"]
assert (d/f["rust"]).read_text().count("format_i64_decimal(") == 2
assert not list(d.rglob("*.go"))
assert not (d/"go2rust-formatint.json").exists()
assert json.loads((d/"go2rust-itoa.json").read_bytes()) == {
    "stdlib": "strconv.Itoa", "argument": "int (amd64)", "encoding": "ASCII decimal"
}
PY
if [[ -n ${MONGO_ARCHIVE_OUT:-} ]]; then
 test ! -e "$MONGO_ARCHIVE_OUT"
 cp -a "$w/decimal" "$MONGO_ARCHIVE_OUT"
fi

mkdir -p "$w/go-source" "$w/decimal/examples"
cp -a "$src/." "$w/go-source/"
mkdir "$w/go-source/oracle"
cp "$o/oracle.go.in" "$w/go-source/oracle/main.go"
(cd "$w/go-source"; go build -p 1 -buildvcs=false -trimpath -o "$w/go-oracle" ./oracle)
module=$(sed -n 's|^.*groups/\(p_[a-f0-9]*\)/mod.rs.*$|\1|p' "$w/decimal/src/lib.rs")
test -n "$module"
sed "s/__MODULE__/$module/g" "$o/oracle.rs.in" >"$w/decimal/examples/oracle.rs"
python3 -I "$o/cases.py" "$w/tapes" | tee "$w/results/counts.json"
for split in nominal heldout; do
 "$w/go-oracle" <"$w/tapes/$split.cases" >"$w/results/$split.go"
done
python3 -I - "$w/results/nominal.go" "$w/tapes/anchors.want" <<'PY'
from pathlib import Path
import sys
def rows(p):
    return dict((h+b" "+l, s) for line in Path(p).read_bytes().splitlines()
                for h,l,s in (line.split(b" ",2),))
go,want=map(rows, sys.argv[1:])
assert len(want)==12 and all(go[k]==s for k,s in want.items())
PY

prepare() {
 mkdir "$w/$1"
 printf 'module example.invalid/%s\n\ngo 1.26.0\n' "$1" >"$w/$1/go.mod"
 printf 'package main\nimport ( "fmt"; it "strconv" )\n' >"$w/$1/main.go"
}
prepare control
cat >>"$w/control/main.go" <<'GO'
func combine(b []byte, x int)string { return string(b[1:])+":"+it.Itoa((x)) }
func main(){
 n := -923
 fmt.Println(combine([]byte{9,'x',0,255},n))
 fmt.Println(it.Itoa(-9223372036854775808))
 fmt.Println(it.Itoa(9223372036854775807))
 fmt.Println(it.FormatInt(-9,10))
}
GO
(cd "$w/control"; go run -p 1 -buildvcs=false .) >"$w/results/control.go"
printf 'x\x00\xff:-923\n-9223372036854775808\n9223372036854775807\n-9\n' | cmp - "$w/results/control.go"
translate "$bin" "$w/control" . control-native
grep -Fq '"stdlib": "strconv.FormatInt"' "$w/control-native/go2rust-formatint.json"
grep -Fq '"stdlib": "strconv.Itoa"' "$w/control-native/go2rust-itoa.json"
test "$(grep -c '^pub(crate) fn format_i64_decimal(' "$w/control-native/src/go_string.rs")" = 1
for profile in debug release; do
 opts=(); [[ $profile != release ]] || opts=(--release)
 native decimal build --offline --locked --quiet --example oracle "${opts[@]}"
 for split in nominal heldout; do
  run_native "$w/targets/decimal/$profile/examples/oracle" <"$w/tapes/$split.cases" >"$w/results/$split.$profile"
  cmp "$w/results/$split.go" "$w/results/$split.$profile"
 done
 native control-native build --offline --locked --quiet "${opts[@]}"
 run_native "$w/targets/control-native/$profile/go2rust-output" >"$w/results/control.$profile"
 cmp "$w/results/control.go" "$w/results/control.$profile"
done

for key in effect slot indexed global hidden capacity; do
 prepare "$key"
 case "$key" in
 effect)
  body='func mark()int{fmt.Println("seen");return 7};func main(){fmt.Println(it.Itoa(mark()))}'
  detail='strconv.Itoa requires a checked int constant or a non-addressed local int'
  ;;
 slot)
  body='func main(){x:=1;q:=&x;*q=7;fmt.Println(it.Itoa(x))}'
  detail='strconv.Itoa requires a checked int constant or a non-addressed local int'
  ;;
 indexed)
  body='func main(){s:=[]int{7};fmt.Println(it.Itoa(s[0]))}'
  detail='strconv.Itoa requires a checked int constant or a non-addressed local int'
  ;;
 global)
  body='var x int=7;func main(){fmt.Println(it.Itoa(x))}'
  detail='strconv.Itoa requires a checked int constant or a non-addressed local int'
  ;;
 hidden)
  sed -i 's/; it "strconv" //' "$w/$key/main.go"
  body='func main(){var d int;fmt.Println(1/d+reached())}'
  printf 'package main\nimport ("fmt"; std "strconv")\nfunc reached()int{fmt.Println("called");n:=2;return len(std.Itoa(n))}\n' >"$w/$key/zz_reached.go"
  detail='strconv.Itoa graph mixes calls with potentially trapping operands'
  ;;
 capacity)
  body='func size(s string)int{a:=[]byte(s);a[0]=100;return cap(a)};func main(){i:=2;fmt.Println(it.Itoa(i),size("abc"))}'
  detail='dynamic string-to-byte conversion may expose unmodeled slice capacity in a graph using strconv.Itoa decimal formatting'
  ;;
 esac
 printf '%s\n' "$body" >>"$w/$key/main.go"
 (cd "$w/$key"; go build -p 1 -buildvcs=false -trimpath -o "$w/go-canary" .)
 case "$key" in
 hidden)
  if "$w/go-canary" >"$w/results/hidden.out" 2>"$w/results/hidden.err"; then exit 1; fi
  printf 'called\n' | cmp - "$w/results/hidden.out"
  grep -Fq 'integer divide by zero' "$w/results/hidden.err"
  ;;
 capacity) printf '2 32\n' | cmp - <("$w/go-canary");;
 effect) printf 'seen\n7\n' | cmp - <("$w/go-canary");;
 esac
 refuse "$bin" "$w/$key" . "$key-refusal" "$detail"
done
(cd "$w/results"; wc -l nominal.go heldout.go; sha256sum nominal.go heldout.go)
echo 'PASS: unchanged MongoDB Decimal128 leaf, complete Go-free debug/release parity, signed integer buffer sharing, and six atomic order/domain/capacity refusals'
