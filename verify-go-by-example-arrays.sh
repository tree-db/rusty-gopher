#!/usr/bin/env bash
# The pinned, complete Go by Example arrays command runs unchanged.
set -euo pipefail
(( $# == 2 )) || { echo 'usage: verify-go-by-example-arrays.sh /path/to/existing-compiler /path/to/pinned/examples/arrays/arrays.go' >&2; exit 2; }
c=$(realpath -e -- "$1")
upstream=$(realpath -e -- "$2")
src_sha=9b23202e95c943d209c6a60c61f2581c3b77137164f776fcfab2d5fe28f411cc
src_git_blob=90cfad652e883a3f6f6ac7057ab5dec5da849eaa
[[ $(sha256sum "$upstream" | cut -d' ' -f1) == "$src_sha" ]]
[[ $(git hash-object "$upstream") == "$src_git_blob" ]]
sys=$(rustc --print sysroot)/bin
[[ $(go version | awk '{print $3,$4}') == 'go1.26.3 linux/amd64' ]]
[[ $("$sys/rustc" --version | awk '{print $2}') == 1.93.1 ]]
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
export GOWORK=off GOENV=off GOPROXY=off GOSUMDB=off GOOS=linux GOARCH=amd64 GOAMD64=v1 GOTOOLCHAIN=local CGO_ENABLED=0 GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
mkdir -p "$w"/{tools,home,upstream,control,readindex,index,sibling,count,cap,order,wrapped}
for t in cargo rustc rustdoc; do ln -s "$sys/$t" "$w/tools/$t"; done
for t in cc gcc as ar ld; do ln -s "$(realpath -- "$(command -v "$t")")" "$w/tools/$t"; done
if PATH="$w/tools" command -v go >/dev/null; then exit 1; fi
native() {
 env -i HOME="$w/home" PATH="$w/tools" CARGO_HOME="$w/home/cargo" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" run --offline --locked "$@"
}
for n in upstream control readindex index sibling count cap order wrapped; do
 module="example.invalid/gbe/$n"
 if [[ $n = upstream ]]; then module=example.invalid/gobyexample/arrays; fi
 printf 'module %s\n\ngo 1.26.3\n' "$module" > "$w/$n/go.mod"
done
cp -- "$upstream" "$w/upstream/arrays.go"
cmp -- "$upstream" "$w/upstream/arrays.go"
cat > "$w/control/control.go" <<'GO'
package main
import "fmt"
func start(log []int) [2]int {
 log[0]=1
 return [2]int{2,3}
}
func end(log []int) int {
 log[1]=log[0]+1
 return log[1]
}
func main() {
 var zero [2][3][2]int
 fmt.Println("three dimensions", zero)
 var empty [2][0]int
 fmt.Println("zero width", empty)
 probe := [2][3]int{1: {2:-9223372036854775808}}
 copied := probe
 row := probe[1]
 probe[1][2]=9
 fmt.Println("original copy", copied, "copied row", row, true)
 i,j := 1,2
 probe[i][j]=-7*(i+j)
 fmt.Println("changed", probe, probe[1][2], "len", len(probe[0]))
 log:=[]int{0,0}
 fmt.Println("evaluation", start(log),end(log))
 fmt.Println("effects",log[0],log[1])
}
GO
cat > "$w/index/no.go" <<'GO'
package main
func idx() int { return 1 }
func main() { var m [2][2]int; m[idx()][1]=3; _=m }
GO
cat > "$w/readindex/no.go" <<'GO'
package main
func idx() int { return 1 }
func main() { var m [2][2]int; _=m[1][idx()] }
GO
cat > "$w/sibling/no.go" <<'GO'
package main
import "fmt"
func update(a []int) int { a[0]=9;return 0 }
func main() { var a [2]int; fmt.Println(a, update(a[:])) }
GO
cat > "$w/count/no.go" <<'GO'
package main
import "fmt"
func main() { var a [2]int; n,_:=fmt.Println(a); _=n }
GO
for n in wrapped cap order; do
 cat > "$w/$n/no.go" <<'GO'
package main
import "fmt"
func main() { var a [2]int; fmt.Println(a) }
GO
done
printf '\nfunc Wrapped(x []int) int { return (cap)(x) }\n' >> "$w/wrapped/no.go"
cat >> "$w/cap/no.go" <<'GO'
//go:noinline
func Spare(s string) byte { b:=[]byte(s); b[0]=7; return b[:4][3]+b[0] }
GO
cat >> "$w/order/no.go" <<'GO'
func mark(b []byte) int { b[0]=9; return 1 }
func Order(d int, b []byte) int { return 10/d+mark(b) }
GO
for n in upstream control; do
 (cd "$w/$n"; go run -p 1 .) > "$w/$n-go.txt"
 for pass in real repeat; do
  "$c" translate --source "$w/$n" --package . --tests omit --postprocess none --out "$w/rust-$n-$pass"
 done
 diff -rq "$w/rust-$n-real" "$w/rust-$n-repeat"
 grep -Fq 'display_fixed_int_array' "$w/rust-$n-real/src/go_string.rs"
 for profile in debug release; do
  flags=(); [[ $profile != release ]] || flags+=(--release)
  native --manifest-path "$w/rust-$n-real/Cargo.toml" "${flags[@]}" > "$w/$n-$profile.txt"
  cmp "$w/$n-go.txt" "$w/$n-$profile.txt"
  rm -rf -- "$w/rust-$n-real/target"
 done
done
python3 -I - "$w/rust-upstream-real/go2rust-manifest.json" "$src_sha" <<'PY'
import json,sys
m=json.load(open(sys.argv[1])); f=m['files']; sha=sys.argv[2]
assert len(f)==1 and f[0]['go']=='arrays.go' and f[0]['rust']=='src/ported/arrays.rs' and f[0]['sha256']==sha and f[0]['role']=='production'
PY
for n in readindex index sibling count cap order wrapped; do
 (cd "$w/$n"; go build -p 1 -o "$w/go-valid-$n" .)
 rm -f -- "$w/go-valid-$n"
 out="$w/denied-$n"; rc=0
 "$c" translate --source "$w/$n" --package . --tests omit --postprocess none --out "$out" > "$w/$n.log" 2>&1 || rc=$?
 [[ $rc == 2 && ! -e "$out" && ! -L "$out" ]]
 case $n in
  readindex|index) want='nested fixed int array index requires an inert integer expression';;
  sibling) want='fixed int array Println array reads require separate statements from sibling calls';;
  count) want='non-scalar or named type: [2]int';;
  cap) want='unmodeled slice capacity';;
  order) want='fixed int array graph mixes calls with potentially trapping operands';;
  wrapped) want='parenthesized builtin is not lowered with fixed int array values';;
 esac
 grep -Fq "$want" "$w/$n.log"
done
printf 'arrays: exact unchanged Go by Example stdout and ownership/ordering controls in native debug/release; seven Go-valid atomic refusals\n'
