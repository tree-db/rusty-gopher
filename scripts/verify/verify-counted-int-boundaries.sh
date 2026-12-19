#!/usr/bin/env bash
# Usage: ./verify-counted-int-boundaries.sh candidate-go2rust [former-go2rust]
set -euo pipefail
if (( $# < 1 || $# > 2 )); then echo 'expected candidate compiler and optional before-fix compiler' >&2; exit 2; fi
cmd=$(realpath -e -- "$1"); before=${2:-}
if [[ -n $before ]]; then before=$(realpath -e -- "$before"); fi
sys=$(rustc --print sysroot)/bin
test "$("$sys/rustc" --version | awk '{print $2}')" = '1.93.1'
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w"/{gohome,tools,nativehome,tmp,proof}
export HOME="$w/gohome" XDG_CONFIG_HOME="$w/gohome/config" TMPDIR="$w/tmp"
export GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
if PATH="$w/tools" command -v go >/dev/null; then echo 'unexpected Go on native PATH' >&2; exit 1; fi

scaffold() {
 local name=$1
 mkdir "$w/$name"
 printf 'module example.invalid/%s\n\ngo 1.26.0\n' "$name" >"$w/$name/go.mod"
 printf 'package main\nimport "fmt"\n' >"$w/$name/main.go"
}
total_helper() {
 cat >>"$w/$1/main.go" <<'EOF'
func choose(a,b int) int { if a<b{return a};return b }
EOF
}
counted() {
 total_helper "$1"
 cat >>"$w/$1/main.go" <<'EOF'
func counted(n int) int {
 row:=make([]int,n+1)
 s:=0
 for j:=1;j<=n;j++ { s=choose(choose(row[j-1]+1,s+1),row[j]+1) }
 return s
}
EOF
}
nested() {
 cat <<'EOF'
func nested(n int) int {
 row:=make([]int,n+1)
 s:=0
 for j:=1;j<=n;j++ {row[j]=4+j;s+=choose(row[j],choose(n,1))}
 return s
}
EOF
}
translate() { "$1" translate --source "$w/$2" --package . --tests omit --postprocess none --out "$w/$3"; }
refuse() {
 local compiler=$1 src=$2 label=$3 reason=$4 rc=0
 translate "$compiler" "$src" "$label" >"$w/proof/$label.log" 2>&1 || rc=$?
 if [[ "$rc" != 2 || -e "$w/$label" || -L "$w/$label" ]] ||
    ! grep -Fq -- "$reason" "$w/proof/$label.log"; then
  cat "$w/proof/$label.log" >&2
  echo "expected atomic refusal for $label, exit $rc" >&2; exit 1
 fi
 echo "$label: $(cat "$w/proof/$label.log")"
}
go_native() {
 local src=$1
 (cd "$w/$src"; go build -p 1 -buildvcs=false -trimpath -o "$w/go-exe" .) || exit 1
 "$w/go-exe" >"$w/proof/$src.go" 2>"$w/proof/$src.stderr"
}
rust_native() {
 local src=$1 profile=$2 opts=()
 if [[ $profile == release ]]; then opts=(--release); fi
 (cd "$w/$src"; env -i PATH="$w/tools" HOME="$w/nativehome" TMPDIR="$w/tmp" CARGO_HOME="$w/nativehome/cargo"   CARGO_TARGET_DIR="$w/build-$src" CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0   CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" run --offline --locked --quiet "${opts[@]}") >"$w/proof/$src.$profile"
}
scaffold capacity
counted capacity
cat >>"$w/capacity/main.go" <<'EOF'
func size(s string) int { b:=[]byte(s); b[0]=100; return cap(b) }
func main(){ fmt.Println(counted(3));fmt.Println(size("abc")) }
EOF
go_native capacity
printf '1\n32\n' | cmp - "$w/proof/capacity.go"
refuse "$cmd" capacity current-capacity 'unmodeled slice capacity in a graph using proved counted int slice reads'
if [[ -n $before ]]; then
 translate "$before" capacity previous-capacity
 rust_native previous-capacity release
 printf '1\n3\n' | cmp - "$w/proof/previous-capacity.release"
 echo 'observed old capacity mismatch: original Go 32, old generated Rust 3 (new compiler refuses)'
fi

fixed_array() {
 cat >>"$w/$1/main.go" <<'EOF'
func side() int {fmt.Println("side");return 2}
func literal(a [2]int) int { return a[1]+side() }
EOF
}
scaffold fixed-value
counted fixed-value
fixed_array fixed-value
echo 'func main(){fmt.Println(counted(3));fmt.Println(literal([2]int{5,7}))}' >>"$w/fixed-value/main.go"
scaffold fixed-runes
fixed_array fixed-runes
cat >>"$w/fixed-runes/main.go" <<'EOF'
func measure(s string) int {r:=[]rune(s);return len(r)}
func main(){fmt.Println(measure("界"));fmt.Println(literal([2]int{5,7}))}
EOF
scaffold fixed-default
fixed_array fixed-default
echo 'func main(){fmt.Println(literal([2]int{5,7}))}' >>"$w/fixed-default/main.go"
scaffold nested-total
total_helper nested-total
nested >>"$w/nested-total/main.go"
echo 'func main(){fmt.Println(nested(3))}' >>"$w/nested-total/main.go"
for label in fixed-value fixed-runes fixed-default nested-total; do
 go_native "$label"
 case $label in
 fixed-value|fixed-runes) printf '1\nside\n9\n' | cmp - "$w/proof/$label.go" ;;
 fixed-default) printf 'side\n9\n' | cmp - "$w/proof/$label.go" ;;
 nested-total) printf '3\n' | cmp - "$w/proof/$label.go" ;;
 esac
 translate "$cmd" "$label" "$label-native"
 for profile in debug release; do
  rust_native "$label-native" "$profile"
  cmp "$w/proof/$label.go" "$w/proof/$label-native.$profile"
 done
 echo "$label Go/debug/release: $(paste -sd / "$w/proof/$label.go")"
