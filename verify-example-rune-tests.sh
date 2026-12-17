#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")" && pwd); w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR
[[ $(go env GOVERSION GOOS GOARCH) == $'go1.26.3\nlinux\namd64' ]]
mkdir -p "$w"/{go,tools,home/tmp}
go_profile=-gcflags=all=-d=variablemakethreshold=0
compiler=${EXAMPLE_RUNE_COMPILER:-$w/compiler}
if [[ -z ${EXAMPLE_RUNE_COMPILER:-} ]];then
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -trimpath -o "$compiler" .)
fi
printf 'module example.org/original-style-test\ngo 1.26.0\n' >"$w/go/go.mod"
cat >"$w/go/core.go" <<'GO'
package runeexamples
import "fmt"
func Printer() {fmt.Println("direct helper")}
func Empty() {}
func Documentation() {}
GO
cat >"$w/go/core_test.go" <<'GO'
package runeexamples
import ("fmt"; "testing")
func ExamplePrinter(){
 fmt.Printf("%s", "\u3000\t")
 Printer()
 fmt.Printf("%x|%x|%x|%%\u0085",[]rune{'A',-31,-2147483648},[]byte{0,255},int32(-255))
 // Output:
 // direct helper
 // [41 -1f -80000000]|00ff|-ff|%
}
func ExampleEmpty(){
 fmt.Printf("%s", "\u1680 ")
 // Output:
}
func ExampleDocumentation(){ Documentation() }
var cases=[]struct{ original string; expected [][]rune }{
 {original:"raw", expected:[][]rune{{-1,'A'},{'\u0300'}}},
 {original:"empty",expected:[][]rune{}},
}
func TestComplete(t *testing.T) {
 for i,item:=range cases {
  if i==0 {
   if item.original!="raw" || len(item.expected)!=2 || cap(item.expected[0])!=2 || item.expected[0][0]!=-1 {
    t.Fatalf("bad rune case %x", item.expected[0])
   }
  } else {
   if item.original!="empty" || len(item.expected)!=0 {t.Fatal("bad empty row")}
  }
 }
}
func TestAppend(t *testing.T) {
 var rows [][]rune
 r:=[]rune{1,2}
 for i:=0;i<128;i++ {
  rows=append(rows,r)
  fmt.Println("ROW", len(rows), cap(rows))
 }
 dst:=make([][]rune,2,8)
 dst[0],dst[1]=[]rune{8},[]rune{9}
 out:=append(dst[:1],dst[:2]...)
 out[2][0]=17
 fmt.Println("ROW",len(out),cap(out),dst[0][0],dst[1][0],out[2][0])
 rows[0][0]=15
 fmt.Println("ROW",len(rows),cap(rows),r[0],rows[127][0])
}
GO
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
! PATH="$w/tools" command -v go
native() { (cd "$w/$1"; shift; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" \
 CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@"); }
translate() {
 "$compiler" translate --source "$w/go" --package . --tests include --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$w/$1"
}
(cd "$w/go";go test -p 1 -buildvcs=false "$go_profile" -v -count=1 .) >"$w/go-out"
test "$(grep -c '^--- PASS:' "$w/go-out")" = 4
grep -oE 'ROW [0-9 ]+' "$w/go-out" >"$w/expected"
test "$(wc -l <"$w/expected")" = 130
translate rust; translate repeat
diff -rq "$w/rust" "$w/repeat"
for opt in debug release; do
 flags=();if [[ "$opt" == release ]];then flags+=(--release);fi
 native rust test --offline --locked --lib "${flags[@]}" -- --nocapture --test-threads=1 >"$w/$opt.log" 2>&1
 grep -Fq '4 passed; 0 failed' "$w/$opt.log"
 grep -oE 'ROW [0-9 ]+' "$w/$opt.log" >"$w/$opt-rows"
 cmp "$w/expected" "$w/$opt-rows"
 native rust test --offline --locked --lib "${flags[@]}" -- --list >"$w/$opt-names"
 grep -Fq 'g_ExamplePrinter: test' "$w/$opt-names"
 grep -Fq 'g_ExampleEmpty: test' "$w/$opt-names"
 ! grep -Fq 'g_ExampleDocumentation: test' "$w/$opt-names"
