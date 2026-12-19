#!/usr/bin/env bash
set -euo pipefail
mode=${1:-full}
[[ $# -le 1 && ( $mode == full || $mode == --go-only ) ]] || exit 2
d=$(cd "$(dirname "$0")/../.." && pwd); w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS= GOMAXPROCS=1
export CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR
[[ $(go env GOVERSION GOOS GOARCH) == $'go1.26.3\nlinux\namd64' ]]
compiler=${EXTERNAL_TEST_BYTES_COMPILER:-"$w/gopher"}
if [[ -z ${EXTERNAL_TEST_BYTES_COMPILER:-} ]];then
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -trimpath -o "$compiler" .)
fi
mkdir -p "$w"/{go/check,tools,home/tmp}
printf 'module example.org/external-fixture\ngo 1.26.0\n' >"$w/go/go.mod"
cat >"$w/go/check/core.go" <<'GO'
package check
func Check(data []byte) uint32 {
 tail := data[:]
 var total uint32
 for _, v := range tail { total += uint32(v) }
 return total
}
func CheckSpare(data []byte) uint32 {return Check(data[:cap(data)])}
func Write(data []byte) {alias := data[:];alias[0]=42}
func Retain(data []byte) []byte {return data[1:]}
func RetainNamed(data []byte) (r []byte) {alias := data[:]; r = alias; return}
func RetainNamedPair(data []byte) (n int, r []byte) {n, r = len(data), data[1:]; return}
func CopyNamed(data []byte) (r []byte) {
 r = make([]byte,len(data))
 copy(r,data)
 return
}
GO
python3 - "$w/go/check/core_test.go" <<'PY'
from pathlib import Path
import sys
lens=[0,1,7,8,9,15,16,17,23,24,25,31,32,33,63,64,65,95,96,97,127,255,511,512,513,4095,4096,4097]
s='package check_test\nimport ("fmt";"testing";"example.org/external-fixture/check")\ntype row struct{s string}\n'
for j,n in enumerate(lens):
    s+=f'var rows{j}=[]row{{{{"first"}},{{"'+('a'*(n-1)+'\\xff' if n else '')+'"}}\n'
    s+=f'var fixture{j}=[]byte(rows{j}[len(rows{j})-1].s)\n'
s+='func TestLenCap(t *testing.T){\n'
for j,_ in enumerate(lens):
    f=f'fixture{j}';s+=f' total{j}:=check.CheckSpare({f});fmt.Println("RG_ROW",len({f}),cap({f}),{f}==nil,total{j})\n'
s+='}\n'
s+='func TestIndependentCopy(t *testing.T){\n'
s+=' r:=check.CopyNamed(fixture27); if len(r)!=len(fixture27){t.Fatal("copy length")}\n'
s+=' if r[0]!=fixture27[0]{t.Fatal("copy contents")};r[0]=42\n'
s+=' if fixture27[0]!=97{t.Fatal("copy aliases fixture")}\n'
s+='}\n'
s+='func Benchmark_Check(b *testing.B){for i:=0;i<b.N;i++{if check.Check(fixture28[i%4:])==0 {b.Fatal("lost payload")}}}\n'
s=s.replace("fixture28","fixture27")
Path(sys.argv[1]).write_text(s)
PY
go_test(){ (cd "$w/go";go test -p 1 -buildvcs=false -count=1 -gcflags=all=-d=variablemakethreshold=0 "$@" ./check); }
translate() {
 "$compiler" translate --source "$w/go" --package ./check --tests include --bench-replay 7 --postprocess none "$@"
}
profile=go1.26.3-linux-amd64-v1-heap
go_test -v -run '^Test(LenCap|IndependentCopy)$' >"$w/native-go"
grep -Fq -- '--- PASS: TestIndependentCopy' "$w/native-go"
grep -oE 'RG_ROW [0-9]+ [0-9]+ (true|false) [0-9]+' "$w/native-go" >"$w/go.ledger"
test "$(wc -l <"$w/go.ledger")" = 28
grep -Fxq 'RG_ROW 9 16 false 1031' "$w/go.ledger"
grep -Fxq 'RG_ROW 4097 4864 false 397567' "$w/go.ledger"
go_test -run '^$' -bench '^Benchmark_Check$' -benchtime=7x >"$w/go-bench"
awk '/^Benchmark_Check/{print $2}' "$w/go-bench" | cmp - <(printf '7\n')
translate --append-profile "$profile" --out "$w/rust"
translate --append-profile "$profile" --out "$w/repeat"
diff -rq "$w/rust" "$w/repeat"
test -e "$w/rust/go2rust-projected-test-bytes.json"
if [[ $mode == full ]]; then
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc;do ln -s "$sys/$x" "$w/tools/$x";done
for x in cc gcc as ar ld;do ln -s "$(command -v "$x")" "$w/tools/$x";done
! PATH="$w/tools" command -v go
native() { (cd "$w/rust";env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" \
 CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@"); }
for m in debug release;do
 flags=(); [[ $m != release ]] || flags+=(--release)
 native test --offline --locked --lib "${flags[@]}" -- --nocapture >"$w/native-$m"
 grep -oE 'RG_ROW [0-9]+ [0-9]+ (true|false) [0-9]+' "$w/native-$m" | cmp - "$w/go.ledger"
 grep -Fq '2 passed; 0 failed; 1 ignored' "$w/native-$m"
 native test --offline --locked --lib "${flags[@]}" -- --ignored >"$w/bench-$m"
 grep -Fq '1 passed; 0 failed; 0 ignored' "$w/bench-$m"
done
fi
cp "$w/go/check/core_test.go" "$w/clean.go"
for bad in write retain retain-named retain-named-pair address;do
 cp "$w/clean.go" "$w/go/check/core_test.go"
 case $bad in
  write) echo 'func TestBad(t *testing.T){check.Write(fixture27)}' ;;
  retain) echo 'func TestBad(t *testing.T){r:=check.Retain(fixture27);r[0]=3}' ;;
  retain-named) echo 'func TestBad(t *testing.T){r:=check.RetainNamed(fixture27);r[0]=3;if fixture27[0]!=3{t.Fatal("expected retained alias")}}' ;;
  retain-named-pair) echo 'func TestBad(t *testing.T){n,r:=check.RetainNamedPair(fixture27);r[0]=3;if n!=len(fixture27)||fixture27[1]!=3{t.Fatal("expected retained pair alias")}}' ;;
  address) echo 'func TestBad(t *testing.T){p:=&fixture27[0];_ = p}' ;;
 esac >>"$w/go/check/core_test.go"
 if [[ $bad == retain-named* ]]; then
  go_test -v -run '^TestBad$' >"$w/$bad-go"
  grep -Fq -- '--- PASS: TestBad' "$w/$bad-go"
  if [[ -n ${EXTERNAL_TEST_BYTES_PRIOR:-} ]]; then
   "$EXTERNAL_TEST_BYTES_PRIOR" translate --source "$w/go" --package ./check --tests include --bench-replay 7 \
     --postprocess none --append-profile "$profile" --out "$w/prior-$bad"
   test -f "$w/prior-$bad/go2rust-projected-test-bytes.json"
   printf 'Prior compiler admitted %s (native Go confirmed alias)\n' "$bad"
  fi
 else
  go_test -run '^$' >/dev/null
 fi
 if translate --append-profile "$profile" --out "$w/$bad" >"$w/$bad.log" 2>&1;then exit 1;fi
 if [[ $bad == address ]]; then
  grep -Eq 'projected test fixture bytes must be read-only and cannot escape|unsupported unary' "$w/$bad.log"
 else
  grep -Fq 'projected test fixture bytes must be read-only and cannot escape' "$w/$bad.log"
 fi
 test ! -e "$w/$bad"
 if [[ $bad == retain-named* ]]; then printf 'Fixed compiler rejected %s without publishing\n' "$bad"; fi
done
cp "$w/clean.go" "$w/go/check/core_test.go"
if translate --out "$w/noprofile" >"$w/noprofile.log" 2>&1;then exit 1;fi
grep -Fq 'projected byte fixture requires the pinned Go heap profile' "$w/noprofile.log"
test ! -e "$w/noprofile"
if [[ $mode == full ]]; then
 echo 'PASS: 28 exact escaped test-byte lengths/capacities in Go-free Rust debug/release and a fresh named-result copy; fixture aliases, including bare/tuple named-result escapes, reject atomically'
else
 echo 'PASS (Go/translation only): 28 native Go fixture rows, deterministic Rust emission, fresh named-result copy and both named-result escape refusals'
fi
