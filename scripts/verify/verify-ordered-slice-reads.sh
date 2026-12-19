#!/usr/bin/env bash
# Usage: [ORDERED_SLICE_REPLAY_OUT=NEW_DIR] ./verify-ordered-slice-reads.sh [go2rust] [pre-feature-go2rust]
set -euo pipefail
d=$(cd -- "$(dirname "$0")/../.." && pwd -P)
(( $# <= 2 ))
w=$(mktemp -d); w=$(cd -- "$w" && pwd -P); trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w"/{home,tools,tmp,proof}
export GOENV=off GOFLAGS= GOEXPERIMENT= GOTOOLCHAIN=local GOWORK=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1
# Resolve toolchain binaries while an ordinary user's rustup HOME is intact.
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do test -x "$sys/$x"; done
export HOME="$w/home" TMPDIR="$w/tmp" XDG_CONFIG_HOME="$w/home/config"
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
[[ $(go version | awk '{print $3,$4}') == 'go1.26.3 linux/amd64' ]]
[[ $("$sys/rustc" --version | awk '{print $2}') == 1.93.1 ]]
c=${1:-"$w/gopher"}
old=${2:-}
if (( $# == 0 )); then
 (cd -- "$d"; GOGC=25 GOMEMLIMIT=550MiB go build -p 1 -buildvcs=false -trimpath -gcflags=example.invalid/go2rust/...=-l -o "$c" .)
fi
c=$(realpath -e -- "$c"); if [[ -n "$old" ]]; then old=$(realpath -e -- "$old"); fi
source="$d/fixtures/ordered-slice-reads"
oracle="$d/oracle/ordered-slice-reads"
translate() {
 local cp=$1 src=$2 out=$3; shift 3
 "$cp" translate --source "$src" --package . --tests unit-examples --postprocess none --out "$out" "$@"
}
(cd -- "$source"; go test -p 1 -count=1 -buildvcs=false -v .) >"$w/proof/go-tests"
grep -Fq -- '--- PASS: TestAliasedLiveReadAndOwnPackage ' "$w/proof/go-tests"
grep -Fq -- '--- PASS: TestExplicitAndInferredOrderedCalls ' "$w/proof/go-tests"
translate "$c" "$source" "$w/rust"
cp -R "$source" "$w/source-mirror"
translate "$c" "$w/source-mirror" "$w/repeated"
diff -rq "$w/rust" "$w/repeated"

python3 -I - "$source" "$w/rust" <<'PY'
import hashlib, json, re, sys
from pathlib import Path
src, out = map(Path, sys.argv[1:])
manifest=json.loads((out/'go2rust-manifest.json').read_text())
assert {x['go'] for x in manifest['files']}=={'api.go','api_test.go','fakeslices/fake.go'}
for row in manifest['files']:
 assert row['sha256']==hashlib.sha256((src/row['go']).read_bytes()).hexdigest()
 assert (out/row['rust']).is_file()
runtime=(out/'src/go_slices.rs').read_text()
assert runtime.count('data.with_values(')==4
assert not any(x in runtime for x in ('.to_vec(','.clone(','.collect(','.allocate('))
leaf=(out/'src/ported/api.rs').read_text()
assert 'crate::go_slices::binary_search_f64(' in leaf and 'crate::go_slices::is_sorted_f64(' in leaf
assert re.search(r'let _g_ordered_slice = .*?; let _g_ordered_target: i64 = .*?g_changeFirst.*?; crate::go_slices::binary_search', leaf)
stamp=json.loads((out/'go2rust-stdlib-adapters.json').read_text())
assert {'slices.IsSorted (borrowed scalar order)','slices.BinarySearch (borrowed scalar lower bound)'}<=set(stamp['provided'])
PY

mkdir -p "$w/go-original/cmd/probe" "$w/rust/examples"
cp -R "$source/." "$w/go-original/"
cp "$oracle/driver.go.in" "$w/go-original/cmd/probe/main.go"
(cd "$w/go-original"; go build -p 1 -buildvcs=false -trimpath -o "$w/go-probe" ./cmd/probe)
modfile=$(grep -l -F -- '/ported/api.rs' "$w/rust/src/groups/"*/mod.rs)
module=$(basename "$(dirname "$modfile")")
[[ "$module" =~ ^p_[a-f0-9]+$ ]]
sed "s/@MODULE@/$module/g" "$oracle/driver.rs.in" >"$w/rust/examples/oracle.rs"
python3 -I "$oracle/cases.py" >"$w/tape"
test "$(wc -l <"$w/tape")" = 13110
"$w/go-probe" <"$w/tape" >"$w/proof/nominal.go"
test "$(wc -l <"$w/proof/nominal.go")" = 13110
tail -2 "$w/proof/nominal.go" | diff -u <(printf '0 true 2 5\n73 false false\n') -
for x in cargo rustc rustdoc; do ln -s -- "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s -- "$(command -v "$x")" "$w/tools/$x"; done
if PATH="$w/tools" command -v go >/dev/null; then exit 1; fi
native() {
 local crate=$1; shift
 (cd -- "$crate" || exit 1; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/tmp" CARGO_HOME="$w/home/cargo" \
  CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$@")
}
for mode in debug release; do
 flags=(); [[ "$mode" != release ]] || flags=(--release)
 native "$w/rust" cargo test --offline --locked --lib "${flags[@]}" >"$w/proof/native-$mode.log" 2>&1 ||
  { cat "$w/proof/native-$mode.log"; exit 1; }
 grep -Fq '2 passed; 0 failed; 0 ignored' "$w/proof/native-$mode.log"
 native "$w/rust" cargo build --offline --locked --example oracle "${flags[@]}" >"$w/proof/oracle-$mode.log" 2>&1 ||
  { cat "$w/proof/oracle-$mode.log"; exit 1; }
 env -i PATH="$w/tools" "$w/rust/target/$mode/examples/oracle" <"$w/tape" >"$w/proof/nominal.$mode"
 cmp "$w/proof/nominal.go" "$w/proof/nominal.$mode"
done

# A standalone admitted read must not pessimistically guard disjoint
# previously translated helper expressions elsewhere in the same package.
mkdir -p "$w/compat-before" "$w/compat-after"
for side in before after; do
 printf 'module example.org/ordered-compat\n\ngo 1.26\n' >"$w/compat-$side/go.mod"
 cat >"$w/compat-$side/stable.go" <<'GO'
package main
import "fmt"
func ordinary(j int) int { return j+1 }
func fixed(a [2]int) int { return a[0]+ordinary(8) }
func calc(n int) {
 x:=make([]int,n+1)
 for j:=1;j<=n;j++ {
  x[j]=2*j
  fmt.Println(x[j])
  d:=j
  fmt.Println(12/d+ordinary(j))
 }
}
GO
done
# Add the new call in the last source file so unchanged Go token
# positions (including generated Rust loop label IDs) remain unchanged.
cat >"$w/compat-before/main.go" <<'GO'
package main
import "fmt"
func main(){ runExtra(); fmt.Println(fixed([2]int{7,8})); calc(3) }
GO
cp "$w/compat-before/main.go" "$w/compat-after/main.go"
cat >"$w/compat-before/z_adapter.go" <<'GO'
package main
func runExtra() {}
GO
cat >"$w/compat-after/z_adapter.go" <<'GO'
package main
import "slices"
func runExtra(){ _ = slices.IsSorted([]int{1,2}) }
GO
compat_base=$c; if [[ -n "$old" ]]; then compat_base=$old; fi
"$compat_base" translate --source "$w/compat-before" --package . --tests omit --postprocess none --out "$w/compat-old-rust"
"$c" translate --source "$w/compat-after" --package . --tests omit --postprocess none --out "$w/compat-new-rust"
cmp "$w/compat-old-rust/src/ported/stable.rs" "$w/compat-new-rust/src/ported/stable.rs"
(cd -- "$w/compat-after"; go run -p 1 -buildvcs=false .) >"$w/proof/compat-go"
diff -u <(printf '16\n2\n14\n4\n9\n6\n8\n') "$w/proof/compat-go"
for level in debug release; do
 flags=(); [[ "$level" != release ]] || flags=(--release)
 native "$w/compat-new-rust" cargo run --offline --locked "${flags[@]}"   >"$w/proof/compat-$level" 2>"$w/proof/compat-build-$level.log" ||
  { cat -- "$w/proof/compat-build-$level.log"; exit 1; }
 cmp "$w/proof/compat-go" "$w/proof/compat-$level"
done

# The optional historical comparator enables exact first-stop replay.
if [[ -n "$old" ]]; then
# Both the target and auxiliary real-package surfaces are untouched Go
# distribution files. A newly shifted first stop is not a native port.
g=$(go env GOROOT)/src
stock_probe() {
 local compiler=$1 pkg=$2 label=$3 rc=0
 "$compiler" translate --source "$g" --package "./$pkg" --stock-stdlib --tests omit \
  --postprocess none --out "$w/$label" >"$w/proof/$label.log" 2>&1 || rc=$?
 if [[ "$rc" != 2 || -e "$w/$label" || -L "$w/$label" ]]; then
  cat -- "$w/proof/$label.log" >&2
  printf 'Update targeted stock diagnostic scope: %s, status %s\n' "$pkg" "$rc" >&2; exit 1
 fi
}
for pkg in sort go/doc/comment expvar testing/fstest; do
 n=$(tr / _ <<<"$pkg")
 stock_probe "$c" "$pkg" "new-$n"
 if [[ -n "$old" ]]; then
  stock_probe "$old" "$pkg" "old-$n"
  case "$pkg" in
   sort) path=sort/sort.go; line=186 ;;
   go/doc/comment) path=go/doc/comment/parse.go; line=263 ;;
   expvar) path=expvar/expvar.go; line=181 ;;
   testing/fstest) path=testing/fstest/testfs.go; line=78 ;;
  esac
  grep -Fq "\"path\":\"$path\",\"line\":$line," "$w/proof/old-$n.log"
  grep -Fq 'generic function values are not lowered' "$w/proof/old-$n.log"
  if [[ "$pkg" == testing/fstest ]]; then
   cmp "$w/proof/old-$n.log" "$w/proof/new-$n.log"
  elif cmp -s "$w/proof/old-$n.log" "$w/proof/new-$n.log"; then
   echo "Target did not advance: $pkg" >&2; exit 1
  fi
 fi
