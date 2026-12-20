#!/usr/bin/env bash
# Usage: [JUMP_COMPILER=/path/to/compiler] ./verify-go-jump-casts.sh [before-compiler]
set -euo pipefail
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
old=${1:-}; if [[ -n $old ]]; then old=$(realpath -e -- "$old"); fi
sys=$(rustc --print sysroot)/bin
test "$("$sys/rustc" --version | awk '{print $2}')" = '1.93.1'
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir "$w"/{tools,home,native,tmp,targets,results}
export HOME="$w/home" TMPDIR="$w/tmp" XDG_CONFIG_HOME="$w/home/config"
export GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1
unset GOCOMPILEDEBUG GODEBUG CARGO_TARGET_DIR
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
if PATH="$w/tools" command -v go >/dev/null; then echo 'Go unexpectedly in native tool path' >&2; exit 1; fi
bin=${JUMP_COMPILER:-"$w/gopher"}
if [[ -z ${JUMP_COMPILER:-} ]]; then
 (cd "$d"; GOGC=25 GOMEMLIMIT=550MiB go build -p 1 -buildvcs=false -trimpath -gcflags=example.invalid/go2rust/...=-l -o "$bin" .)
fi
bin=$(realpath -e -- "$bin")
src="$d/upstream/go-jump-ba001c3"
o="$d/oracle/go-jump-casts"
(cd "$src"; sha256sum -c SHA256SUMS; while read -r blob path;do test "$(git hash-object "$path")" = "$blob";done <GIT-BLOBS)

