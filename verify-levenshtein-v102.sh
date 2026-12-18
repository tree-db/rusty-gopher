#!/usr/bin/env bash
# Usage: [LEVEN_COMPILER=/path] ./verify-levenshtein-v102.sh [pre-feature-compiler]
set -euo pipefail
d=$(cd -- "$(dirname -- "$0")" && pwd -P)
# A normal rustup proxy resolves its default toolchain in the caller's HOME
# when RUSTUP_HOME is unset. Pin the real binaries before isolating it.
sys=$(rustc --print sysroot)/bin
test "$("$sys/rustc" --version | awk '{print $2}')" = '1.93.1'
for tool in cargo rustc rustdoc; do test -x "$sys/$tool"; done
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
old=${1:-}; if [[ -n "$old" ]]; then old=$(realpath -e -- "$old"); fi
mkdir -p "$w"/{go-home,native-home,tools,tmp,results,targets,negative}
export HOME="$w/go-home" XDG_CONFIG_HOME="$w/go-home/config" TMPDIR="$w/tmp"
export GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1
unset GOCOMPILEDEBUG GODEBUG CARGO_TARGET_DIR
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
go telemetry off
cmd=${LEVEN_COMPILER:-"$w/gopher"}
if [[ -z ${LEVEN_COMPILER:-} ]]; then
 (cd "$d"; GOGC=25 GOMEMLIMIT=550MiB go build -p 1 -buildvcs=false -trimpath -gcflags=example.invalid/go2rust=-l -o "$cmd" .)
fi
cmd=$(realpath -e -- "$cmd")
src="$d/upstream/levenshtein-v102"; oracle="$d/oracle/levenshtein"
(cd "$src"; sha256sum -c SHA256SUMS; while read -r blob f; do test "$(git hash-object "$f")" = "$blob"; done <GIT-BLOBS)
(cd "$src"; go test -p 1 -count=1 -buildvcs=false -v . >"$w/results/original-go.txt")
for n in TestSanity TestUnicode; do grep -Fq -- "--- PASS: $n " "$w/results/original-go.txt"; done

translate() {
 local compiler=$1 root=$2 mode=$3 out=$4
 shift 4
 "$compiler" translate --source "$root" --package . --tests "$mode" --postprocess none --out "$out" "$@"
}
refuse() {
 local compiler=$1 root=$2 mode=$3 label=$4 expected=$5 rc=0
 translate "$compiler" "$root" "$mode" "$w/$label" >"$w/results/$label.log" 2>&1 || rc=$?
 if [[ $rc != 2 || -e "$w/$label" || -L "$w/$label" ]] ||
    ! grep -Fq "$expected" "$w/results/$label.log"; then
  cat "$w/results/$label.log" >&2
  echo "Expected atomic refusal for $label, exit $rc" >&2
  exit 1
 fi
}
if [[ -n "$old" ]]; then
 refuse "$old" "$src" unit-examples old 'separate a map, pointer or slice read from sibling calls into separate statements'
 grep -Fq '"path":"levenshtein.go","line":61,"column":15' "$w/results/old.log"
fi
translate "$cmd" "$src" unit-examples "$w/native"
translate "$cmd" "$src" unit-examples "$w/again"
translate "$cmd" "$src" unit-examples "$w/audited" --stdlib-calls
diff -rq "$w/native" "$w/again"
diff -rq "$w/native" "$d/generated/levenshtein-v102"
diff -rq -x go2rust-stdlib-call-sites.json "$w/native" "$w/audited"
python3 -I - "$src" "$w/native" "$w/audited" <<'PY'
from pathlib import Path
import hashlib,json,sys
src,r,a=map(Path,sys.argv[1:])
manifest=json.loads((r/"go2rust-manifest.json").read_text())
expected={"levenshtein.go":"production","levenshtein_test.go":"test"}
assert {x["go"]:x["role"] for x in manifest["files"]}==expected
for leaf in manifest["files"]:
    assert leaf["sha256"]==hashlib.sha256((src/leaf["go"]).read_bytes()).hexdigest()
    assert leaf["rust"]=="src/ported/"+leaf["go"][:-3]+".rs"
    assert (r/leaf["rust"]).is_file()