done
python3 -I - "$w/proof" <<'PY_END'
import json, sys
from pathlib import Path
p=Path(sys.argv[1])
expected={
 'sort':('sort/search.go',58,1,'non-scalar or named type: func(int) bool'),
 'go_doc_comment':('go/doc/comment/html.go',15,2,'embedded or tagged field'),
 'expvar':('expvar/expvar.go',185,18,'generic function values are not lowered'),
 'testing_fstest':('testing/fstest/testfs.go',78,18,'generic function values are not lowered'),
}
for package,(path,line,col,detail) in expected.items():
 got=json.loads((p/f'new-{package}.log').read_text())
 assert got=={'code':'unsupported','path':path,'line':line,'column':col,'detail':detail},got
PY_END

fi

mkdir -p "$w/neg"
printf 'module example.org/ordered-negative\n\ngo 1.26\n' >"$w/neg/go.mod"
refuse() {
 local label=$1 detail=$2 rc=0; shift 2
 rm -f -- "$w/neg/"*.go
 printf '%s\n' "$@" >"$w/neg/main.go"
 (cd -- "$w/neg"; go build -p 1 -buildvcs=false -o "$w/neg-go" .)
 "$c" translate --source "$w/neg" --package . --tests omit --postprocess none --out "$w/negative-$label" \
  >"$w/proof/negative-$label.log" 2>&1 || rc=$?
 if [[ "$rc" != 2 || -e "$w/negative-$label" || -L "$w/negative-$label" ]] ||
    ! grep -Fq -- "$detail" "$w/proof/negative-$label.log"; then
  cat -- "$w/proof/negative-$label.log" >&2; exit 1
 fi
}
base='package main
import "slices"'
refuse named-slice 'requires a direct builtin integer, byte-string or float64 slice' "$base" \
 'type Seq []int