translate() {
 local c=$1 go=$2 mode=$3 out=$4
 "$c" translate --source "$go" --package . --tests "$mode" --postprocess none --out "$w/$out"
}
refuse() {
 local b=$1 go=$2 mode=$3 out=$4 text=$5 rc=0
 translate "$b" "$go" "$mode" "$out" >"$w/results/$out.log" 2>&1 || rc=$?
 if [[ $rc != 2 || -e "$w/$out" || -L "$w/$out" ]] || ! grep -Fq -- "$text" "$w/results/$out.log"; then
  cat "$w/results/$out.log" >&2; echo "expected $out atomic refusal, got $rc" >&2; exit 1
 fi
 cat "$w/results/$out.log"
}
cargo_native() {
 local dir=$1; shift
 (cd "$w/$dir"; env -i PATH="$w/tools" HOME="$w/native" TMPDIR="$w/tmp" CARGO_HOME="$w/native/cargo" \
  CARGO_TARGET_DIR="$w/targets/$dir" CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 \
  RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@")
}
run_native() { env -i PATH="$w/tools" HOME="$w/native" "$@"; }
if [[ -n $old ]]; then
 for mode in omit unit-examples; do
  refuse "$old" "$src" "$mode" "before-$mode" 'unsupported conversion'
  grep -Fq '"path":"jump.go","line":19,"column":7' "$w/results/before-$mode.log"
 done
fi
(cd "$src"; go test -p 1 -count=1 -buildvcs=false -v .) >"$w/results/go-originals.log"
for n in TestHash TestGolden; do grep -Fq -- "--- PASS: $n " "$w/results/go-originals.log"; done
translate "$bin" "$src" omit jump-prod
translate "$bin" "$src" omit jump-repeat
translate "$bin" "$src" unit-examples jump-tests
diff -rq "$w/jump-prod" "$w/jump-repeat"
cmp "$w/jump-prod/src/ported/jump.rs" "$w/jump-tests/src/ported/jump.rs"
if [[ -d "$d/generated/go-jump-ba001c3" ]]; then
 diff -rq "$w/jump-tests" "$d/generated/go-jump-ba001c3"
fi
python3 -I - "$src" "$w/jump-prod" "$w/jump-tests" <<'PY'
import hashlib,json,sys
from pathlib import Path
src,prod,tests=map(Path,sys.argv[1:])
for p, expected in ((prod,{"jump.go":"production"}),(tests,{"jump.go":"production","jump_test.go":"test"})):
    m=json.loads((p/"go2rust-manifest.json").read_text())
    assert {f["go"]:f["role"] for f in m["files"]}==expected
    for f in m["files"]:
        assert hashlib.sha256((src/f["go"]).read_bytes()).hexdigest()==f["sha256"]
        assert f["rust"]=="src/ported/"+f["go"][:-3]+".rs"
        assert (p/f["rust"]).is_file()
    assert not list(p.rglob("*.go"))
select=json.loads((tests/"go2rust-test-selection.json").read_text())
assert {x["name"]:x["selected"] for x in select["roots"]}=={
    "TestHash":True,"TestGolden":True,"BenchmarkJump":False
}
profile=json.loads((prod/"go2rust-float-profile.json").read_text())
assert profile["go_profile"]=="go1.26.3-linux-amd64-v1"
assert set(profile["numeric_casts"])=={"int/int64 to float64","uint/uint64 to float64","float64 to int/int64"}
assert not profile.get("test_only")
PY

mkdir -p "$w/jump-go/cmd/oracle" "$w/cast-go/cmd/oracle"
cp -a "$src/." "$w/jump-go/"
printf 'module example.invalid/castprobe\n\ngo 1.26.0\n' >"$w/cast-go/go.mod"
cp "$o/casts.go.in" "$w/cast-go/casts.go"
# Translate the original auxiliary public API only, not the Go drivers.
translate "$bin" "$w/cast-go" omit casts
cp "$o/casts-driver.go.in" "$w/cast-go/cmd/oracle/main.go"
cp "$o/jump-driver.go.in" "$w/jump-go/cmd/oracle/main.go"
for name in jump casts; do
 if [[ $name == jump ]]; then godir=jump-go; rd=jump-prod; else godir=cast-go; rd=casts; fi
 (cd "$w/$godir"; go build -p 1 -buildvcs=false -trimpath -o "$w/go-bin-$name" ./cmd/oracle)
 mkdir "$w/$rd/examples"
 module=$(sed -n 's|^.*groups/\(p_[a-f0-9]*\)/mod.rs.*$|\1|p' "$w/$rd/src/lib.rs")
 test -n "$module"
 sed "s/MODULE/$module/g" "$o/$name-driver.rs.in" >"$w/$rd/examples/oracle.rs"
done
grep -Fq '"float64 to int32"' "$w/casts/go2rust-float-profile.json"
python3 -I "$o/cases.py" "$w/results"
for name in casts jump; do
 for split in nominal heldout; do
  "$w/go-bin-$name" <"$w/results/$name-$split.cases" >"$w/results/$name-$split.go"
  if [[ $name == casts ]]; then cmp "$w/results/$name-$split.want" "$w/results/$name-$split.go"; fi
 done
done
for profile in debug release; do
 opts=(); [[ $profile != release ]] || opts=(--release)
 cargo_native jump-tests test --offline --locked --lib "${opts[@]}" >"$w/results/native-tests-$profile.log" 2>&1 ||
  { cat "$w/results/native-tests-$profile.log" >&2; exit 1; }
 for n in TestHash TestGolden; do grep -Fq "::g_$n ... ok" "$w/results/native-tests-$profile.log"; done
 grep -Fq '2 passed; 0 failed' "$w/results/native-tests-$profile.log"
 for name in jump casts; do
  if [[ $name == jump ]]; then rd=jump-prod; else rd=casts; fi
  cargo_native "$rd" build --offline --locked --quiet "${opts[@]}" --example oracle
  for split in nominal heldout; do
   run_native "$w/targets/$rd/$profile/examples/oracle" <"$w/results/$name-$split.cases" >"$w/results/$name-$split.$profile"
   cmp "$w/results/$name-$split.go" "$w/results/$name-$split.$profile"
  done
 done
done

prepare() {
 mkdir "$w/$1"
 printf 'module example.invalid/%s\n\ngo 1.26.0\n' "$1" >"$w/$1/go.mod"
 printf 'package main\nimport "fmt"\n' >"$w/$1/main.go"
}
prepare once
cat >>"$w/once/main.go" <<'GO'
func supplied() float64 {fmt.Println("called"); return -1.75}
func main(){fmt.Println(int64(supplied()))}
GO
(cd "$w/once"; go run -p 1 -buildvcs=false .) >"$w/results/once.go"
printf 'called\n-1\n' | cmp - "$w/results/once.go"
translate "$bin" "$w/once" omit once-native
for profile in debug release; do
 opts=(); [[ $profile != release ]] || opts=(--release)
 cargo_native once-native build --offline --locked --quiet "${opts[@]}"
 run_native "$w/targets/once-native/$profile/go2rust-output" >"$w/results/once.$profile"
 cmp "$w/results/once.go" "$w/results/once.$profile"
done
# A proven skipped RHS still gets Rust type checking. It must not invoke
# the operand or activate the live-cast profile. The checked len is constant.
prepare dead-cast
cat >>"$w/dead-cast/main.go" <<'GO'
const debugOff=false
const debugOn=true
func reached() float64 {fmt.Println("unexpected");return 4.75}
func shouldDebug(x float64) bool {return debugOff && int(x)>0}
func shouldContinue(x float64) bool {return debugOn || int(x)>0}
func main(){
 fmt.Println(shouldDebug(1.5),shouldContinue(-1.5))
 fmt.Println(debugOff && (int64(reached())>0), debugOn || (int32(reached())>0))
 x:=2.5
 fmt.Println(len([1]int{int(x)}))
}
GO
prepare live-cast
cat >>"$w/live-cast/main.go" <<'GO'
func reached(s string,x float64) float64 {fmt.Println(s);return x}
func main(){
 fmt.Println(true && int(reached("and",1.75))>0, false || int32(reached("or",-2.5))<0)
}
GO
for key in dead-cast live-cast; do
 (cd "$w/$key"; go run -p 1 -buildvcs=false .) >"$w/results/$key.go"
 translate "$bin" "$w/$key" omit "$key-native"
 fp="$w/$key-native/go2rust-float-profile.json"
 if [[ $key == dead-cast ]]; then
  printf 'false true\nfalse true\n1\n' | cmp - "$w/results/$key.go"
  if grep -Fq '"numeric_casts"' "$fp"; then echo 'skipped cast entered the live receipt' >&2; exit 1; fi
 else
  printf 'and\nor\ntrue true\n' | cmp - "$w/results/$key.go"
  grep -Fq '"float64 to int/int64"' "$fp"
  grep -Fq '"float64 to int32"' "$fp"
 fi
 for profile in debug release; do
  opts=(); [[ $profile != release ]] || opts=(--release)
  cargo_native "$key-native" build --offline --locked --quiet "${opts[@]}"
  run_native "$w/targets/$key-native/$profile/go2rust-output" >"$w/results/$key.$profile"
  cmp "$w/results/$key.go" "$w/results/$key.$profile"
 done
done

# Compare both activated extensions in one graph; preserve private mode's
# narrower order and byte-capacity diagnostics below.
prepare private-positive
cat >>"$w/private-positive/main.go" <<'GO'
func both(s string, v float64) (int32,string) {
 var b []byte
 b=append(b,s...)
 b=append(b,0,255)
 return int32(v),string(b)
}
func main(){n,b:=both("a\x00\xfe",-19.75);fmt.Println(n,b)}
GO
(cd "$w/private-positive"; go run -p 1 -buildvcs=false .) >"$w/results/private-positive.go"
printf '%s ' '-19' | cmp -n 4 - "$w/results/private-positive.go"
translate "$bin" "$w/private-positive" omit private-positive-native
grep -Fq '.append_private_bytes(' "$w/private-positive-native/src/ported/main.rs"
grep -Fq '"float64 to int32"' "$w/private-positive-native/go2rust-float-profile.json"
for profile in debug release; do
 opts=(); [[ $profile != release ]] || opts=(--release)
 cargo_native private-positive-native build --offline --locked --quiet "${opts[@]}"
 run_native "$w/targets/private-positive-native/$profile/go2rust-output" >"$w/results/private-positive.$profile"
 cmp "$w/results/private-positive.go" "$w/results/private-positive.$profile"
done
for key in unsigned narrow named f32 hidden capacity short-live-and short-live-or dead-unsupported private-order private-capacity; do
 prepare "$key"
 case "$key" in
 unsigned) srcbody='func main(){x:=2.5;fmt.Println(uint64(x))}'; detail='unsupported conversion';;
 narrow) srcbody='func main(){x:=2.5;fmt.Println(int8(x))}'; detail='unsupported conversion';;
 named) srcbody='type Radius float64;func main(){x:=Radius(3.5);fmt.Println(int64(x))}'; detail='unsupported conversion';;
 f32) srcbody='func main(){x:=float32(3.5);fmt.Println(int64(x))}'; detail='binary32 dynamic conversion requires exact floating-point operands';;
 hidden)
  srcbody='func main(){var d int;fmt.Println(1/d+reached())}'
  printf 'package main\nimport "fmt"\nfunc reached()int{fmt.Println("called");x:=3.5;return int(x)}\n' >"$w/$key/zz_reached.go"
  detail='numeric binary64 cast graph mixes calls with potentially trapping operands'
  ;;
 short-live-and|short-live-or)
  srcbody='func main(){var d int;fmt.Println(1/d+reached())}'
  expr='true && int(hit()) > 0'
  [[ $key != short-live-or ]] || expr='false || int(hit()) > 0'
  printf 'package main\nimport "fmt"\nfunc hit()float64{fmt.Println("called");return 3.5}\nfunc reached()int{if %s{return 1};return 0}\n' "$expr" >"$w/$key/zz_reached.go"
  detail='numeric binary64 cast graph mixes calls with potentially trapping operands'
  ;;
 dead-unsupported)
  srcbody='func main(){x:=2.5;fmt.Println(false && uint64(x)>0)}'
  detail='unsupported conversion'
  ;;
 capacity)
  srcbody='func size(s string)int{a:=[]byte(s);a[0]=100;return cap(a)};func main(){x:=2.5;fmt.Println(int64(x),size("abc"))}'
  detail='dynamic string-to-byte conversion may expose unmodeled slice capacity in a graph using stock dynamic binary64 casts'
  ;;
 private-order)
  srcbody='func main(){var d int;fmt.Println(1/d+reached())}'
  printf 'package main\nimport "fmt"\nfunc reached()int{fmt.Println("called");var b []byte;b=append(b,1);x:=3.5;return len(b)+int(x)}\n' >"$w/$key/zz_reached.go"
  detail='private byte append graph mixes calls with potentially trapping operands'
  ;;
 private-capacity)
  srcbody='func size(s string)int{a:=[]byte(s);a[0]=100;return cap(a)};func private(s string)int{var b []byte;b=append(b,s...);return len(b)};func main(){x:=2.5;fmt.Println(int64(x),private("go"),size("abc"))}'
  detail='dynamic string-to-byte conversion may expose unmodeled slice capacity in a graph using contents-only private byte append'
  ;;
 esac
 printf '%s\n' "$srcbody" >>"$w/$key/main.go"
 (cd "$w/$key"; go build -p 1 -buildvcs=false -trimpath -o "$w/canary" .)
 if [[ $key == hidden || $key == private-order || $key == short-live-and || $key == short-live-or ]]; then
  if "$w/canary" >"$w/results/hidden.out" 2>"$w/results/hidden.err"; then exit 1; fi
  printf 'called\n' | cmp - "$w/results/hidden.out"
  grep -Fq 'integer divide by zero' "$w/results/hidden.err"
 fi
 if [[ $key == capacity ]]; then printf '2 32\n' | cmp - <("$w/canary"); fi
 if [[ $key == private-capacity ]]; then printf '2 2 32\n' | cmp - <("$w/canary"); fi
 refuse "$bin" "$w/$key" omit "$key-refusal" "$detail"
done
GOCOMPILEDEBUG=converthash=y refuse "$bin" "$w/once" omit custom-float-mode 'stock dynamic integer casts require empty GOCOMPILEDEBUG'
(cd "$w/results"; wc -l casts-{nominal,heldout}.go jump-{nominal,heldout}.go; sha256sum casts-{nominal,heldout}.go jump-{nominal,heldout}.go)
echo 'PASS: whole unchanged go-jump production and two original tests, exact Go and Go-free Rust debug+release differential, independent bit-cast oracle, once-only calls, short-circuit parity, private append composition and twelve atomic refusals'