selected=json.loads((r/"go2rust-test-selection.json").read_text())
assert {x["name"]:x["selected"] for x in selected["roots"]}=={"TestSanity":True,"TestUnicode":True,"BenchmarkSimple":False}
ledger=json.loads((a/"go2rust-stdlib-call-sites.json").read_text())
assert {(x["line"],x["symbol"]) for x in ledger["sites"]}=={(17,"unicode/utf8.RuneCountInString"),(21,"unicode/utf8.RuneCountInString")}
assert len(ledger["sites"])==2
assert (r/"src/ported/levenshtein.rs").read_text().count("crate::go_string::local_runes_from_string(")==2
assert not list(r.rglob("*.go"))
PY

mkdir -p "$w/gomod/cmd/oracle" "$w/native/examples"
cp -R "$src/." "$w/gomod/"
cp "$oracle/driver.go.in" "$w/gomod/cmd/oracle/main.go"
(cd "$w/gomod"; go build -p 1 -buildvcs=false -trimpath -o "$w/go-oracle" ./cmd/oracle)
module=$(sed -n 's|^.*groups/\(p_[a-f0-9]*\)/mod.rs.*$|\1|p' "$w/native/src/lib.rs")
test -n "$module"
sed "s/MODULE/$module/" "$oracle/driver.rs.in" >"$w/native/examples/oracle.rs"
for split in nominal heldout; do
 python3 -I "$oracle/cases.py" "$split" >"$w/results/$split.cases"
 "$w/go-oracle" <"$w/results/$split.cases" >"$w/results/$split.go"
done
python3 -I "$oracle/independent.py" "$w/results"
control="$d/fixtures/local-runes"
(cd "$control"; go build -p 1 -buildvcs=false -trimpath -o "$w/go-control" .)
"$w/go-control" >"$w/results/control.go"
translate "$cmd" "$control" omit "$w/control"

# A counted scalar invocation's own checked arguments do not require the
# new sibling exception. Ordinary still-supported division and invocation
# in a later expression must not get a counted-graph restriction.
mkdir "$w/counted-standalone-source"
cat >"$w/counted-standalone-source/go.mod" <<'EOF'
module example.invalid/counted-standalone

go 1.26.0
EOF
cat >"$w/counted-standalone-source/main.go" <<'EOF'
package main
import "fmt"
func less(a,b int)int { if a<b{return a}; return b }
func ordinary(j int)int { return j+1 }
func calc(n int) {
    x:=make([]int,n+1)
    for j:=1;j<=n;j++ {
        x[j]=2*j
        fmt.Println(less(x[j],10))
        d:=j
        fmt.Println(12/d+ordinary(j))
    }
}
func main(){calc(3)}
EOF
(cd "$w/counted-standalone-source"; go build -p 1 -buildvcs=false -trimpath -o "$w/go-standalone" .)
"$w/go-standalone" >"$w/results/counted-standalone.go"
printf '2\n14\n4\n9\n6\n8\n' | cmp - "$w/results/counted-standalone.go"
translate "$cmd" "$w/counted-standalone-source" omit "$w/counted-standalone"
if [[ -n "$old" ]]; then
 translate "$old" "$w/counted-standalone-source" omit "$w/old-counted-standalone"
 diff -rq "$w/old-counted-standalone" "$w/counted-standalone"
fi