done
# Ordinary native library builds do not include the stdout recorder.
native rust build --offline --locked --lib
cp "$w/go/core_test.go" "$w/clean.go"
# Changing only the checked comment must fail an actual running Example.
sed -i 's/|00ff|-ff|%$/|00ff|-fe|%/' "$w/go/core_test.go"
grep -Fq '|00ff|-fe|%' "$w/go/core_test.go"
if (cd "$w/go"; go test -p 1 -count=1 -run '^ExamplePrinter$' .) >"$w/bad-go" 2>&1; then exit 1; fi
grep -Fq 'FAIL: ExamplePrinter' "$w/bad-go"
translate wrong
if native wrong test --offline --locked --lib g_ExamplePrinter >"$w/wrong-log" 2>&1;then exit 1;fi
grep -Fq 'Go Example stdout differs' "$w/wrong-log"
cp "$w/clean.go" "$w/go/core_test.go"
# Watch actual Go diagnostic formatting for nil and signed rune slices.
cat >>"$w/go/core_test.go" <<'GO'
func TestDiagnostic(t *testing.T) {
 var absent []rune
 t.Fatalf("RG_RUNE_HEX %x | %x | %x!", absent,[]rune{-13,-2147483648,65},rune(-10))
}
GO
if (cd "$w/go"; go test -p 1 -count=1 -run '^TestDiagnostic$' .) >"$w/hex-go" 2>&1;then exit 1;fi
translate diagnostics
if native diagnostics test --offline --locked --lib g_TestDiagnostic -- --nocapture >"$w/hex-rust" 2>&1;then exit 1;fi
grep -o 'RG_RUNE_HEX [^!]*!' "$w/hex-go" >"$w/hex-expected"
grep -o 'RG_RUNE_HEX [^!]*!' "$w/hex-rust" >"$w/hex-actual"
cmp "$w/hex-expected" "$w/hex-actual"
grep -Fxq 'RG_RUNE_HEX [] | [-d -80000000 41] | -a!' "$w/hex-actual"
refuse() {
 name=$1; expected=$2
 (cd "$w/go";go test -p 1 -count=1 -run '^$' .) >/dev/null
 if translate "$name" >"$w/$name.log" 2>&1;then exit 1;fi
 test ! -e "$w/$name"
 grep -Fq "$expected" "$w/$name.log" || { cat "$w/$name.log";exit 1; }
}
cp "$w/clean.go" "$w/go/core_test.go"
printf '\nfunc TestEscape(t *testing.T){for _, row:=range cases {alias:=row.expected[0];alias[0]=3}}\n' >>"$w/go/core_test.go"
refuse escape 'nested rune test row permits only value reads'
cp "$w/clean.go" "$w/go/core_test.go"
printf '\nfunc TestWrite(t *testing.T){for _, row:=range cases {row.expected[0][0]++}}\n' >>"$w/go/core_test.go"
refuse write 'nested rune test row permits only value reads'
cp "$w/clean.go" "$w/go/core_test.go"
printf '\nfunc TestDirect(t *testing.T){_ = cases[0].expected}\n' >>"$w/go/core_test.go"
refuse direct 'nested rune table may only be ranged'
cp "$w/clean.go" "$w/go/core_test.go"
printf '\nfunc TestInvoke(t *testing.T){ExamplePrinter()}\n' >>"$w/go/core_test.go"
refuse invoke 'runnable Example must not be invoked as an ordinary function'
cp "$w/clean.go" "$w/go/core_test.go"
sed -i 's@// Output:$@// Unordered output:@' "$w/go/core_test.go"
refuse unordered 'only ordered same-package Example roots'
printf '%s\n' 'PASS Example and rune test rows: ordered/empty stdout, expected-output mutation, signed rune hex; 130 Go/Rust append/header and capacity rows/profile; unsupported captures, calls and mutations refuse'
