#!/usr/bin/env bash
# Go/Rust trap order at new or newly expanded ASCII85-stack adapter roots.
# Optional argument: previously built exact pre-fix translator for old/new replay.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
old_tool=${1:-}
export GOWORK=off GOTOOLCHAIN=local GOPROXY=off GOFLAGS= GOAMD64=v1
export CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 CARGO_PROFILE_TEST_DEBUG=0
export RUSTFLAGS=-Awarnings
unset CARGO_TARGET_DIR
[[ $(go env GOVERSION GOOS GOARCH) == $'go1.26.3\nlinux\namd64' ]]
(cd "$d";go build -buildvcs=false -trimpath -o "$w/gopher" .)
mkdir "$w/go" "$w/empty"
printf 'module example.org/special-operand-order\ngo 1.26.0\n' >"$w/go/go.mod"

write_fixture() {
 local kind=$1
 rm -f "$w/go/main_test.go"
 if [[ "$kind" == fatal ]]; then
  printf 'package main\nfunc main(){}\n' >"$w/go/main.go"
  cat >"$w/go/main_test.go" <<'GO'
package main
import "testing"
func stop(t *testing.T,f string,v ...any)bool{t.Fatal("STOP-WAS-CALLED");return true}
func TestFatal(t *testing.T){z:=0;t.Fatal(1/z,stop(t,""))}
GO
  return
 fi
 cat >"$w/go/main.go" <<'GO'
package main
import "fmt"
GO
 if [[ "$kind" == formatint ]]; then printf 'import "strconv"\n' >>"$w/go/main.go";fi
 cat >>"$w/go/main.go" <<'GO'
type tally struct{ n int64 }
type Code int64
func(c Code)Error()string{return "code"}
func mark(p *tally) int64 {p.n++;fmt.Println("MARK",p.n);return p.n}
func add(a,b int64) int64 {return a+b}
func echo(s int64)error{return Code(s)}
type record struct{data [2]int64;x int64}
GO
 case "$kind" in
  tagbox) printf 'func box(d int64,p *tally)error{return Code(1/d+mark(p))}\n' >>"$w/go/main.go" ;;
  tuple) printf 'func pair(d int64,p *tally)(error,int64){return Code(1/d),mark(p)}\n' >>"$w/go/main.go" ;;
  tupleexplicit) printf 'func pair(d int64,p *tally)(error,int64){return error(Code(1/d)),mark(p)}\n' >>"$w/go/main.go" ;;
 esac
 local body
 case "$kind" in
  formatint) body='fmt.Println(strconv.FormatInt(add(1/d,mark(p)),10))' ;;
  formatbytes) body='fmt.Println(fmt.Sprintf("%c %d",1/d,mark(p)))' ;;
  assertion) body='fmt.Println(int64(echo(1/d+mark(p)).(Code)))' ;;
  typeswitch) body='switch e:=echo(1/d+mark(p)).(type){case Code:fmt.Println(int64(e))}' ;;
  falltag) body='switch 1/d+mark(p){case 2:fallthrough;case 3:fmt.Println("matched")}' ;;
  fallcase) body='switch{case 1/d+mark(p)>0:fallthrough;case false:fmt.Println("matched")}' ;;
  tagbox) body='err:=box(d,p);fmt.Println(err!=nil)' ;;
  tuple|tupleexplicit) body='err,_:=pair(d,p);fmt.Println(err!=nil)' ;;
  record) body='_ = record{data:[2]int64{1/d},x:mark(p)}' ;;
  recordptr) body='_ = &record{data:[2]int64{1/d,mark(p)}}' ;;
 esac
 printf 'func main(){p:=&tally{};d:=int64(0);%s}\n' "$body" >>"$w/go/main.go"
}