for tool in cargo rustc rustdoc; do ln -s "$sys/$tool" "$w/tools/$tool"; done
for tool in cc gcc as ar ld; do ln -s "$(command -v "$tool")" "$w/tools/$tool"; done
if PATH="$w/tools" command -v go >/dev/null; then echo 'unexpected Go on native PATH' >&2; exit 1; fi
cargo_native() {
 local dir=$1; shift
 local target="$w/targets/${dir##*/}"
 (cd "$dir"; env -i PATH="$w/tools" HOME="$w/native-home" TMPDIR="$w/tmp" CARGO_HOME="$w/native-home/cargo"   CARGO_TARGET_DIR="$target" CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@")
}
native_run() { env -i PATH="$w/tools" HOME="$w/native-home" "$@"; }
for profile in debug release; do
 args=(); [[ "$profile" != release ]] || args=(--release)
 cargo_native "$w/native" test --offline --locked --lib "${args[@]}" >"$w/results/tests-$profile.log" 2>&1 ||
  { cat "$w/results/tests-$profile.log"; exit 1; }
 grep -Fq '::g_TestSanity ... ok' "$w/results/tests-$profile.log"
 grep -Fq '::g_TestUnicode ... ok' "$w/results/tests-$profile.log"
 grep -Fq '2 passed; 0 failed' "$w/results/tests-$profile.log"
 cargo_native "$w/native" build --offline --locked "${args[@]}" --example oracle >"$w/results/native-$profile.log" 2>&1 ||
  { cat "$w/results/native-$profile.log"; exit 1; }
 cargo_native "$w/control" build --offline --locked "${args[@]}" >"$w/results/control-$profile.log" 2>&1 ||
  { cat "$w/results/control-$profile.log"; exit 1; }
 cargo_native "$w/counted-standalone" build --offline --locked "${args[@]}" >"$w/results/counted-standalone-$profile.log" 2>&1 ||
  { cat "$w/results/counted-standalone-$profile.log"; exit 1; }
 for split in nominal heldout; do
  native_run "$w/targets/native/$profile/examples/oracle" <"$w/results/$split.cases" >"$w/results/$split.$profile"
  cmp "$w/results/$split.go" "$w/results/$split.$profile"
 done
 native_run "$w/targets/control/$profile/go2rust-output" >"$w/results/control.$profile"
 cmp "$w/results/control.go" "$w/results/control.$profile"
 native_run "$w/targets/counted-standalone/$profile/go2rust-output" >"$w/results/counted-standalone.$profile"
 cmp "$w/results/counted-standalone.go" "$w/results/counted-standalone.$profile"
done

# Confirm the real distance corpus sees a wrong malformed-rune advance.
cp -R "$w/native/." "$w/mutant/"
python3 -I - "$w/mutant/src/go_string.rs" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]); s=p.read_text()
correct="}else{(0xfffd,1)}"
assert s.count(correct)==1
p.write_text(s.replace(correct,"}else{(0xfffd,b.len().min(2))}"))
PY
cargo_native "$w/mutant" build --offline --locked --example oracle >"$w/results/mutant.log" 2>&1 ||
  { cat "$w/results/mutant.log"; exit 1; }
printf 'ffff 61\n' >"$w/results/mutant.cases"
"$w/go-oracle" <"$w/results/mutant.cases" >"$w/results/mutant.go"
native_run "$w/targets/mutant/debug/examples/oracle" <"$w/results/mutant.cases" >"$w/results/mutant.rust"
printf '2 2\n' | cmp - "$w/results/mutant.go"
printf '1 1\n' | cmp - "$w/results/mutant.rust"

