#!/usr/bin/env bash
# Optional executable argument: exact pre-fix compiler.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
old=${1:-}
if [[ -n "$old" ]];then old=$(realpath "$old");test -x "$old";fi
w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings
unset CARGO_TARGET_DIR CARGO_ENCODED_RUSTFLAGS
test "$(go env GOVERSION GOOS GOARCH | paste -sd /)" = go1.26.3/linux/amd64
(cd "$d";go build -buildvcs=false -trimpath -o "$w/new" .)
mkdir "$w/go"
printf 'module example.org/recursive-capture-replay\ngo 1.26.0\n' >"$w/go/go.mod"
cat >"$w/go/read.go" <<'GO'
package capture
func Direct() int {
	x := 2
	var rec func(int)
	rec = func(n int) {
		if n > x { rec(n-1) }
	}
	f := func() int { return x }
	rec(4)
	return f()
}

type Limit int
func (n Limit) Get() int { return int(n) }
func Heap() (int, int) {
	x := Limit(2)
	visits := 0
	var rec func(int)
	rec = func(n int) {
		if n <= x.Get() { return }
		for _,child := range []int{n-1} { rec(child) }
		visits++
	}
	f := func() int { return x.Get() }
	rec(7)
	return f(),visits
}

func ReboundBetweenCalls() int {
	threshold := 2
	sum := 0
	var rec func(int)
	rec = func(n int) {
		if n > threshold { rec(n-1) }
		sum += n
	}
	rec(4)
	threshold = 3
	rec(4)
	return sum
}

func SliceHeaderOnly(a []int) int {
	var visit func(int)
	visit = func(n int) {
		if n > len(a) { visit(n-1) }
	}
	readHeader := func() int { return len(a) }
	visit(4)
	return readHeader()
}

func SliceHeap(a []int) (int,int) {
	var visit func(int)
	visit = func(n int) {
		if n == 0 { return }
		for range a[:1] { visit(n-1) }
		// A copied header may modify the same underlying array even if
		// another closure has a shared borrow of the captured header.
		alias := a[:1]
		alias[0]++
	}
	readElem := func() int { return a[0] }
	visit(4)
	return len(a),readElem()
}

func HeaderBetweenCalls(a []int) int {
	total:=0
	var visit func(int)
	visit=func(n int) {
		if n==0 { total+=len(a); return }
		visit(n-1)
	}
	visit(1)
	a=a[1:]
	visit(1)
	return total
}

func DisjointMapCalls(m map[int]int) int {
	var rec func(int)
	rec = func(n int) { if n > len(m) { rec(n-1) } }
	readMap := func() int { return len(m) }
	got := readMap()
	rec(4)
	return got
}
GO
cat >"$w/go/writes.go" <<'GO'
package capture
func ChangeCaptures() (int,int,int) {
	sum := 0
	count := 0
	last := 0
	var rec func(int)
	rec = func(n int) {
		if n <= 0 { return }
		sum,count = sum+n,count+1
		count++
		for _, last = range []int{n*2} {}
		rec(n-1)
	}
	rec(3)
	return sum,count,last
}
type Counter struct { Value int }
func (c *Counter) Advance() { c.Value++ }
func bump(v []int) { v[0]++ }
func SharedBacking() (int,int) {
	items := []int{1}
	alias := items
	p := &Counter{}
	var rec func(int)
	rec = func(n int) {
		if n == 0 { return }
		bump(items)
		p.Advance()
		rec(n-1)
	}
	rec(4)
	return alias[0],p.Value
}
func ChangeHeader(a []int) (int,int,int) {
	alias := a
	var rec func(int)
	rec = func(n int) {
		if n == 0 { return }
		a = a[1:]
		a[0]++
		rec(n-1)
	}
	rec(2)
	return len(a),len(alias),alias[1]+alias[2]
}
GO
cat >"$w/go/read_test.go" <<'GO'
package capture
import "testing"
func TestReadOnlyOverlap(t *testing.T) {
	x,n:=Heap()
	if Direct()!=2 || x!=2 || n!=5 || ReboundBetweenCalls()!=16 {
		t.Fatal("recursion, shared capture or live rebound changed")
	}
}
func TestSliceHeaderOverlap(t *testing.T) {
	x,y:=SliceHeap([]int{1,2,3})
	if SliceHeaderOnly([]int{1,2})!=2 || SliceHeaderOnly(nil)!=0 ||
		x!=3 || y!=5 || HeaderBetweenCalls([]int{1,2,3,4})!=7 ||
		DisjointMapCalls(map[int]int{0:3})!=1 {
		t.Fatal("slice capture changed the header, backing values or lifetime")
	}
}
func TestMutableCaptures(t *testing.T) {
	s,n,k:=ChangeCaptures()
	x,p:=SharedBacking()
	l,orig,val := ChangeHeader([]int{1,2,3,4})
	if s!=6 || n!=6 || k!=2 || x!=5 || p!=4 || l!=2 || orig!=4 || val!=7 {
		t.Fatal("writes or aliased calls changed")
	}
}
GO

(cd "$w/go";go test -buildvcs=false -count=1 -gcflags=all=-d=variablemakethreshold=0 .)
emit() { "$1" translate --source "$w/go" --package . --tests include --postprocess none \
   --append-profile go1.26.3-linux-amd64-v1-heap --out "$w/$2"; }