done
if [[ -n $before ]]; then
 refuse "$before" fixed-value previous-fixed 'counted int slice read graph mixes calls with potentially trapping operands'
 refuse "$before" fixed-runes previous-rune-fixed 'local string-to-rune graph mixes calls with potentially trapping operands'
 refuse "$before" nested-total previous-nesting 'separate a map, pointer or slice read from sibling calls'
 translate "$before" fixed-default previous-default
 diff -rq "$w/previous-default" "$w/fixed-default-native"
fi

# A separate legacy guard does not inherit the bound relaxation: otherwise
# an already-known unrelated capacity leak could enter via a new program.
scaffold rotation-isolation
sed -i '2a import "math/bits"' "$w/rotation-isolation/main.go"
fixed_array rotation-isolation
cat >>"$w/rotation-isolation/main.go" <<'EOF'
func size(s string) int {b:=[]byte(s);b[0]=100;return cap(b)}
func main(){fmt.Println(bits.RotateLeft64(1,1));fmt.Println(literal([2]int{5,7}));fmt.Println(size("abc"))}
EOF
go_native rotation-isolation
printf '2\nside\n9\n32\n' | cmp - "$w/proof/rotation-isolation.go"
refuse "$cmd" rotation-isolation current-rotation-isolation 'bit rotation graph mixes calls with potentially trapping operands'
if [[ -n $before ]]; then
 refuse "$before" rotation-isolation previous-rotation-isolation 'bit rotation graph mixes calls with potentially trapping operands'
fi

