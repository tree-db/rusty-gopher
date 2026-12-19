#!/usr/bin/env bash
# Scope controls plus the unmodified Go 1.26.3 DAG implementation at real depth.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
unset CARGO_TARGET_DIR
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS= CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1
test "$(go env GOVERSION GOOS GOARCH | paste -sd /)" = go1.26.3/linux/amd64
(cd "$d";go build -buildvcs=false -trimpath -o "$w/rusty" .)
p=go1.26.3-linux-amd64-v1-heap
flags=-gcflags=all=-d=variablemakethreshold=0
mkdir -p "$w/local" "$w/stock/internal/dag"
printf 'module example.org/recursive-range\ngo 1.26.0\n' >"$w/local/go.mod"
printf 'module example.org/dag-replay\ngo 1.26.0\n' >"$w/stock/go.mod"
cat >"$w/local/walk.go" <<'GO'
package walk
type ChildList []int
func remember(q []int, marker int, value int) int {
 q[0]++
 at:=q[0]
 q[at]=marker
 return value
}
func LiveWalk(trace []int, initial ChildList) int {
 current:=initial
 total:=0
 var walk func(int,int)
 walk=func(value int, stamp int){
  remember(trace,100+value,0)
  if value==2 {
   current[1]=7
   current=append(current,99)
   current=ChildList{3,4}
   return
  }
  if value<0{return}
  value+=10
  var kids ChildList
  if value==10{kids=current}
  for slot,value:=range kids{
   walk(remember(trace,200+value,value),remember(trace,300+slot,slot))
  }
  remember(trace,400+value+stamp,0)
  total+=value
 }
 walk(0,1)
 walk(8,9)
 walk(-1,9)
 return total
}
func CountVisits(items []int) int {
 count:=0
 var walk func()
 walk=func(){
  count++
  if count!=1{return}
  for range items {walk()}
 }
 walk()
 return count
}
GO
cat >"$w/local/fallback.go" <<'GO'
package walk
func Fallback(depth int) int {
 total:=0
 var walk func(int)
 walk=func(n int){
  if n==0{return}
  parentValue:=n
  for _,child:=range []int{n-1}{walk(child)}
  total+=parentValue
 }
 walk(depth)
 return total
}
GO
cat >"$w/local/walk_test.go" <<'GO'
package walk
import "testing"
func TestRangeContinuation(t *testing.T) {
 initial:=make(ChildList,2,4)
 initial[0],initial[1]=2,5
 trace:=make([]int,14)
 got:=LiveWalk(trace,initial)
 if got!=45 {t.Fatal("parent parameter was shadowed or suffix was skipped")}
 want:=[]int{12,100,202,300,102,207,301,107,418,411,108,427,99,0}
 for i,v:=range want {
  if trace[i]!=v {t.Fatal("wrong ordered child/suffix trace")}
 }
 oldBacking:=initial[:3]
 if oldBacking[1]!=7 || oldBacking[2]!=99 {t.Fatal("lost the old range backing")}
 var nilKids ChildList
 if LiveWalk(make([]int,14),nilKids)!=28 || LiveWalk(make([]int,14),ChildList{})!=28 {
  t.Fatal("nil or empty range must still execute its suffix")
 }
 if CountVisits([]int{1,2,3})!=4 || Fallback(5)!=15 {t.Fatal("arity or legacy fallback changed")}
}
GO
(cd "$w/local";go test -buildvcs=false "$flags" -count=1 .)
"$w/rusty" translate --source "$w/local" --package . --append-profile "$p" --out "$w/local-rust"
grep -Fq 'enum _GoRecursiveFrame' "$w/local-rust/src/ported/walk.rs"
grep -Fq 'fn _g_recursive_local_' "$w/local-rust/src/ported/fallback.rs"
! grep -Fq '_GoRecursiveFrame' "$w/local-rust/src/ported/fallback.rs"
for mode in debug release;do
 args=();[[ $mode == debug ]] || args+=(--release)
 cargo test --offline --locked "${args[@]}" --lib --manifest-path "$w/local-rust/Cargo.toml"
done
# Deliberately skip the first child after every range suspension in a
# compilable mutant; the distinct per-call trace must detect it.
python3 - "$w/local-rust/src/ported/walk.rs" <<'PY'
import pathlib,sys
p=pathlib.Path(sys.argv[1]);s=p.read_text()
old="_g_recursive_index + 1"
assert s.count(old)==2
p.write_text(s.replace(old, "_g_recursive_index + 2", 1))
PY
if cargo test --offline --locked --lib --manifest-path "$w/local-rust/Cargo.toml" >"$w/mutant" 2>&1; then
 echo "bad continuation passed" >&2;exit 1
fi
grep -Fq 'parent parameter was shadowed or suffix was skipped' "$w/mutant"
# Translate only the four byte-for-byte upstream files. The deep driver
# enters through Go's package test, and is never supplied to the transpiler.
stock=$(go env GOROOT)/src/internal/dag
for f in alg.go alg_test.go parse.go parse_test.go;do
 cmp "$stock/$f" "$d/upstream/go-dag/$f"
 cp "$stock/$f" "$w/stock/internal/dag/$f"
done
"$w/rusty" translate --source "$w/stock" --package ./internal/dag --append-profile "$p" --out "$w/deep-rust"
cp "$d/oracle/dag-deep/deep_test.go.in" "$w/stock/internal/dag/probe_test.go"
(cd "$w/stock";go test -c -buildvcs=false "$flags" -o "$w/go-deep" ./internal/dag)
export DAG_DEEP_OUT="$w/go.out"
python3 "$d/oracle/dag-deep/bounded.py" go "$w/go-log" "$w/go-deep" -test.run='^TestDeepTopo$'
sym=$(python3 - "$w/deep-rust/go2rust-manifest.json" <<'PY'
import hashlib,json,sys
files=json.load(open(sys.argv[1]))["files"]
assert len(files)==4
print("p_"+hashlib.sha256(files[0]["package"].encode()).hexdigest()[:16])
PY
)
mkdir "$w/deep-rust/src/bin"
sed "s/PACKAGE as dg/$sym as dg/" "$d/oracle/dag-deep/main.rs" >"$w/deep-rust/src/bin/deep.rs"
grep -Fq 'enum _GoRecursiveFrame' "$w/deep-rust/src/ported/internal/dag/alg.rs"
rm -rf "$w/stock"
for mode in debug release;do
 args=();[[ $mode == debug ]] || args+=(--release)
 cargo build --offline --locked "${args[@]}" --bin deep --manifest-path "$w/deep-rust/Cargo.toml"
 python3 "$d/oracle/dag-deep/bounded.py" "rust-$mode" "$w/$mode.out" "$w/deep-rust/target/$mode/deep"
 cmp "$w/go.out" "$w/$mode.out"
done
test "$(grep -c '^chain' "$w/go.out")" -eq 50000
test "$(grep -c '^branch' "$w/go.out")" -eq 8
echo 'PASS: 50,000-node stock DAG and 8-node branching order under 8 MiB native stack (Go, Rust debug/release); lazy alias/length and bounded fallback controls'