for kind in formatint fatal formatbytes assertion typeswitch falltag fallcase tagbox tuple tupleexplicit record recordptr; do
 write_fixture "$kind"
 if [[ "$kind" == fatal ]]; then
  if (cd "$w/go";go test -buildvcs=false -vet=off -count=1 -v .) >"$w/$kind.go" 2>&1;then exit 1;fi
  grep -Fq 'STOP-WAS-CALLED' "$w/$kind.go"
  if grep -Fq 'integer divide by zero' "$w/$kind.go";then exit 1;fi
 else
  (cd "$w/go";go build -buildvcs=false -o "$w/native" .)
  if "$w/native" >"$w/$kind.go" 2>&1;then exit 1;fi
  grep -Fxq 'MARK 1' "$w/$kind.go"
  grep -Fq 'integer divide by zero' "$w/$kind.go"
 fi
 if [[ -n "$old_tool" ]]; then
  "$old_tool" translate --source "$w/go" --package . --postprocess none --out "$w/old"
  if [[ "$kind" == fatal ]]; then
   if (cd "$w/old";cargo test --quiet --offline --locked -- --nocapture) >"$w/$kind.old" 2>&1;then exit 1;fi
   if grep -Fq 'STOP-WAS-CALLED' "$w/$kind.old";then exit 1;fi
  else
   (cd "$w/old";cargo build --quiet --offline --locked)
   if (cd "$w/empty";env -i PATH="$w/empty" "$w/old/target/debug/go2rust-output") >"$w/$kind.old" 2>&1;then exit 1;fi
   if grep -Fq 'MARK ' "$w/$kind.old";then exit 1;fi
  fi
  grep -Fq 'divide by zero' "$w/$kind.old"
  printf 'Pre-fix mismatch reproduced: %s\n' "$kind"
  rm -rf "$w/old"
 fi
 case "$kind" in
  formatint) reason='FormatInt arguments mix calls' ;;
  fatal) reason='potentially trapping operands in test diagnostics' ;;
  formatbytes) reason='formatted arguments mix calls' ;;
  assertion) reason='tagged error assertion mixes calls' ;;
  typeswitch) reason='tagged error type switch mixes calls' ;;
  falltag) reason='fallthrough switch tag mixes calls' ;;
  fallcase) reason='fallthrough switch case mixes calls' ;;
  tagbox) reason='tagged error boxing mixes calls' ;;
  tuple|tupleexplicit) reason='tagged error tuple mixes calls' ;;
  record|recordptr) reason='addressable array record literal mixes calls' ;;
 esac
 if "$w/gopher" translate --source "$w/go" --package . --postprocess none --out "$w/reject" >"$w/$kind.reject" 2>&1;then
  echo "unresolved order admitted: $kind" >&2;exit 1
 fi
 grep -Fq "$reason" "$w/$kind.reject" || { cat "$w/$kind.reject" >&2;exit 1; }
 test ! -e "$w/reject"
done
# Valid nested calls and distinct switch predicates remain valid. In
# particular a later case expression is never a sibling of an earlier one.
cat >"$w/go/main.go" <<'GO'
package main
import("fmt";"strconv")
type Code int64
func(c Code)Error()string{return "code"}
type tally struct{n int64;data [2]int64}
func mark(p *tally)int64 {p.n++;return p.n}
func echo(s int64)error{return Code(s)}
func pair(d int64,p *tally)(error,int64){m:=mark(p);return Code(4/d),m}
func main(){
    p:=&tally{data:[2]int64{0,1}}
    d:=int64(2)
    r:=strconv.FormatInt(int64(echo(8/d).(Code)),10)
    switch int64(2) {
    case 4/d,mark(p):fallthrough
    case 99:fmt.Println("fall",p.n)
    }
    one,two:=pair(d,p)
    switch c:=echo(12/d).(type){case Code:fmt.Println("type",int64(c))}
    s:=&tally{data:[2]int64{int64(one.(Code)),p.data[1]}}
    f:=fmt.Sprintf("%d:%d",mark(s),mark(s))
    fmt.Println("safe",r,two,f,s.data[0],s.data[1])
}
GO
(cd "$w/go";go run -buildvcs=false .) >"$w/safe.go"
printf 'fall 0\ntype 6\nsafe 4 1 1:2 2 1\n' | cmp - "$w/safe.go"
"$w/gopher" translate --source "$w/go" --package . --postprocess none --out "$w/safe"
for mode in debug release; do
 opt=()
 if [[ $mode == release ]];then opt=(--release);fi
 (cd "$w/safe";cargo build --quiet --offline --locked "${opt[@]}")
 (cd "$w/empty";env -i PATH="$w/empty" "$w/safe/target/$mode/go2rust-output") >"$w/safe.$mode"
 cmp "$w/safe.go" "$w/safe.$mode"
done
echo 'PASS: twelve pinned Go ambiguous operand witnesses refused; safe nesting, tagged boxing, short circuiting and record construction match in Rust debug/release'
