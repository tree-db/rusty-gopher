#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd); w=$(mktemp -d)
trap 'rm -rf "$w"' EXIT
export GOTOOLCHAIN=local GOPROXY=off
(cd "$d"; go build -buildvcs=false -trimpath -o "$w/go2rust" .)
rustc_actual=$(command -v rustc); cargo_actual=$(command -v cargo)
mkdir "$w/runtime"
check(){
  local source=$1 alias=$2 cmd=$3 tests=$4 mode=${5:-fix} profile=${6:-}
  local profile_args=() go_profile=()
  if [[ -n "$profile" ]];then
   profile_args+=(--append-profile "$profile")
   go_profile+=(-gcflags=all=-d=variablemakethreshold=0)
  fi
  local generated="$w/generated-$alias" final="$w/relocated-$alias"
  "$w/go2rust" translate --source "$source" --out "$generated" --postprocess "$mode" "${profile_args[@]}"
  "$w/go2rust" translate --source "$source" --out "$w/repeated-$alias" --postprocess "$mode" "${profile_args[@]}"
  diff -ru "$generated" "$w/repeated-$alias"
  python3 - "$source" "$generated" "$tests" <<'PY'
import hashlib,json,sys
from pathlib import Path
g,r=map(Path,sys.argv[1:3]);m=json.loads((r/'go2rust-manifest.json').read_text())
found={x['go']:x for x in m['files']}
assert set(found)=={p.relative_to(g).as_posix() for p in g.rglob('*.go')}
assert sum(x['role']=='test' for x in found.values())==1
for k,t in found.items():
 assert t['rust']=='src/ported/'+k[:-3]+'.rs'
 assert hashlib.sha256((g/k).read_bytes()).hexdigest()==t['sha256']
 assert (r/t['rust']).is_file()
assert not list(r.rglob('*.go'))
PY
  if [[ -d "$d/generated/$alias" ]]; then diff -ru "$d/generated/$alias" "$generated";fi
  mv "$generated" "$final"
  (cd "$source"; go test -buildvcs=false "${go_profile[@]}" ./...; go build -buildvcs=false "${go_profile[@]}" -trimpath -o "$w/go-$alias" "$cmd")
  run_empty "$w/go-$alias" "$w/go-$alias.out"
  if [[ -f "$source/expected.stdout" ]]; then cmp "$source/expected.stdout" "$w/go-$alias.out"; fi
  for profile in debug release;do
   local flags=()
   if [[ "$profile" = release ]];then flags+=(--release); fi
   RUSTC="$rustc_actual" "$cargo_actual" test --locked --offline "${flags[@]}" --manifest-path "$final/Cargo.toml" -- --list > "$w/list"
   test "$(grep -c ': test$' "$w/list")" -eq "$tests"
   RUSTC="$rustc_actual" "$cargo_actual" test --locked --offline "${flags[@]}" --manifest-path "$final/Cargo.toml"
   RUSTC="$rustc_actual" "$cargo_actual" build --locked --offline "${flags[@]}" --manifest-path "$final/Cargo.toml"
   run_empty "$final/target/$profile/go2rust-output" "$w/rust-$alias.out"
   cmp "$w/go-$alias.out" "$w/rust-$alias.out"; cmp "$w/go-$alias.out.err" "$w/rust-$alias.out.err"
  done
}
run_empty(){
 python3 - "$1" "$2" "$w/runtime" <<'PYTHON'
import subprocess,sys
from pathlib import Path
exe,out,work=sys.argv[1:]
with Path(out).open("wb") as stdout, Path(out+".err").open("wb") as stderr:
 subprocess.run([exe],cwd=work,env={"PATH":""},stdout=stdout,stderr=stderr,timeout=10,check=True)
PYTHON
}
check "$d/fixtures/tariff" tariff ./cmd/smoke 2
check "$d/fixtures/route" route ./cmd/route 3
check "$d/fixtures/stock" stock ./cmd/show 2
check "$d/fixtures/slice" slice ./cmd/demo 2
check "$d/fixtures/range" range ./cmd/demo 2
check "$d/fixtures/fixed" fixed ./cmd/demo 2
bash "$d/scripts/verify/verify-shifts.sh" "$w/go2rust"
heap=go1.26.3-linux-amd64-v1-heap
check "$d/fixtures/append" append ./cmd/demo 2 fix "$heap"
check "$d/fixtures/append" append-raw ./cmd/demo 2 none "$heap"
check "$d/fixtures/append" append-fmt ./cmd/demo 2 fmt "$heap"
bash "$d/scripts/verify/verify-copy-ownership.sh" "$w/go2rust"
if GOAMD64=v2 "$w/go2rust" translate --append-profile "$heap" --source "$d/fixtures/append" --out "$w/wrong-profile" > "$w/wrong-profile.log" 2>&1;then exit 1;fi
grep -q '"code":"append-profile"' "$w/wrong-profile.log"
test ! -e "$w/wrong-profile"
mkdir "$w/string-spread"
printf 'module example.org/bytespread\n\ngo 1.23\n' > "$w/string-spread/go.mod"
cat >"$w/string-spread/main.go" <<'GO'
package main
import "fmt"
func main(){
 var b []byte
 b=append(b,"Aλ\xff"...)
 for _, x:=range b {fmt.Println(x)}
}
GO
(cd "$w/string-spread";go build -buildvcs=false -gcflags=all=-d=variablemakethreshold=0 -o "$w/string-spread-go" .)
"$w/go2rust" translate --append-profile "$heap" --source "$w/string-spread" --out "$w/string-spread-rust"
"$w/string-spread-go" >"$w/string-spread-go.out"
printf '65\n206\n187\n255\n' | cmp - "$w/string-spread-go.out"
cargo run --quiet --offline --locked --manifest-path "$w/string-spread-rust/Cargo.toml" >"$w/string-spread-rust.out"
cmp "$w/string-spread-go.out" "$w/string-spread-rust.out"

