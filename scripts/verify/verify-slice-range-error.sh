#!/usr/bin/env bash
# Optional first argument: executable from before the slice range boxing fix.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
old=${1:-}
if [[ -n "$old" ]]; then old=$(realpath "$old");test -x "$old";fi
w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings
unset CARGO_TARGET_DIR CARGO_ENCODED_RUSTFLAGS
test "$(go env GOVERSION GOOS GOARCH | paste -sd /)" = go1.26.3/linux/amd64
(cd "$d";go build -trimpath -buildvcs=false -o "$w/new" .)
mkdir "$w/go"
printf 'module example.org/slice-range-error\ngo 1.26.0\n' >"$w/go/go.mod"
cat >"$w/go/range.go" <<'GO'
package ranges
import "strconv"
type Syntax string
func (s Syntax) Error() string { return string(s) }
type Other string
func (s Other) Error() string { return string(s) }
type Offset int64
func (n Offset) Error() string { return strconv.FormatInt(int64(n),10) }
type Custom string
func (s Custom) Error() string {return "custom: "+string(s)}

func Iteration(a []Syntax, seed error) (int,error,string) {
	idx := -1
	last := seed
	for idx,last = range a {}
	text := ""
	for _,concrete := range a {
		text = concrete.Error()
	}
	return idx,last,text
}
func Numeric(a []Offset) error {
	var boxed error
	for _,boxed = range a {}
	return boxed
}
func Blank(a []Custom) int {
	i := -1
	for i,_ = range a {}
	return i
}
func Scalar(s string) (int,rune,int8) {
	i := -1
	var r rune
	for i,r = range s {}
	var j int8
	for j = range 3 {}
	return i,r,j
}
GO
cat >"$w/go/range_test.go" <<'GO'
package ranges
import "testing"
func TestTaggedSliceRange(t *testing.T) {
	i,e,s:=Iteration([]Syntax{"first","\xfflast"},nil)
	x,ok:=e.(Syntax)
	if i!=1 || e!=Syntax("\xfflast") || e==Other("\xfflast") ||
		!ok || x!=Syntax("\xfflast") || s!="\xfflast" {
		t.Fatal("raw slice value, interface identity or iteration tag changed")
	}
	i0,e0,_:=Iteration([]Syntax{""},nil)
	if i0!=0 || e0==nil || e0!=Syntax("") || e0.Error()!="" {
		t.Fatal("concrete zero is a non-nil error interface")
	}
	in,en,sn:=Iteration(nil,nil)
	ie,ee,se:=Iteration([]Syntax{},Other("seed"))
	if in!= -1 || en!=nil || sn!="" || ie!= -1 || ee!=Other("seed") || se!="" {
		t.Fatal("nil/empty slice changed an existing range destination")
	}
	n:=Numeric([]Offset{-7,0})
	if n==nil || n!=Offset(0) || n.Error()!="0" || Blank([]Custom{"a","b"})!=1 {
		t.Fatal("tagged integer or blank destination changed")
	}
	i1,r,j:=Scalar("éA\xff")
	if i1!=3 || r!=0xfffd || j!=2 {
		t.Fatal("plain string or integer range binding changed")
	}
}
GO
gotest() { (cd "$w/go";go test -buildvcs=false -count=1 -gcflags=all=-d=variablemakethreshold=0 .); }
emit() { "$1" translate --source "$w/go" --package . --tests include \
    --postprocess none --append-profile go1.26.3-linux-amd64-v1-heap --out "$w/$2"; }
gotest
if [[ -n "$old" ]];then emit "$old" old;fi
# The fixed-array range port also uses the common destination binder.
# Keep this out of the old slice-only input used for baseline reproduction.
cat >"$w/go/array_test.go" <<'GO'
package ranges
import "testing"
func TestTaggedArrayRange(t *testing.T) {
	var i int
	var e error
	for i,e=range [2]Syntax{"first","\x00\xfflast"} {}
	if i!=1 || e!=Syntax("\x00\xfflast") || e==Other("\x00\xfflast") {
		t.Fatal("array range lost the dynamic error type or bytes")
	}
}
GO
gotest
emit "$w/new" rust
for mode in debug release;do
 flags=();if [[ "$mode" == release ]];then flags+=(--release);fi
 if [[ -n "$old" ]];then
   if (cd "$w/old";cargo test --offline --locked --lib "${flags[@]}") >"$w/old-$mode" 2>&1;then
     echo "old unchecked slice assignment unexpectedly compiled ($mode)" >&2;exit 1
   fi
   printf 'Old compiler %s: ' "$mode"
   grep -m1 'error\[E0308\]: mismatched types' "$w/old-$mode"
   grep -Fq 'struct `Str`' "$w/old-$mode"
 fi
 (cd "$w/rust";cargo test --offline --locked --lib "${flags[@]}")
done

reject() {
    printf 'package ranges\n%s\n' "$2" >"$w/go/rejected.go"
    gotest
    if emit "$w/new" "$1" >"$w/diag" 2>&1;then
        echo "accepted unsupported range: $1" >&2;exit 1
    fi
    grep -Fq "$3" "$w/diag"
    test ! -e "$w/$1"
}
reject custom 'func CustomRange(a []Custom) error {var e error;for _,e=range a{};return e}' \
    'range assignment from unsupported concrete value to Go error'
reject custom-array 'func CustomArrayRange(a [2]Custom) error {var e error;for _,e=range a{};return e}' \
    'range assignment from unsupported concrete value to Go error'
reject named-integer 'func IntegerRange(n Offset) error {var e error;for e=range n{};return e}' \
    'range supports fixed scalar arrays, slices, strings and integer scalars'
echo 'PASS: pinned slice and array ranges preserve tagged identity, zero values and binding rules; out-of-scope shapes refuse before emission'