func main(){ _ = slices.IsSorted(Seq{1}) }'
refuse explicit-named-sorted 'requires a direct builtin integer, byte-string or float64 slice' "$base" \
 'type Seq []int
func main(){ _ = slices.IsSorted[[]int](Seq{1}) }'
refuse explicit-named-search 'requires a direct builtin integer, byte-string or float64 slice' "$base" \
 'type Seq []int
func main(){ _,_ = slices.BinarySearch[[]int,int](Seq{1},1) }'
refuse named-element 'requires a direct builtin integer, byte-string or float64 slice' "$base" \
 'type ID int
func main(){ _,_ = slices.BinarySearch([]ID{1}, ID(1)) }'
refuse float32 'requires a direct builtin integer, byte-string or float64 slice' "$base" \
 'func main(){ _ = slices.IsSorted([]float32{1}) }'
refuse function-value 'generic function values are not lowered' "$base" \
 'func main(){ f := slices.BinarySearch[[]int,int]; _,_ = f([]int{1},1) }'
refuse comparator 'generic function values are not lowered' "$base" \
 'func main(){ _,_ = slices.BinarySearchFunc([]int{1},1,func(a,b int)int{return a-b}) }'
refuse target-trap 'ordered slice' 'package main
import ("fmt";"slices")
func target() int { fmt.Println("ordered call reached"); return 1 }
func crash(d int) { _,_ = slices.BinarySearch([]int{10/d},target()) }
func main(){ crash(0) }'
if "$w/neg-go" >"$w/proof/target-go-stdout" 2>"$w/proof/target-go-stderr"; then exit 1; fi
grep -Fxq 'ordered call reached' "$w/proof/target-go-stdout" &&
 grep -Fq 'integer divide by zero' "$w/proof/target-go-stderr" ||
 { cat -- "$w/proof/target-go-stdout" "$w/proof/target-go-stderr" >&2; exit 1; }