check "$d/fixtures/tuple" tuple ./cmd/demo 2
check "$d/fixtures/tuple" tuple-raw ./cmd/demo 2 none
check "$d/fixtures/tuple" tuple-check ./cmd/demo 2 check
check "$d/fixtures/tuple" tuple-fmt ./cmd/demo 2 fmt
bash "$d/scripts/verify/verify-postprocess.sh" "$w/go2rust" "$d/fixtures/tuple"
cp -a "$d/fixtures/tariff" "$w/renamed"
python3 - "$w/renamed" <<'PY'
import sys
from pathlib import Path
root=Path(sys.argv[1])
for p in root.rglob('*'):
 if not p.is_file():continue
 s=p.read_text().replace('example.net/holdout','example.org/ledger').replace('Score','Estimate').replace('units','thresholds')
 p.write_text(s)
p=root/'cmd/smoke/main.go';p.write_text(p.read_text().replace('i <= 7','i <= 10'))
PY
check "$w/renamed" renamed ./cmd/smoke 2
cp -a "$d/fixtures/tariff" "$w/mutated"
python3 - "$w/mutated/quote/score_test.go" <<'PY'
import sys
from pathlib import Path
p=Path(sys.argv[1]);s=p.read_text(); assert 'got != 7' in s
p.write_text(s.replace('got != 7','got != 8'))
PY
"$w/go2rust" translate --source "$w/mutated" --out "$w/mutated-rust"
if (cd "$w/mutated";go test -buildvcs=false ./...) > "$w/mutated-go.log" 2>&1;then echo 'Go failed to detect changed assertion' >&2; exit 1;fi
if cargo test --locked --offline --manifest-path "$w/mutated-rust/Cargo.toml" > "$w/mutated-rust.log" 2>&1;then echo 'Rust failed to detect changed assertion' >&2;exit 1;fi
grep -q 'FAIL: TestThree' "$w/mutated-go.log"
grep -q 'g_TestThree.*FAILED' "$w/mutated-rust.log"
cp -a "$d/fixtures/stock" "$w/mutated-stock"
sed 's/b.Count != 19/b.Count != 20/' "$w/mutated-stock/lots/ops_test.go" > "$w/changed-stock-test"
mv "$w/changed-stock-test" "$w/mutated-stock/lots/ops_test.go"
"$w/go2rust" translate --source "$w/mutated-stock" --out "$w/mutated-stock-rust"
if (cd "$w/mutated-stock"; go test -buildvcs=false ./...) > "$w/mutated-stock-go.log" 2>&1;then exit 1;fi
if cargo test --locked --offline --manifest-path "$w/mutated-stock-rust/Cargo.toml" > "$w/mutated-stock-rust.log" 2>&1;then exit 1;fi
grep -q 'FAIL: TestCopyAndArgumentValue' "$w/mutated-stock-go.log"
grep -q 'g_TestCopyAndArgumentValue.*FAILED' "$w/mutated-stock-rust.log"
cp -a "$d/fixtures/tuple" "$w/mutated-tuple"
sed 's/c != 7/c != 8/' "$w/mutated-tuple/tally/pair_test.go" > "$w/changed-tuple-test"
mv "$w/changed-tuple-test" "$w/mutated-tuple/tally/pair_test.go"
"$w/go2rust" translate --source "$w/mutated-tuple" --out "$w/mutated-tuple-rust"
if (cd "$w/mutated-tuple"; go test -buildvcs=false ./...) > "$w/mutated-tuple-go.log" 2>&1;then exit 1;fi
if cargo test --locked --offline --manifest-path "$w/mutated-tuple-rust/Cargo.toml" > "$w/mutated-tuple-rust.log" 2>&1;then exit 1;fi
grep -q 'FAIL: TestParallel' "$w/mutated-tuple-go.log"
grep -q 'g_TestParallel.*FAILED' "$w/mutated-tuple-rust.log"
cp -a "$d/fixtures/slice" "$w/mutated-slice"
sed 's/s\[1\] != 43/s[1] != 44/' "$w/mutated-slice/window/view_test.go" > "$w/changed-slice-test"
mv "$w/changed-slice-test" "$w/mutated-slice/window/view_test.go"
"$w/go2rust" translate --source "$w/mutated-slice" --out "$w/mutated-slice-rust"
if (cd "$w/mutated-slice"; go test -buildvcs=false ./...) > "$w/mutated-slice-go.log" 2>&1;then exit 1;fi
if cargo test --locked --offline --manifest-path "$w/mutated-slice-rust/Cargo.toml" > "$w/mutated-slice-rust.log" 2>&1;then exit 1;fi
grep -q 'FAIL: TestSharedHeader' "$w/mutated-slice-go.log"
grep -q 'g_TestSharedHeader.*FAILED' "$w/mutated-slice-rust.log"
cp -a "$d/fixtures/range" "$w/mutated-range"
sed 's/got != 173/got != 174/' "$w/mutated-range/scan/scan_test.go" > "$w/changed-range-test"
mv "$w/changed-range-test" "$w/mutated-range/scan/scan_test.go"
"$w/go2rust" translate --source "$w/mutated-range" --out "$w/mutated-range-rust"
if (cd "$w/mutated-range"; go test -buildvcs=false ./...) > "$w/mutated-range-go.log" 2>&1;then exit 1;fi
if cargo test --locked --offline --manifest-path "$w/mutated-range-rust/Cargo.toml" > "$w/mutated-range-rust.log" 2>&1;then exit 1;fi
grep -q 'FAIL: TestRangeHeader' "$w/mutated-range-go.log"
grep -q 'g_TestRangeHeader.*FAILED' "$w/mutated-range-rust.log"
cp -a "$d/fixtures/append" "$w/mutated-append"
sed 's/cap(shared) != 4/cap(shared) != 5/' "$w/mutated-append/growth/growth_test.go" > "$w/changed-append-test"
mv "$w/changed-append-test" "$w/mutated-append/growth/growth_test.go"
"$w/go2rust" translate --append-profile "$heap" --source "$w/mutated-append" --out "$w/mutated-append-rust"
if (cd "$w/mutated-append"; go test -buildvcs=false -gcflags=all=-d=variablemakethreshold=0 ./...) > "$w/mutated-append-go.log" 2>&1;then exit 1;fi
if cargo test --locked --offline --manifest-path "$w/mutated-append-rust/Cargo.toml" > "$w/mutated-append-rust.log" 2>&1;then exit 1;fi
grep -q 'FAIL: TestAppendOverlapAndDetach' "$w/mutated-append-go.log"
grep -q 'g_TestAppendOverlapAndDetach.*FAILED' "$w/mutated-append-rust.log"
cp -a "$d/fixtures/fixed" "$w/mutated-fixed"
sed 's/L8(1, 7) != -128/L8(1, 7) != -127/' "$w/mutated-fixed/bits/bits_test.go" > "$w/changed-fixed-test"
mv "$w/changed-fixed-test" "$w/mutated-fixed/bits/bits_test.go"
"$w/go2rust" translate --source "$w/mutated-fixed" --out "$w/mutated-fixed-rust"
if (cd "$w/mutated-fixed"; go test -buildvcs=false ./...) > "$w/mutated-fixed-go.log" 2>&1;then exit 1;fi
if cargo test --locked --offline --manifest-path "$w/mutated-fixed-rust/Cargo.toml" > "$w/mutated-fixed-rust.log" 2>&1;then exit 1;fi
grep -q 'FAIL: TestGoShiftWidths' "$w/mutated-fixed-go.log"
grep -q 'g_TestGoShiftWidths.*FAILED' "$w/mutated-fixed-rust.log"
check "$d/fixtures/status" status ./cmd/demo 2
cp -a "$d/fixtures/status" "$w/mutated-status"
sed 's/v != 7/v != 8/' "$w/mutated-status/wire/decode_test.go" > "$w/changed-status-test"
mv "$w/changed-status-test" "$w/mutated-status/wire/decode_test.go"
"$w/go2rust" translate --source "$w/mutated-status" --out "$w/mutated-status-rust"
if (cd "$w/mutated-status"; go test -buildvcs=false ./...) > "$w/mutated-status-go.log" 2>&1;then exit 1;fi
if cargo test --locked --offline --manifest-path "$w/mutated-status-rust/Cargo.toml" > "$w/mutated-status-rust.log" 2>&1;then exit 1;fi
grep -q 'FAIL: TestPartialResults' "$w/mutated-status-go.log"
grep -q 'g_TestPartialResults.*FAILED' "$w/mutated-status-rust.log"
check "$d/fixtures/geometry" geometry ./cmd/demo 2
check "$d/fixtures/inventory" inventory ./cmd/demo 1
cp -a "$d/fixtures/geometry" "$w/mutated-geometry"
sed 's/q.X != 8/q.X != 9/' "$w/mutated-geometry/shape/shape_test.go" > "$w/changed-geometry-test"
mv "$w/changed-geometry-test" "$w/mutated-geometry/shape/shape_test.go"
"$w/go2rust" translate --source "$w/mutated-geometry" --out "$w/mutated-geometry-rust"
if (cd "$w/mutated-geometry";go test -buildvcs=false ./...) > "$w/mutated-geometry-go.log" 2>&1;then exit 1;fi
if cargo test --locked --offline --manifest-path "$w/mutated-geometry-rust/Cargo.toml" > "$w/mutated-geometry-rust.log" 2>&1;then exit 1;fi
grep -q 'FAIL: TestValueReceiver' "$w/mutated-geometry-go.log"
grep -q 'g_TestValueReceiver.*FAILED' "$w/mutated-geometry-rust.log"
for feature in pointer-method implicit-deref promoted-method captured-method method-expression method-error-box typed-nil error-wrap closure goroutine pointer embedded append parallel-index array-slice invalid;do
 mkdir "$w/$feature"
 printf 'module example.org/deferred\n\ngo 1.23\n' > "$w/$feature/go.mod"
 case "$feature" in
  pointer-method) printf 'package main\ntype N struct{X int}\nfunc(n *N)Field()*int{return &n.X}\nfunc main(){n:=N{};_=n.Field()}\n' > "$w/$feature/main.go";;
  implicit-deref) printf 'package main\ntype N struct{X int}\nfunc(n N)Get()int{return n.X}\nfunc main(){n:=N{};_=(&n).Get()}\n' > "$w/$feature/main.go";;
  promoted-method) printf 'package main\ntype N struct{X int}\nfunc(n N)Get()int{return n.X}\ntype W struct{N}\nfunc main(){_=W{}.Get()}\n' > "$w/$feature/main.go";;
  captured-method) printf 'package main\ntype N struct{X int}\nfunc(n N)Get()int{return n.X}\nfunc main(){n:=N{5};f:=n.Get;n.X=7;_=f()}\n' > "$w/$feature/main.go";;
  method-expression) printf 'package main\ntype N struct{X int}\nfunc(n N)Get()int{return n.X}\nfunc main(){_=N.Get(N{})}\n' > "$w/$feature/main.go";;
  method-error-box) printf 'package main\ntype E struct{S string}\nfunc(e E)Error()string{return e.S}\nfunc fail()error{return E{"x"}}\nfunc main(){}\n' > "$w/$feature/main.go";;
  typed-nil) printf 'package main\ntype fault struct{}\nfunc(*fault)Error()string{return ""}\nfunc fail()error{var p *fault;return p}\nfunc main(){}\n' > "$w/$feature/main.go";;
  error-equality) printf 'package main\nimport "errors"\nfunc main(){a,b:=errors.New(""),errors.New("");_=a==b}\n' > "$w/$feature/main.go";;
  error-wrap) printf 'package main\nimport("fmt"; "errors")\nfunc main(){_=fmt.Errorf("bad: %%w",errors.New("x"))}\n' > "$w/$feature/main.go";;
  error-field) printf 'package main\ntype record struct{ Err error }\nfunc main(){}\n' > "$w/$feature/main.go";;
  closure) printf 'package main\nfunc main(){call:=func(){};_=call}\n' > "$w/$feature/main.go";;
  goroutine) printf 'package main\nfunc run(){}\nfunc main(){go run()}\n' > "$w/$feature/main.go";;
  pointer) printf 'package main\ntype Ptr struct{ Count *int64 }\nfunc main(){}\n' > "$w/$feature/main.go";;
  embedded) printf 'package main\ntype Count struct{ N int64 }\ntype Box struct{ Count }\nfunc main(){}\n' > "$w/$feature/main.go";;
  append) printf 'package main\nfunc main(){s:=[]int64{1};s=append(s,2);_=s}\n' > "$w/$feature/main.go";;
  parallel-index) printf 'package main\nfunc main(){s:=[]int64{1,2};i:=0;s[i],i=9,1;_=i}\n' > "$w/$feature/main.go";;
  array-slice) printf 'package main\nfunc main(){a:=[3]int{1};s:=a[:];_=s;a=[3]int{}}\n' > "$w/$feature/main.go";;
  invalid) printf 'package main\nfunc main(){missing()}\n' > "$w/$feature/main.go";;
 esac
 if [[ "$feature" != invalid ]];then (cd "$w/$feature";go test -buildvcs=false ./...);fi
 if "$w/go2rust" translate --source "$w/$feature" --out "$w/reject-$feature" 2>"$w/error-$feature";then exit 1; fi
 test ! -e "$w/reject-$feature"
 if [[ "$feature" != invalid ]];then grep -q '"path":"main.go"' "$w/error-$feature";grep -q '"code":"unsupported"' "$w/error-$feature";fi
done
mkdir "$w/existing";printf sentinel > "$w/existing/keep"
if "$w/go2rust" translate --source "$d/fixtures/tariff" --out "$w/existing";then exit 1;fi
test "$(cat "$w/existing/keep")" = sentinel
echo 'PASS: 11 independent programs + renamed/changed input; exact native debug/release, 22 distinct named tests, all nine changed Go assertions fail generated Rust, unsupported inputs rejected without partial workspace'
