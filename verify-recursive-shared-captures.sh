#!/usr/bin/env bash
# Optional executable argument: exact pre-fix compiler.
set -euo pipefail
d=$(cd "$(dirname "$0")" && pwd)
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
func TestMutableCaptures(t *testing.T) {
	s,n,k:=ChangeCaptures()
	x,p:=SharedBacking()
	if s!=6 || n!=6 || k!=2 || x!=5 || p!=4 {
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
assert '&mut g_items' in q and '&mut g_p' in q
PY
for mode in debug release;do
 flags=();if [[ "$mode" == release ]];then flags+=(--release);fi
 if [[ -n "$old" ]];then
   if (cd "$w/old-rust";cargo test --offline --locked --lib "${flags[@]}") >"$w/old-$mode" 2>&1;then
     echo "unexpectedly accepted overlapping old exclusive capture: $mode" >&2;exit 1
   fi
   printf 'Old compiler %s: ' "$mode"
   grep -m1 'error\[E0502\]: cannot borrow `g_x` as mutable' "$w/old-$mode"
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
echo 'PASS: shared read-only scalar captures in both lowerings; rebinding between calls, live mutations and shared referents unchanged'