refuse enclosing-trap 'ordered slice graph' 'package main
import ("fmt";"slices")
func later(data []int) int {
 fmt.Println("ordered call reached")
 i,_ := slices.BinarySearch(data,1)
 return i
}
func crash(d int) int { return 10/d + later([]int{1,2}) }
func main(){ fmt.Println(crash(0)) }'
if "$w/neg-go" >"$w/proof/enclosing-go-stdout" 2>"$w/proof/enclosing-go-stderr"; then exit 1; fi
grep -Fxq 'ordered call reached' "$w/proof/enclosing-go-stdout" &&
 grep -Fq 'integer divide by zero' "$w/proof/enclosing-go-stderr" ||
 { cat -- "$w/proof/enclosing-go-stdout" "$w/proof/enclosing-go-stderr" >&2; exit 1; }

refuse capacity 'dynamic string-to-byte conversion may expose unmodeled slice capacity in a graph using ordered slice reads' 'package main
import ("fmt";"slices")
func size(s string) int { b:=[]byte(s); b[0]=100; return cap(b) }
func main() { fmt.Println(slices.IsSorted([]int{1,2})); fmt.Println(size("abc")) }'
"$w/neg-go" >"$w/proof/capacity-default-go"
(cd -- "$w/neg"; go run -p 1 -buildvcs=false -gcflags=all=-d=variablemakethreshold=0 .) >"$w/proof/capacity-heap-go"
diff -u <(printf 'true\n32\n') "$w/proof/capacity-default-go"
cmp "$w/proof/capacity-default-go" "$w/proof/capacity-heap-go"
rc=0
"$c" translate --source "$w/neg" --package . --tests omit --postprocess none \
 --append-profile go1.26.3-linux-amd64-v1-heap --out "$w/negative-capacity-heap" \
 >"$w/proof/negative-capacity-heap.log" 2>&1 || rc=$?
[[ "$rc" == 2 && ! -e "$w/negative-capacity-heap" && ! -L "$w/negative-capacity-heap" ]]
grep -Fq 'dynamic string-to-byte conversion may expose unmodeled slice capacity in a graph using ordered slice reads' \
 "$w/proof/negative-capacity-heap.log"

if [[ -n ${ORDERED_SLICE_REPLAY_OUT:-} ]]; then
 mkdir -- "$ORDERED_SLICE_REPLAY_OUT"
 cp -- "$w/proof/"* "$ORDERED_SLICE_REPLAY_OUT/"
 mkdir -- "$ORDERED_SLICE_REPLAY_OUT/generated-rust" "$ORDERED_SLICE_REPLAY_OUT/original-go"
 cp -R -- "$w/rust/src" "$w/rust/examples" "$w/rust/Cargo.toml" "$w/rust/Cargo.lock" \
  "$w/rust"/go2rust-*.json "$ORDERED_SLICE_REPLAY_OUT/generated-rust/"
 cp -R -- "$source/." "$ORDERED_SLICE_REPLAY_OUT/original-go/"
fi
echo 'PASS: 13,110 targeted records per native Rust profile, 2 original fixture tests, live borrow/byte/NaN checks, legacy helper control, capacity witness, eight atomic refusal families'
if [[ -n "$old" ]]; then echo "PASS: three direct stock first stops advanced and fstest earlier scope remains unchanged"; fi
