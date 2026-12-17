#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")" && pwd); w=$(mktemp -d)
trap 'rm -rf "$w"' EXIT
export GOTOOLCHAIN=local GOPROXY=off
(cd "$d"; go build -buildvcs=false -trimpath -o "$w/go2rust" .)
rustc_actual=$(command -v rustc); cargo_actual=$(command -v cargo)
mkdir "$w/runtime"
check(){
  local source=$1 alias=$2 cmd=$3 tests=$4 mode=${5:-fix}
  local generated="$w/generated-$alias" final="$w/relocated-$alias"
  "$w/go2rust" translate --source "$source" --out "$generated" --postprocess "$mode"
  "$w/go2rust" translate --source "$source" --out "$w/repeated-$alias" --postprocess "$mode"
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
  (cd "$source"; go test -buildvcs=false ./...; go build -buildvcs=false -trimpath -o "$w/go-$alias" "$cmd")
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
run_empty(){(cd "$w/runtime"; PATH='' "$1") > "$2" 2>"$2.err";}
check "$d/fixtures/tariff" tariff ./cmd/smoke 2
check "$d/fixtures/route" route ./cmd/route 3
check "$d/fixtures/stock" stock ./cmd/show 2
check "$d/fixtures/tuple" tuple ./cmd/demo 2
check "$d/fixtures/tuple" tuple-raw ./cmd/demo 2 none
check "$d/fixtures/tuple" tuple-check ./cmd/demo 2 check
check "$d/fixtures/tuple" tuple-fmt ./cmd/demo 2 fmt
bash "$d/verify-postprocess.sh" "$w/go2rust" "$d/fixtures/tuple"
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
for feature in closure goroutine pointer embedded invalid;do
 mkdir "$w/$feature"
 printf 'module example.org/deferred\n\ngo 1.23\n' > "$w/$feature/go.mod"
 case "$feature" in
  closure) printf 'package main\nfunc main(){call:=func(){};call()}\n' > "$w/$feature/main.go";;
  goroutine) printf 'package main\nfunc run(){}\nfunc main(){go run()}\n' > "$w/$feature/main.go";;
  pointer) printf 'package main\ntype Ptr struct{ Count *int64 }\nfunc main(){}\n' > "$w/$feature/main.go";;
  embedded) printf 'package main\ntype Count struct{ N int64 }\ntype Box struct{ Count }\nfunc main(){}\n' > "$w/$feature/main.go";;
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
echo 'PASS: 4 independent programs + renamed/changed input; exact native debug/release, 9 distinct named tests, all three changed Go assertions fail generated Rust, unsupported inputs rejected without partial workspace'