scaffold dynamic
counted dynamic
cat >>"$w/dynamic/main.go" <<'EOF'
func side() int {fmt.Println("side");return 2}
func read(a [2]int, j int) int {return a[j]+side()}
func main(){fmt.Println(counted(3));fmt.Println(read([2]int{5,7},2))}
EOF
scaffold pointer-owner
counted pointer-owner
cat >>"$w/pointer-owner/main.go" <<'EOF'
type record struct{ a [2]int }
func side() int {return 2}
func read(p *record) int {return p.a[1]+side()}
func main(){ var p *record; fmt.Println(counted(3));fmt.Println(read(p)) }
EOF
scaffold direct-pointer
counted direct-pointer
cat >>"$w/direct-pointer/main.go" <<'EOF'
func side() int {return 2}
func read(p *[2]int) int {return p[1]+side()}
func main(){ var p *[2]int; fmt.Println(counted(3));fmt.Println(read(p)) }
EOF
scaffold nested-hidden
total_helper nested-hidden
cat >>"$w/nested-hidden/main.go" <<'EOF'
func main(){var d int;fmt.Println(1/d+reached(3))}
EOF
{
 cat <<'EOF'
package main
import "fmt"
func reached(n int) int {fmt.Println("called");return nested(n)}
EOF
 nested
} >"$w/nested-hidden/zz_reached.go"
for label in dynamic pointer-owner direct-pointer nested-hidden; do
 if go_native "$label"; then echo "expected $label Go trap" >&2; exit 1; fi
 case $label in
 dynamic) grep -Fq 'index out of range' "$w/proof/$label.stderr" ;;
 pointer-owner|direct-pointer) grep -Fq 'invalid memory address or nil pointer dereference' "$w/proof/$label.stderr" ;;
 nested-hidden)
  printf 'called\n' | cmp - "$w/proof/$label.go"
  grep -Fq 'integer divide by zero' "$w/proof/$label.stderr" ;;
 esac
 echo "$label Go stdout before trap: $(paste -sd / "$w/proof/$label.go")"
done
refuse "$cmd" dynamic current-dynamic 'counted int slice read graph mixes calls with potentially trapping operands'
refuse "$cmd" pointer-owner current-pointer-owner 'counted int slice read graph mixes calls with potentially trapping operands'
refuse "$cmd" direct-pointer current-direct-pointer 'array pointer sibling expressions mix calls with potentially trapping operands'
refuse "$cmd" nested-hidden current-nested-hidden 'counted int slice read graph mixes calls with potentially trapping operands'

scaffold nested-effect
total_helper nested-effect
# Same spelling and signature, but a different typed object whose body writes.
mkdir "$w/nested-effect/fake"
cat >"$w/nested-effect/fake/fake.go" <<'EOF'
package fake
import "fmt"
func Choose(a,b int) int {fmt.Println("called fake");if a<b{return a};return b}
EOF
sed -i '3i import "example.invalid/nested-effect/fake"' "$w/nested-effect/main.go"
sed -i 's/func choose/func Choose/' "$w/nested-effect/main.go"
nested | sed 's/choose(row\[j\],choose(n,1))/Choose(row[j],fake.Choose(n,1))/' >>"$w/nested-effect/main.go"
echo 'func main(){fmt.Println(nested(2))}' >>"$w/nested-effect/main.go"
go_native nested-effect
printf 'called fake\ncalled fake\n2\n' | cmp - "$w/proof/nested-effect.go"
refuse "$cmd" nested-effect current-nested-effect 'separate a map, pointer or slice read from sibling calls'
scaffold nested-operand
total_helper nested-operand
nested | sed 's/choose(n,1)/choose(n,12\/j)/' >>"$w/nested-operand/main.go"
echo 'func main(){fmt.Println(nested(2))}' >>"$w/nested-operand/main.go"
go_native nested-operand
printf '4\n' | cmp - "$w/proof/nested-operand.go"
refuse "$cmd" nested-operand current-nested-operand 'separate a map, pointer or slice read from sibling calls'
echo 'PASS: counted capacity failure, fixed array and scoped nested-total Go/native debug+release, pointer and dynamic index traps, hidden lexical effect, same-name different helper and unproved nested operand'
