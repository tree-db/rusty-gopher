#!/usr/bin/env bash
# Verify only the newly admitted order proof; MVCC original test replay is separate.
set -euo pipefail
c=$(realpath -e "${1:?provide exact go2rust executable}")
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
sys=$(rustc --print sysroot)/bin
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOTOOLCHAIN=local GOMAXPROCS=1
[[ $(go version | awk '{print $3,$4}') == 'go1.26.3 linux/amd64' ]]
[[ $("$sys/rustc" --version | awk '{print $2}') == 1.93.1 ]]
mkdir "$w/tools"
for n in cargo rustc rustdoc; do ln -s "$sys/$n" "$w/tools/$n"; done
for n in cc gcc as ld ar; do ln -s "$(command -v "$n")" "$w/tools/$n"; done
if PATH="$w/tools" command -v go >/dev/null; then echo 'unexpected Go on native Rust PATH' >&2; exit 1; fi
printf 'module example.invalid/wholebytearray\n\ngo 1.26.3\n' >"$w/go.mod"
profile=go1.26.3-linux-amd64-v1-heap
mk() {
 mkdir "$w/$1"
 cat >"$w/$1/p.go" <<GO
package $1
import "bytes"
var tab = [...]byte{11,22,33,44}
var empty = [0]byte{}
func Observe(b []byte) int { b[0]++; return int(b[0]) }
func Check(b []byte, n int) (int,int) { return len(b), n }
func Compare(a,b []byte) int { return bytes.Compare(a,b) }
GO
}
for n in good dynamic pointer dereference local aliaswrite cap parenthesized shadow; do mk "$n"; done
cat >>"$w/good/p.go" <<'GO'
func Run(scratch []byte) (int,int) {
 return Check(append([]byte(nil), (tab)[:]...), Observe(scratch))
}
func VerifyIndependent() bool {
 out:=append([]byte(nil),tab[:]...)
 out[1]=3
 return bytes.Compare(out,tab[:])==-1 && len(append([]byte(nil), empty[:]...))==0 && append([]byte(nil),empty[:]...)==nil
}
func StagedLocalView() byte {
 a:=[2]byte{8,9}
 b:=a[:]
 b[0]=37
 return a[0]
}
GO
cat >"$w/good/other.go" <<'GO'
package good
func OtherLeaf(tab int) int { return tab }
GO
cat >"$w/good/p_test.go" <<'GO'
package good
import "testing"
func TestFullFreshView(t *testing.T) {
 scratch:=[]byte{6}
 n,x:=Run(scratch)
 if n!=4 || x!=7 || scratch[0]!=7 || !VerifyIndependent() || StagedLocalView()!=37 || OtherLeaf(97)!=97 {t.Fatal("wrong append, alias, or callback result")}
}
GO
echo 'func Run(s []byte,n int)(int,int){return Check(append([]byte(nil),tab[:n]...),Observe(s))}' >>"$w/dynamic/p.go"
echo 'func Run(s []byte,a *[4]byte)(int,int){return Check(append([]byte(nil),a[:]...),Observe(s))}' >>"$w/pointer/p.go"
echo 'func Run(s []byte,a *[4]byte)(int,int){return Check(append([]byte(nil),(*a)[:]...),Observe(s))}' >>"$w/dereference/p.go"
echo 'func Run(s []byte)(int,int){var a=[4]byte{3};return Check(append([]byte(nil),a[:]...),Observe(s))}' >>"$w/local/p.go"
echo 'func Run(s []byte)(int,int){return Check(append(s,tab[:]...),Observe(s))}' >>"$w/aliaswrite/p.go"
for n in cap parenthesized shadow; do
 echo 'func Open(s []byte)(int,int){return Check(append([]byte(nil),tab[:]...),Observe(s))}' >>"$w/$n/p.go"
done
cat >>"$w/cap/p.go" <<'GO'
//go:noinline
func Capacity(s string) byte { b:=[]byte(s); b[0]=7; return b[:4][3]+b[0] }
GO
echo 'func Wrapped(s string) int { return (len)([]byte(s)) }' >>"$w/parenthesized/p.go"
echo 'func Echo(tab int) int { return tab }' >>"$w/shadow/p.go"
(cd "$w"; go test -p 1 -gcflags=all=-d=variablemakethreshold=0 ./...)
"$c" translate --source "$w" --package ./good --tests unit-examples --append-profile "$profile" --postprocess none --out "$w/native"
for mode in debug release; do
 args=(); if [[ $mode == release ]]; then args+=(--release); fi
 PATH="$w/tools" cargo test --lib --offline --locked "${args[@]}" --manifest-path "$w/native/Cargo.toml" >"$w/original-$mode.log" 2>&1
 grep -Fq 'g_TestFullFreshView ... ok' "$w/original-$mode.log"
 grep -Fq '1 passed; 0 failed; 0 ignored;' "$w/original-$mode.log"
done
for n in dynamic pointer dereference local aliaswrite cap parenthesized shadow; do
 rc=0
 "$c" translate --source "$w" --package "./$n" --append-profile "$profile" --postprocess none --out "$w/deny-$n" >"$w/$n.log" 2>&1 || rc=$?
 [[ $rc == 2 && ! -e $w/deny-$n && ! -L $w/deny-$n ]] || { echo "unexpected acceptance of $n"; cat "$w/$n.log"; exit 1; }
 case $n in
  cap) why='dynamic string-to-byte conversion may expose unmodeled slice capacity';;
  parenthesized) why='parenthesized builtin is not lowered';;
  shadow) why='lexical shadow of a package array is not lowered';;
  pointer) why='separate a map, pointer or slice read from sibling calls';;
  dereference) why='array pointer sibling expressions mix calls with potentially trapping operands';;
  aliaswrite) why='mixes calls with potentially trapping operands';;
  *) why='mixes calls with potentially trapping operands';;
 esac
 if ! grep -Fq "$why" "$w/$n.log"; then cat "$w/$n.log" >&2; exit 1; fi
done
echo 'PASS stable fresh whole array append + separate live view mutation and sibling-leaf binding; eight Go-valid atomic exclusions'
