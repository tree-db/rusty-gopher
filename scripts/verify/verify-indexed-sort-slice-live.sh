#!/usr/bin/env bash
# Exercise the real in-place indexed Go callback, not only final sorting.
set -euo pipefail
[[ $# == 3 ]] || { printf 'usage: %s OLD_GO2RUST NEW_GO2RUST FRESH_OUTPUT\n' "$0" >&2; exit 2; }
old="$(realpath -e -- "$1")"
new="$(realpath -e -- "$2")"
mkdir -- "$3"; out="$(realpath -e -- "$3")"
w="$(mktemp -d)"
trap 'rm -rf -- "$w"' EXIT
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOTOOLCHAIN=local GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOMAXPROCS=1 GOPROXY=off GOSUMDB=off GOTELEMETRY=off
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR RUSTFLAGS CARGO_ENCODED_RUSTFLAGS
[[ "$(go env GOVERSION)" == go1.26.3 ]]
[[ "$(rustc --version | awk '{print $2}')" == 1.93.1 ]]
mkdir "$w/src"
printf 'module example.invalid/indexed-sort-live\n\ngo 1.26.3\n' > "$w/src/go.mod"
cat > "$w/src/main.go" <<'GO'
package main
import ("fmt"; s "sort")

type row struct { k int; id int }

func main() {
    // A clipped window and a distinct alias must observe the very same swaps.
    // Each record ID is visible, so ties catch changing Go's pinned PDQ order.
    a := []row{{-1,-1},{3,1},{2,2},{3,3},{1,4},{1,5},{2,6},{1,7},{3,8},{2,9},
        {1,10},{2,11},{2,12},{3,13},{1,14},{1,15},{3,16},{2,17},{1,18},{3,19},
        {2,20},{3,21},{2,22},{1,23},{3,24},{2,25},{1,26},{2,27},{3,28},{-2,-2}}
    v := a[1:29:29]
    alias := a[:]
    s.Slice(v, func(i,j int) bool { return v[i].k<v[j].k })
    for _, x := range alias { fmt.Println(x.k, x.id) }
    var nils []int
    s.Slice(nils, func(i,j int) bool { return nils[i]<nils[j] })
    empty := []int{}
    s.Slice(empty, func(i,j int) bool { return empty[i]<empty[j] })
    single := []int{5}
    s.Slice(single, func(i,j int) bool { return single[i]<single[j] })
    fmt.Println(len(nils),len(empty),single[0])
    b := make([]row, 79)
    b[0] = row{-7,-7}
    b[78] = row{-8,-8}
    for i:=1; i<78; i++ { b[i] = row{(i*37)%9, i} }
    wide := b[1:78:78]
    wideAlias := b[1:78:79]
    s.Slice(wide,func(i,j int)bool {
        if k:=wide[i].k; k!=wide[j].k { return k<wide[j].k }
        return false
    })
    fmt.Println(b[0].id,b[78].id,cap(wide),cap(wideAlias))
    for _,x:=range wideAlias { fmt.Println(x.k,x.id) }
}
GO
(cd "$w/src"; go run -p 1 .) > "$out/go"
[[ "$(wc -l < "$out/go")" == 109 ]]
grep -Fx -- '-1 -1' "$out/go" >/dev/null
grep -Fx -- '-2 -2' "$out/go" >/dev/null
grep -Fx -- '0 0 5' "$out/go" >/dev/null
grep -Fx -- '-7 -8 77 78' "$out/go" >/dev/null
translate(){
  "$1" translate --source "$w/src" --package . --tests omit --postprocess none --out "$2"
}
first=$(grep -n 's.Slice(v,' "$w/src/main.go" | cut -d: -f1)
rc=0; translate "$old" "$w/old" > "$out/old.log" 2>&1 || rc=$?
[[ "$rc" == 2 && ! -e "$w/old" && ! -L "$w/old" ]]
python3 -I -B - "$out/old.log" "$first" <<'PYTHON'
import json, sys
from pathlib import Path
diag=json.loads(Path(sys.argv[1]).read_text())
if (diag.get("code"),diag.get("path"),diag.get("line")) != ("unsupported","main.go",int(sys.argv[2])):
    raise SystemExit(f"unexpected pre-sort compiler refusal: {diag}")
PYTHON
translate "$new" "$out/rust"
translate "$new" "$w/twin"
diff -rq "$out/rust" "$w/twin"
[[ -f "$out/rust/go2rust-go-sort-slice-profile.json" ]]
sys="$(rustc --print sysroot)/bin"
mkdir "$w/tools" "$w/home"
for x in cargo rustc rustdoc; do ln -s -- "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s -- "$(realpath -- "$(command -v "$x")")" "$w/tools/$x"; done
! PATH="$w/tools" command -v go >/dev/null
native(){
  env -i HOME="$w/home" PATH="$w/tools" CARGO_HOME="$w/home/cargo" TMPDIR="$w" \
    CARGO_INCREMENTAL=0 CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_TARGET_DIR="$w/target" RUSTFLAGS=-Awarnings \
    "$w/tools/cargo" run -j1 --locked --offline --quiet --manifest-path "$1/Cargo.toml" "${@:2}"
}
native "$out/rust" > "$out/debug"
native "$out/rust" --release > "$out/release"
cmp "$out/go" "$out/debug"
cmp "$out/go" "$out/release"
# A no-swap mutant must still execute normally, but the original aliased
# caller will observe its unmodified payload rather than Go's live ordering.
python3 -I - "$w/twin" <<'PY'
from pathlib import Path
import sys
root = Path(sys.argv[1])
call = '_g_indexed_sorted.sort_swap(i as usize, j as usize)'
hits = [p for p in root.glob('src/ported/*.rs') if call in p.read_text()]
if len(hits) != 1:
    raise SystemExit("expected one generated caller source")
p = hits[0]
t = p.read_text()
if t.count(call) != 5:
    raise SystemExit("expected exactly five typed SortSlice calls")
p.write_text(t.replace(call, '()', 1))
PY
native "$w/twin" > "$out/mutant"
cmp_status=0
cmp -s "$out/go" "$out/mutant" || cmp_status=$?
case "$cmp_status" in
  0) printf '%s\n' 'no-swap mutant matched the Go oracle' >&2; exit 1;;
  1) :;; # Expected byte difference.
  *) printf 'cannot compare no-swap mutant (cmp status %s)\n' "$cmp_status" >&2; exit "$cmp_status";;
