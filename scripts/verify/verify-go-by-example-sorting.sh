#!/usr/bin/env bash
# No compiler build; verify untouched Sorting and independent stdout/order controls.
set -euo pipefail
[[ $# == 2 || $# == 3 ]] || { echo 'usage: verify-go-by-example-sorting.sh EXISTING_COMPILER PINNED_SORTING_GO [NEW_EVIDENCE_DIR]' >&2; exit 2; }
c=$(realpath -e -- "$1")
orig=$(realpath -e -- "$2")
evidence=${3:-}
if [[ -n $evidence ]]; then [[ ! -e $evidence && ! -L $evidence && -d $(dirname "$evidence") ]]; fi
sha=6c73638d79cf799d8de01597c9ffc53d2720e328cdfce6fb2da1301b35934805
printf '%s  %s\n' "$sha" "$orig" | sha256sum -c
[[ $(git hash-object --no-filters -- "$orig") == f022982a69eca6e9edfcdf146becc334830602f1 ]]
export GOENV=off GOWORK=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0
export GOFLAGS= GOEXPERIMENT= GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTELEMETRY=off
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR RUSTFLAGS
[[ $(go env GOVERSION) == go1.26.3 ]]
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
mkdir "$w/tools" "$w/home"
sys=$(rustc --print sysroot)/bin
[[ $("$sys/rustc" --version | awk '{print $2}') == 1.93.1 ]]
for tool in cargo rustc rustdoc; do ln -s -- "$sys/$tool" "$w/tools/$tool"; done
for tool in cc gcc as ar ld; do ln -s -- "$(realpath -- "$(command -v "$tool")")" "$w/tools/$tool"; done
if PATH="$w/tools" command -v go >/dev/null; then exit 1; fi
for n in original control grouped order rebind named results selected; do
  mkdir "$w/$n"
  printf 'module example.invalid/gobyexample/sorting/%s\n\ngo 1.26.3\n' "$n" >"$w/$n/go.mod"
done
cp -- "$orig" "$w/original/sorting.go"
cat >"$w/control/main.go" <<'GO'
package main
import "fmt"

func edit(xs []string, replacement string) int {
 fmt.Println("arg", replacement)
 xs[0] = replacement
 xs = xs[:1]
 return len(xs)
}
func editInt(xs []int) int { xs[0] = -9; return 2 }

func main() {
 var nilStrings []string
 var nilInts []int
 fmt.Println("empty", nilStrings, []string{}, nilInts, []int{})
 raw := []string{"outside", "", "a b", "\xff"}
 fmt.Println("raw", raw[1:])
 words := []string{"cold", "below"}
 alias := words[:]
 fmt.Println("live", words, edit(alias, "first"), edit(alias, "last"), words, true)
 unchangedLength := len(words)
 fmt.Println("after", alias, unchangedLength)
 nums := []int{-9223372036854775808, 0, 9223372036854775807}
 fmt.Println("ints", nums, uint32(9))
 fmt.Println("changed", nums, editInt(nums), nums)
}
GO
cat >"$w/grouped/main.go" <<'GO'
package main
import "fmt"
func wrapped(s []int) int { return ((cap))(s) }
func main() { a := []int{1}; fmt.Println(a); fmt.Println(wrapped(a)) }
GO
cat >"$w/order/main.go" <<'GO'
package main
import "fmt"
func poke(b []byte) int { b[0] = 7; return 3 }
func earlier(d int, b []byte) int { return 10/d + poke(b) }
func main() { fmt.Println([]int{1}) }
GO
cat >"$w/order/main_test.go" <<'GO'
package main
import "testing"
func TestOrder(t *testing.T) {
 b := []byte{0}
 defer func() { if v:=recover(); v==nil || b[0]!=7 { t.Fatalf("panic=%v, backing=%v", v, b) } }()
 earlier(0,b)
}
GO
cat >"$w/rebind/main.go" <<'GO'
package main
import "fmt"
func rebind(p *[]int) int { *p = []int{9}; return 1 }
func main() { a:=[]int{2,3}; fmt.Println(a,rebind(&a)) }
GO
cat >"$w/named/main.go" <<'GO'
package main
import "fmt"
type named int
func (n named) String() string { return "method result" }
func main() { fmt.Println([]named{1}) }
GO
cat >"$w/results/main.go" <<'GO'
package main
import "fmt"
func main() { n, _ := fmt.Println([]int{1}); fmt.Println(n) }
GO
cat >"$w/selected/a.go" <<'GO'
package scope
func Earlier(s string) int { return (len)(s) }
GO
cat >"$w/selected/z_print_test.go" <<'GO'
package scope
import ("fmt"; "testing")
func TestScope(t *testing.T) { fmt.Println([]string{"test only"}) }
GO
translate() {
  local src=$1 out=$2 mode=${3:-omit}
  "$c" translate --source "$src" --package . --tests "$mode" --postprocess none --out "$out"
}
native() {
  env -i PATH="$w/tools" HOME="$w/home" CARGO_HOME="$w/home/cargo" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@"
}
for n in original control; do
  (cd "$w/$n"; go run -p 1 -buildvcs=false .) >"$w/$n-go.stdout"
  translate "$w/$n" "$w/$n-rust"
  translate "$w/$n" "$w/$n-repeat"
  diff -ru "$w/$n-rust" "$w/$n-repeat"
  for profile in debug release; do
    flags=(); [[ $profile == debug ]] || flags+=(--release)
    native run --offline --locked --quiet "${flags[@]}" --manifest-path "$w/$n-rust/Cargo.toml" >"$w/$n-$profile.stdout"
    cmp "$w/$n-go.stdout" "$w/$n-$profile.stdout"
    rm -rf -- "$w/$n-rust/target"
  done
done
python3 -I - "$w" "$sha" <<'PY'
import json, sys
from pathlib import Path
w, sha = Path(sys.argv[1]), sys.argv[2]
assert (w/'original-go.stdout').read_bytes() == b'Strings: [a b c]\nInts:    [2 4 7]\nSorted:  true\n'
assert (w/'control-go.stdout').read_bytes() == (
    b'empty [] [] [] []\nraw [ a b \xff]\narg first\narg last\n'
    b'live [last below] 1 1 [last below] true\nafter [last below] 2\n'
    b'ints [-9223372036854775808 0 9223372036854775807] 9\n'
    b'changed [-9 0 9223372036854775807] 2 [-9 0 9223372036854775807]\n')
m = json.loads((w/'original-rust'/'go2rust-manifest.json').read_text())
assert m['files'] == [{'go':'sorting.go','rust':'src/ported/sorting.rs','package':'example.invalid/gobyexample/sorting/original','role':'production','sha256':sha}], m
s = (w/'original-rust'/'src/ported/sorting.rs').read_text()
assert s.count('.sort_ordered()')==2 and 'go_slices::is_sorted(' in s and 'append_print_strings' in s and 'append_print_ints' in s
PY
(cd "$w/order"; go test -p 1 -buildvcs=false -count=1 -run '^TestOrder$' .) >"$w/order-go.log"
(cd "$w/selected"; go test -p 1 -buildvcs=false -count=1 -run '^TestScope$' .) >"$w/selected-go.log"
for n in grouped rebind named results; do (cd "$w/$n"; go run -p 1 -buildvcs=false .) >"$w/$n-go.log"; done
for n in grouped order rebind named results selected; do
  mode=omit; [[ $n != selected ]] || mode=unit-examples
  rc=0
  translate "$w/$n" "$w/$n-denied" "$mode" >"$w/$n-refusal.json" 2>&1 || rc=$?
  [[ $rc == 2 && ! -e $w/$n-denied && ! -L $w/$n-denied ]] || { cat "$w/$n-refusal.json"; exit 1; }
done
python3 -I - "$w" <<'PY'
import json,sys
from pathlib import Path
w=Path(sys.argv[1])
def get(name):
    d=json.loads((w/(name+'-refusal.json')).read_text()); assert d['code']=='unsupported', d; return d
assert get('grouped')['detail']=='parenthesized builtin is not lowered with native plain slice Println: cap'
assert get('order')['detail']=='native plain slice Println mixes calls with potentially trapping operands'
assert any(s in get('rebind')['detail'] for s in ('stable local operands','separate a map, pointer or slice read from sibling calls'))
assert get('selected')['path']=='z_print_test.go' and 'non-scalar or named type: []string' in get('selected')['detail']
for name in ('named','results'): get(name)
assert (w/'named-go.log').read_bytes()==b'[method result]\n'
PY
if [[ -n $evidence ]]; then
 mkdir -- "$evidence"
 cp -a -- "$w/original-rust" "$evidence/generated"
 cp -- "$w/"*.stdout "$w/"*-go.log "$w/"*-refusal.json "$evidence/"
 (cd "$evidence"; find . -type f ! -name SHA256SUMS -print0 | sort -z | xargs -0 sha256sum >SHA256SUMS)
fi
cmp "$orig" "$w/original/sorting.go"
printf '%s\n' 'Sorting: unchanged complete command, exact Go/native debug and release stdout, live alias/end-of-arguments read, raw bytes, two admitted slice types, six Go-valid atomic refusals.'
