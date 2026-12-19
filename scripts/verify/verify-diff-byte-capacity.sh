#!/usr/bin/env bash
# Exercise the prepublication capacity guard with each formerly missing
# trigger isolated. Optional argument is an exact pre-fix compiler.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
old=${1:-}
if [[ -n "$old" ]];then old=$(realpath "$old"); fi
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
test "$(go env GOVERSION GOOS GOARCH | paste -sd /)" = go1.26.3/linux/amd64
profile=go1.26.3-linux-amd64-v1-heap
heap=-gcflags=all=-d=variablemakethreshold=0
(cd "$d"; go build -p 1 -buildvcs=false -trimpath -o "$w/gopher" .)
mkdir -p "$w/go" "$w/empty"
module() {
 mkdir -p "$w/go/$1"
 printf 'module example.org/diff-capacity\ngo 1.26.0\n' >"$w/go/$1/go.mod"
}
fixture() {
 mkdir -p "$w/go/$1/testdata"
 printf 'fixture\n' >"$w/go/$1/testdata/a"
}
for key in index suffix replace indexed private owned read diagnostic size proof legacy good;do module "$key";done
for key in read good;do fixture "$key";done

cat >"$w/go/index/main.go" <<'GO'
package main
import (b "bytes";"fmt")
func F(s string) int {return b.Index([]byte(s)[:2],[]byte{0})}
func main(){fmt.Println(F("a"))}
GO
cat >"$w/go/suffix/main.go" <<'GO'
package main
import (b "bytes";"fmt")
func F(s string) bool {
 raw:=[]byte(s);raw[0]='x'
 return b.HasSuffix(raw[:2],[]byte{'x',0})
}
func main(){fmt.Println(F("a"))}
GO
cat >"$w/go/replace/main.go" <<'GO'
package main
import (b "bytes";"fmt")
func F(s string) string {
 raw:=[]byte(s);raw[0]='x'
 return string(b.ReplaceAll(raw[:2],[]byte{0},[]byte("z")))
}
func main(){fmt.Println(F("a"))}
GO
cat >"$w/go/indexed/main.go" <<'GO'
package main
import "fmt"
func f(s []string) []byte {s[0]+="b";return []byte(s[0])}
func main(){b:=f([]string{"a"});b[0]=1;fmt.Println(len(b),cap(b),int(b[:3][2]))}
GO
cat >"$w/go/private/main.go" <<'GO'
package main
import "fmt"
var marker=[]byte("private")
//go:noinline
func F(s string) []byte{return []byte(s)}
func main(){b:=F("a"); b[0]=200; fmt.Println(len(marker),int(b[:2][1]))}
GO
cat >"$w/go/owned/main.go" <<'GO'
package main
import (b "bytes";"fmt")
func Owned(s string) []byte {var buf b.Buffer;buf.Write([]byte(s));return buf.Bytes()}
//go:noinline
func F(s string) []byte{return []byte(s)}
func main(){p:=Owned("owned");b:=F("a"); b[0]=200;fmt.Println(string(p),int(b[:2][1]))}
GO
cat >"$w/go/read/main.go" <<'GO'
package main
import ("fmt";f "os")
//go:noinline
func F(s string) []byte{return []byte(s)}
func main(){
 orig,err:=f.ReadFile("testdata/a")
 if err!=nil{return}
 b:=F("a"); b[0]=200; fmt.Println(len(orig),int(b[:2][1]))
}
GO
cat >"$w/go/size/main.go" <<'GO'
package main
import "fmt"
var marker=[3]byte{1,2,3}
//go:noinline
func F(s string) []byte{return []byte(s)}
func main(){
 n:=len(marker[1:]);c:=cap(marker[1:])
 p:=F("a");p[0]=7
 fmt.Println(n,c,int(p[:2][1]))
}
GO
cat >"$w/go/proof/main.go" <<'GO'
package main
import "fmt"
func plan(p []byte) []byte {v:=p;return v}
func sum(a byte,b []byte) int {return int(a)+len(b)}
//go:noinline
func F(s string) []byte {return []byte(s)}
func main(){
 src:=[]byte{5}
 n:=sum(src[0],plan(src))
 p:=F("a");p[0]=7
 fmt.Println(n,int(p[:2][1]))
}
GO
# A normal call with no competing storage read may use the same helper.
# It must not activate the newly relaxed sibling-order admission.
cat >"$w/go/legacy/main.go" <<'GO'
package main
import "fmt"
func plan(p []byte) []byte {v:=p;return v}
func F(s string) []byte {return []byte(s)}
func main(){b:=plan(F("unchanged"));fmt.Println(string(b))}
GO
cat >"$w/go/diagnostic/capacity.go" <<'GO'
package probe
//go:noinline
func F(s string) []byte{return []byte(s)}
//go:noinline
func Text(s string) string{return s}
GO
cat >"$w/go/diagnostic/capacity_test.go" <<'GO'
package probe
import ("fmt";"testing")
func TestCap(t *testing.T){
 t.Logf("RAW-SAFE %s", []byte(Text("visible")))
 b:=F("a"); b[0]=200;fmt.Println("DIAGNOSTIC-CAP",int(b[:2][1]))
}
GO

