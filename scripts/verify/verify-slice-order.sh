#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local
(cd "$d";go build -buildvcs=false -o "$w/go2rust" .)
mkdir "$w/g"
printf 'module order.test/case\ngo 1.26\n' >"$w/g/go.mod"
cat >"$w/g/main.go" <<'GO'
package main
import "fmt"
func ix() int {fmt.Println("index");return -1}
func val() byte {fmt.Println("rhs");return 4}
func main(){s:=[]byte{1};s[ix()]=val()}
GO
if (cd "$w/g";go run -buildvcs=false .) >"$w/go.out" 2>"$w/go.err";then exit 1;fi
"$w/go2rust" translate --source "$w/g" --out "$w/rust"
if cargo run --manifest-path "$w/rust/Cargo.toml" --locked --offline >"$w/rust.out" 2>"$w/rust.err";then exit 1;fi
printf 'index\nrhs\n' >"$w/ref"
cmp "$w/ref" "$w/go.out";cmp "$w/ref" "$w/rust.out"
grep -q 'index out of range' "$w/go.err";grep -q 'index out of range' "$w/rust.err"
cat >"$w/g/main.go" <<'GO'
package main
func change(s []byte) byte{s[0]=8;return 1}
func f()byte{a:=[1]byte{2};s:=a[:];return s[0]+change(s)}
func main(){_=f()}
GO
(cd "$w/g";go test -buildvcs=false ./...)
if "$w/go2rust" translate --source "$w/g" --out "$w/bad" 2>"$w/diag";then exit 1;fi
grep -q 'separate a map, pointer or slice read' "$w/diag";test ! -e "$w/bad"
for form in 's[low():high():maximum()]' 'text[low():high()]'; do
 cat >"$w/g/main.go" <<GO
package main
import "fmt"
func low() int {fmt.Println("low");return -1}
func high() int {fmt.Println("high");return 1}
func maximum() int {fmt.Println("max");return 2}
func main(){s:=[]byte{1,2};text:="ab";_=s;_=text;_=$form}
GO
 if (cd "$w/g";go run -buildvcs=false .) >"$w/go.out" 2>"$w/go.err";then exit 1;fi
 "$w/go2rust" translate --source "$w/g" --out "$w/view"
 if cargo run --manifest-path "$w/view/Cargo.toml" --locked --offline >"$w/rust.out" 2>"$w/rust.err";then exit 1;fi
 if [[ "$form" == s* ]];then printf 'low\nhigh\nmax\n' >"$w/ref";else printf 'low\nhigh\n' >"$w/ref";fi
 cmp "$w/ref" "$w/go.out";cmp "$w/ref" "$w/rust.out"
 rm -rf "$w/view"
done
echo "PASS: slice bounds and store trap only after all operands; ambiguous slice read/call rejected"
