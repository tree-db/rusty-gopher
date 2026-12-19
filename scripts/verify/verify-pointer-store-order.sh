#!/usr/bin/env bash
# Pinned staged pointer stores: preserve calls vs traps and the final nil check.
# Optional first argument: unpatched compiler for the two native negative runs.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
old=${1:-}
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR
test "$(go env GOVERSION GOOS GOARCH | paste -sd /)" = go1.26.3/linux/amd64
(cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -trimpath -gcflags=example.invalid/go2rust/...=-l -o "$w/gopher" .)
mkdir -p "$w/bad" "$w/good" "$w/empty"
for variant in bad good; do
 printf 'module example.org/pointer-single-order\ngo 1.26.0\n' >"$w/$variant/go.mod"
 cat >"$w/$variant/common.go" <<'GO'
package main
type Item struct{ N int }
type Syntax string
func (s Syntax) Error() string { return string(s) }
func failInt() int { panic(Syntax("rhs named failure")) }
func failItem() Item { panic(Syntax("rhs named failure")) }
GO
done
cat >"$w/bad/main.go" <<'GO'
package main
import "fmt"
func Checked(a []int) (err error) {
 defer func(){ e:=recover(); switch e:=e.(type){ case nil:return; case Syntax:err=e; default:panic(e) } }()
 (&Item{N:10/len(a)}).N=failInt()
 return
}
func main(){
 err:=Checked(nil)
 if err==nil {fmt.Println("no error");return}
 fmt.Println("caught",err.Error())
}
GO
cat >"$w/good/main.go" <<'GO'
package main
import "fmt"
func mark(trace []int, tag,value int) int {
 trace[0]=trace[0]*10+tag
 return value
}
func pick(trace []int, value int, p *Item) *Item {
 _=mark(trace,1,value)
 return p
}
func replace(p *Item) int {p.N=17;return 6}
func SimpleNil(p *Item) (err error) {
 defer func(){e:=recover();switch e:=e.(type){case nil:return;case Syntax:err=e;default:panic(e)}}()
 (*p).N=failInt()
 return
}
func CompoundNil(p *Item) (err error) {
 defer func(){e:=recover();switch e:=e.(type){case nil:return;case Syntax:err=e;default:panic(e)}}()
 p.N+=failInt()
 return
}
func WholeNil(p *Item) (err error) {
 defer func(){e:=recover();switch e:=e.(type){case nil:return;case Syntax:err=e;default:panic(e)}}()
 *p=failItem()
 return
}
func emit(label string,err error) {
 if err==nil {fmt.Println(label,"missing error");return}
 fmt.Println(label,err.Error())
}
func stores(a []int) {
 p:=&Item{N:3}
 trace:=[]int{0}
 // The division must finish before pick itself; it is not a free trap.
 pick(trace,10/len(a),p).N=mark(trace,2,8)
 fmt.Println("ordered receiver and RHS",trace[0],p.N)
 alias:=p
 alias.N+=replace(alias)
 fmt.Println("compound reload after RHS mutation",p.N)
 *alias=Item{N:30}
 slot:=Item{N:4}
 ref:=&slot
 slot.N*=mark(trace,3,6)
 fmt.Println("whole pointer and address-taken local",p.N,ref.N,trace[0])
}
func main() {
 stores([]int{1,2})
 emit("simple nil",SimpleNil(nil))
 emit("compound nil",CompoundNil(nil))
 emit("whole nil",WholeNil(nil))
}
GO
for variant in bad good; do
 (cd "$w/$variant"; go build -p 1 -buildvcs=false -o "$w/go-$variant" .)
 "$w/go-$variant" >"$w/want-$variant"
done
grep -Fxq 'caught rhs named failure' "$w/want-bad"
cat >"$w/positive" <<'EXPECTED'
ordered receiver and RHS 12 8
compound reload after RHS mutation 23
whole pointer and address-taken local 30 24 123
simple nil rhs named failure
compound nil rhs named failure
whole nil rhs named failure
EXPECTED
cmp "$w/positive" "$w/want-good"
translate() {
 "$1" translate --source "$w/$2" --package . --postprocess none --out "$w/$3"
}
native() {
 local dir=$1 mode=$2 flags=()
 if [[ "$mode" == release ]];then flags+=(--release);fi
 RUSTFLAGS=-Awarnings cargo build --offline --locked --quiet "${flags[@]}" --manifest-path "$w/$dir/Cargo.toml" || return
 (cd "$w/empty"; env -i PATH="$w/empty" "$w/$dir/target/$mode/go2rust-output")
}
if [[ -n "$old" ]]; then
 translate "$old" bad before
 for mode in debug release; do
  if native before "$mode" >"$w/pre-$mode.out" 2>"$w/pre-$mode.err"; then exit 1;fi
  test ! -s "$w/pre-$mode.out"
  grep -Fq 'attempt to divide by zero' "$w/pre-$mode.err"
 done
 echo 'Pre-fix: pinned Go recovered the named RHS panic; old Rust trapped on the receiver in both profiles'
fi
if translate "$w/gopher" bad refused >"$w/rejected" 2>&1; then exit 1;fi
grep -Fq 'pointer-backed store mixes calls with potentially trapping operands' "$w/rejected"
test ! -e "$w/refused"
translate "$w/gopher" good after
rm -rf "$w/bad" "$w/good"
for mode in debug release; do
 native after "$mode" >"$w/post-$mode.out"
 cmp "$w/want-good" "$w/post-$mode.out"
done
echo 'PASS: single pointer-store refusal; call prerequisites, mutable alias/compound stores and late nil checks match pinned Go'