translate() {
 local select=(--tests omit)
 case $2 in
 read|good) select=(--tests include --test-fixtures testdata);;
 diagnostic) select=(--tests include);;
 esac
 "$1" translate --source "$w/go/$2" --package . "${select[@]}" --postprocess none --append-profile "$profile" --out "$w/$3"
}
native() {
 local src=$1 mode=$2 kind=$3 flags=()
 if [[ $mode == release ]];then flags+=(--release);fi
 if [[ $kind == test ]];then
  RUSTFLAGS=-Awarnings cargo test --offline --locked --quiet "${flags[@]}" \
    --manifest-path "$w/$src/Cargo.toml" --target-dir "$w/target-$src" -- --nocapture
 else
  RUSTFLAGS=-Awarnings cargo build --offline --locked --quiet "${flags[@]}" \
    --manifest-path "$w/$src/Cargo.toml" --target-dir "$w/target-$src" || return
  (cd "$w/empty";env -i PATH="$w/empty" "$w/target-$src/$mode/go2rust-output")
 fi
}
reject() {
 local id=$1 feature=$2 expected=$3
 if [[ $id == diagnostic ]];then
  (cd "$w/go/$id";go test -p 1 -buildvcs=false -count=1 "$heap" -v .) >"$w/go-$id.out"
 else
  (cd "$w/go/$id";go run -p 1 -buildvcs=false "$heap" .) >"$w/go-$id.out"
 fi
 grep -Fxq "$expected" "$w/go-$id.out"
 if [[ -n $old ]];then
  translate "$old" "$id" "old-$id"
  local kind=main
  if [[ $id == diagnostic ]];then kind=test;fi
  for mode in debug release;do
   if native "old-$id" "$mode" "$kind" >"$w/old-$id-$mode.out" 2>&1;then
    echo "expected original Rust $id/$mode capacity trap" >&2;exit 1
   fi
   grep -Fq 'slice bounds out of range' "$w/old-$id-$mode.out"
  done
 fi
 if translate "$w/gopher" "$id" "refused-$id" >"$w/refused-$id.out" 2>&1;then
  echo "capacity-visible conversion translated: $id" >&2;exit 1
 fi
 grep -Fq "dynamic string-to-byte conversion may expose unmodeled slice capacity in a graph using $feature" "$w/refused-$id.out"
 test ! -e "$w/refused-$id"
}
reject index 'byte search or string view adapters' '1'
reject suffix 'byte search or string view adapters' 'true'
reject replace 'bytes.ReplaceAll' 'xz'
reject indexed 'indexed string concatenation' '2 32 0'
reject private 'private constant byte data' '7 0'
reject owned 'owned local bytes.Buffer' 'owned 0'
reject read 'captured os.ReadFile' '8 0'
reject diagnostic 'byte slice test formatting' 'DIAGNOSTIC-CAP 0'
reject size 'len or cap of a static array view' '2 2 0'
reject proof 'a read-only byte pipeline beside storage reads' '6 0'