for label in rune-cap rune-alias-cap rune-append rune-escape rune-reslice rune-write rune-call wrong-index changed-bound changed-header changed-induction effectful-counted hidden-counted hidden-runes; do
 srcdir="$w/negative/$label"; mkdir -p "$srcdir"
 printf 'module example.invalid/%s\n\ngo 1.26.0\n' "$label" >"$srcdir/go.mod"
 printf 'package main\nimport "fmt"\n' >"$srcdir/main.go"
 detail='string to []rune requires local contents-only uses'
 case "$label" in
 rune-cap) printf 'func main(){ a:=[]rune("x"); fmt.Println(cap(a)) }\n' >>"$srcdir/main.go";;
 rune-alias-cap) printf 'func main(){ a:=[]rune("x"); b:=a; fmt.Println(cap(b)) }\n' >>"$srcdir/main.go";;
 rune-append) printf 'func main(){ a:=[]rune("x"); a=append(a,120);fmt.Println(len(a)) }\n' >>"$srcdir/main.go";;
 rune-escape) printf 'func returned() []rune { a:=[]rune("x"); return a }\nfunc main(){fmt.Println(len(returned()))}\n' >>"$srcdir/main.go";;
 rune-reslice) printf 'func main(){ a:=[]rune("x");fmt.Println(len(a[:0])) }\n' >>"$srcdir/main.go";;
 rune-write) printf 'func main(){ a:=[]rune("x");a[0]=120;fmt.Println(len(a)) }\n' >>"$srcdir/main.go";;
 rune-call) printf 'func measure(a []rune)int{return len(a)}\nfunc main(){a:=[]rune("x");fmt.Println(measure(a))}\n' >>"$srcdir/main.go";;
 hidden-runes)
  printf 'func main(){var d int;fmt.Println(1/d+reached())}\n' >>"$srcdir/main.go"
  printf 'package main\nimport "fmt"\nfunc reached()int{fmt.Println("called");a:=[]rune("ok");return len(a)}\n' >"$srcdir/zz_reached.go"
  detail='local string-to-rune graph mixes calls with potentially trapping operands'
  ;;
 *)
  detail='separate a map, pointer or slice read from sibling calls into separate statements'
  printf 'func less(a,b int)int{if a<b{return a};return b}\n' >>"$srcdir/main.go"
  case "$label" in
   wrong-index) printf 'func calc(n int)int{x:=make([]int,n+1);s:=0;for j:=1;j<=n;j++{s=less(less(x[j+1]+1,s+1),x[j]+1)};return s}\n' >>"$srcdir/main.go";;
   changed-bound) printf 'func calc(n int)int{x:=make([]int,n+1);n++;s:=0;for j:=1;j<=n;j++{s=less(less(x[j-1]+1,s+1),x[j]+1)};return s}\n' >>"$srcdir/main.go";;
   changed-header) printf 'func calc(n int)int{x:=make([]int,n+1);x=make([]int,n);s:=0;for j:=1;j<=n;j++{s=less(less(x[j-1]+1,s+1),x[j]+1)};return s}\n' >>"$srcdir/main.go";;
   changed-induction) printf 'func calc(n int)int{x:=make([]int,n+1);s:=0;for j:=1;j<=n;j++{j++;s=less(less(x[j-1]+1,s+1),x[j]+1)};return s}\n' >>"$srcdir/main.go";;
   effectful-counted)
    printf 'func mark(i int)int{fmt.Println("touched");return i}\nfunc calc(n int)int{x:=make([]int,n+1);s:=0;for j:=1;j<=n;j++{s=less(less(x[j-1]+1,mark(s)),x[j]+1)};return s}\n' >>"$srcdir/main.go"
    ;;
   hidden-counted)
    printf 'func main(){var d int;fmt.Println(1/d+reached(2))}\n' >>"$srcdir/main.go"
    printf 'package main\nimport "fmt"\nfunc reached(n int)int{fmt.Println("called");x:=make([]int,n+1);s:=0;for j:=1;j<=n;j++{s=less(less(x[j-1]+1,s+1),x[j]+1)};return s}\n' >"$srcdir/zz_reached.go"
    detail='counted int slice read graph mixes calls with potentially trapping operands'
    ;;
  esac
  if [[ "$label" != hidden-counted ]]; then printf 'func main(){fmt.Println(calc(2))}\n' >>"$srcdir/main.go"; fi
  ;;
 esac
 (cd "$srcdir"; go build -p 1 -buildvcs=false -trimpath -o "$w/go-negative" .)
 case "$label" in
  hidden-*)
   if "$w/go-negative" >"$w/results/$label.stdout" 2>"$w/results/$label.stderr"; then exit 1; fi
   printf 'called\n' | cmp - "$w/results/$label.stdout"
   grep -Fq 'integer divide by zero' "$w/results/$label.stderr"
   ;;
 esac
 refuse "$cmd" "$srcdir" omit "$label" "$detail"
done
(cd "$w/results"; sha256sum -c "$oracle/reference.sha256")
(cd "$w/results"; sha256sum nominal.go heldout.go control.go mutant.go)
echo 'PASS: 2 untouched original Go/native tests, 68,368 exact API pairs per Rust profile, independent raw-rune oracle, local alias/counted controls and legacy standalone behavior, 14 Go-valid atomic refusals and malformed-advance mutant'