esac
[[ "$(wc -l < "$out/mutant")" == 109 ]]
for kind in alternate effect address offset; do
  case "$kind" in
    alternate) before='b:=a[:]; _=b'; expr='return a[i]<b[j]';;
    effect) before=''; expr='fmt.Println(i); return a[i]<a[j]';;
    address) before='p:=&a; _=p'; expr='return a[i]<a[j]';;
    offset) before=''; expr='return a[i+1]<a[j]';;
  esac
  cat >"$w/src/main.go" <<GO
package main
import ("fmt"; "sort")
func main() {
    a:=[]int{}
    if false {fmt.Println("never")}
    $before
    sort.Slice(a,func(i,j int)bool{$expr})
}
GO
  (cd "$w/src"; go run -p 1 -buildvcs=false .) >"$out/$kind-go"
  rc=0
  translate "$new" "$w/deny-$kind" >"$out/$kind.log" 2>&1 || rc=$?
  [[ "$rc" == 2 && ! -e "$w/deny-$kind" && ! -L "$w/deny-$kind" ]]
  grep -F 'sort.Slice requires a plain local receiver and a bounded read-only comparator over its live indexed elements' "$out/$kind.log" >/dev/null
done
printf '%s\n' 'Index-based sort: exact raw tie order and live offset aliases, nil/empty/singleton, no-swap mutation, and four atomic comparator refusals.'