mkdir "$w/preexisting"
printf 'not an output crate\n' >"$w/preexisting/sentinel"
if translate "$w/gopher" index preexisting >"$w/preexisting.out" 2>&1;then exit 1;fi
grep -Fxq 'not an output crate' "$w/preexisting/sentinel"
test "$(find "$w/preexisting" -mindepth 1 | wc -l)" -eq 1

cat >"$w/go/good/main.go" <<'GO'
package main
import (b "bytes";"fmt";c "hash/crc32";f "os")
var marker=[]byte("private")
func Owned(s string) []byte {var buf b.Buffer;buf.Write([]byte(s));return buf.Bytes()}
func Indexed(v []string) []byte {
 v[0]+="b"
 s:=v[0]
 q:=make([]byte,len(s),8)
 copy(q,[]byte(s))
 return q
}
func Text(s string) string {return s}
func PrintSafe(s string) {
 i:=b.Index([]byte(s),[]byte("b"))
 has:=b.HasSuffix([]byte(s),[]byte("b"))
 pref:=b.HasPrefix([]byte(s),[]byte("a"))
 repl:=b.ReplaceAll([]byte(s),[]byte("a"),[]byte("z"))
 trimLen:=len(b.TrimSuffix([]byte(s),[]byte("b")))
 crc:=c.ChecksumIEEE([]byte(s))
 own:=Owned(s)
 q:=Indexed([]string{"a"})
 fmt.Println(i,has,pref,string(repl),trimLen,crc,string(own),len(marker),int(q[:3][2]))
}
func main(){
 PrintSafe("ab")
 data,err:=f.ReadFile("testdata/a")
 if err!=nil{return}
 fmt.Println(len(data),cap(data),len(string([]byte("constant"))))
}
GO
cat >"$w/go/good/capacity_test.go" <<'GO'
package main
import "testing"
func TestFormat(t *testing.T){
 s:=Text("opaque")
 t.Logf("RAW-SAFE %s %v %q", []byte(s), []byte(s), []byte(s))
}
GO
(cd "$w/go/good";go run -p 1 -buildvcs=false "$heap" .) >"$w/go-good.out"
(cd "$w/go/good";go test -p 1 -buildvcs=false -count=1 "$heap" -v .) >"$w/go-good-test.out"
translate "$w/gopher" good good
(cd "$w/go/legacy";go run -p 1 -buildvcs=false "$heap" .) >"$w/go-legacy.out"
translate "$w/gopher" legacy legacy
rm -rf "$w/go"
for mode in debug release;do
 native good "$mode" main >"$w/good-$mode.out"
 cmp "$w/go-good.out" "$w/good-$mode.out"
 native legacy "$mode" main >"$w/legacy-$mode.out"
 cmp "$w/go-legacy.out" "$w/legacy-$mode.out"
 native good "$mode" test >"$w/good-test-$mode.out" 2>&1
 grep -Fq '1 passed; 0 failed' "$w/good-test-$mode.out"
 sed -n 's/^.*\(RAW-SAFE .*\)$/\1/p' "$w/go-good-test.out" >"$w/format.want"
 sed -n 's/^.*\(RAW-SAFE .*\)$/\1/p' "$w/good-test-$mode.out" >"$w/format.got"
 test "$(wc -l <"$w/format.got")" -eq 1
 cmp "$w/format.want" "$w/format.got"
done
echo 'PASS: ten individually activated capacity proofs refuse before output; sentinel preserved; contents-only adapters and explicit writable capacity match in Rust debug/release'