emit "$w/new" new-rust
if [[ -n "$old" ]];then emit "$old" old-rust;fi
python3 - "$w/new-rust/src/ported/read.rs" "$w/new-rust/src/ported/writes.rs" <<'PY'
import sys
from pathlib import Path
r=Path(sys.argv[1]).read_text()
q=Path(sys.argv[2]).read_text()
direct=r.split('pub fn g_Direct(',1)[1].split('pub fn g_Heap(',1)[0]
heap=r.split('pub fn g_Heap(',1)[1].split('pub fn g_ReboundBetweenCalls(',1)[0]
assert '_g_recursive_ref_0: &i64' in direct and '&*' in direct and '&g_x' in direct
assert '_GoRecursiveFrame' in heap and '_g_recursive_ref_0: &i64' in heap
assert '_g_recursive_ref_1: &mut i64' in heap and '&mut g_visits' in heap
assert all(f'_g_recursive_ref_{i}: &mut i64' in q for i in range(3))
assert '&g_items' in q and '&mut g_p' in q
slice_read=r.split('pub fn g_SliceHeaderOnly(',1)[1].split('pub fn g_SliceHeap(',1)[0]
assert '_g_recursive_ref_0: &crate::go_slice::Slice' in slice_read
assert '&*_g_recursive_ref_0' in slice_read and '&g_a' in slice_read
slice_heap=r.split('pub fn g_SliceHeap(',1)[1].split('pub fn g_DisjointMapCalls(',1)[0]
assert '_g_recursive_ref_0: &crate::go_slice::Slice' in slice_heap and '_GoRecursiveFrame' in slice_heap
assert '_g_recursive_ref_0: &mut crate::go_slice::Slice' in q.split('pub fn g_ChangeHeader(',1)[1]
PY
for mode in debug release;do
 flags=();if [[ "$mode" == release ]];then flags+=(--release);fi
 if [[ -n "$old" ]];then
   if (cd "$w/old-rust";cargo test --offline --locked --lib "${flags[@]}") >"$w/old-$mode" 2>&1;then
     echo "unexpectedly accepted overlapping old exclusive capture: $mode" >&2;exit 1
   fi
   printf 'Old compiler %s: ' "$mode"
   grep -m1 -E 'error\[E0502\]: cannot borrow `g_(a|x)` as mutable' "$w/old-$mode"
 fi
 (cd "$w/new-rust";cargo test --offline --locked --lib "${flags[@]}")
done
# Intentionally keep the existing refusal when two closures would have
# competing borrows of the same mutated capture. This is valid Go.
cat >"$w/go/overlap.go" <<'GO'
package capture
func StillUnsupported() int {
	x := 2
	var rec func(int)
	rec = func(n int) {
		if n > 0 {
			x++
			rec(n-1)
		}
	}
	f := func() int { return x }
	rec(4)
	return f()
}
GO
(cd "$w/go";go test -buildvcs=false -count=1 -gcflags=all=-d=variablemakethreshold=0 .)
if emit "$w/new" rejected >"$w/negative" 2>&1;then
  echo 'accepted a competing capture that requires exclusive storage' >&2;exit 1
fi
grep -Fq 'local inline closure captures a reassigned binding' "$w/negative"
test ! -e "$w/rejected"
# Other aggregate overlaps are not an excuse to emit ill-typed Rust.
# A same-loop use can remain live for its next iteration even when its
# textual call is before the exclusive recursive borrow.
cat >"$w/go/overlap.go" <<'GO'
package capture
func AggregateOverlap(m map[int]int) int {
	var visit func(int)
	visit = func(n int) {
		if n > len(m) { visit(n-1) }
	}
	readMap := func() int { return len(m) }
	total := 0
	for i:=0; i<2; i++ {
		total += readMap()
		visit(4)
	}
	return total
}
GO
(cd "$w/go";go test -buildvcs=false -count=1 -gcflags=all=-d=variablemakethreshold=0 .)
if emit "$w/new" rejected-aggregate >"$w/negative-aggregate" 2>&1;then
  echo 'accepted an unproven aggregate borrow overlap' >&2;exit 1
fi
grep -Fq 'ordinary closure may overlap an exclusive recursive capture borrow' "$w/negative-aggregate"
test ! -e "$w/rejected-aggregate"
cat >"$w/go/overlap.go" <<'GO'
package capture
func TransitiveAggregateOverlap(m map[int]int) int {
	var visit func(int)
	visit=func(n int){if n>len(m){visit(n-1)}}
	a:=func() int {return len(m)}
	b:=func() int {return a()}
	visit(4)
	return b()
}
GO
(cd "$w/go";go test -buildvcs=false -count=1 -gcflags=all=-d=variablemakethreshold=0 .)
if emit "$w/new" rejected-transitive >"$w/negative-transitive" 2>&1;then
  echo 'accepted a live transitive aggregate borrow overlap' >&2;exit 1
fi
grep -Fq 'ordinary closure may overlap an exclusive recursive capture borrow' "$w/negative-transitive"
test ! -e "$w/rejected-transitive"
echo 'PASS: shared scalar and slice-header captures in both lowerings; rebinding, backing writes and disjoint lifetimes preserved'
