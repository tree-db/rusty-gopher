#!/usr/bin/env bash
set -euo pipefail
root=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local
(cd "$root"; go build -buildvcs=false -o "$w/go2rust" .)
mkdir "$w/input"
printf 'module fixture.test/negative\ngo 1.26.0\n' > "$w/input/go.mod"
reject(){
  printf '%s\n' "$1" >"$w/input/neg.go"
  (cd "$w/input"; go test -buildvcs=false ./...)
  if "$w/go2rust" translate --source "$w/input" --out "$w/neg" 2>"$w/diag";then exit 1;fi
  grep -Fq "$2" "$w/diag"
  test ! -e "$w/neg"
}
reject 'package neg; var xs=[]int{1};func Bad(){ _=xs }' 'global table must be used in a read-only operation'
reject 'package neg; var xs=[]int{1};func Bad(){ xs[0]=7 }' 'global table must be used in a read-only operation'
reject 'package neg; var x=1;func Bad(){ x=7 }' 'global writes are not lowered'
reject 'package neg;import "fmt";type A string;func(a A) String() string{return "other"};func Bad(){fmt.Println(A("orig"))}' 'requires Go fmt method dispatch'
rm "$w/input/neg.go"
cat >"$w/input/check_test.go" <<'GO'
package neg
import "testing"
func edit(b []byte) int {b[0]='B';return 9}
func TestArgs(t *testing.T){b:=[]byte("A");t.Errorf("%q %d",b,edit(b))}
GO
if (cd "$w/input"; go test -buildvcs=false ./...) >"$w/go" 2>&1; then exit 1;fi
grep -Fq '"B" 9' "$w/go"
"$w/go2rust" translate --source "$w/input" --out "$w/rust"
if cargo test --manifest-path "$w/rust/Cargo.toml" --locked --offline >"$w/rs" 2>&1;then exit 1;fi
grep -Fq '"B" 9' "$w/rs"
echo 'PASS: rejects alias escape/global writes/nominal fmt, stages Errorf arguments before formatting'
