#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")" && pwd); w=$(mktemp -d)
trap 'rm -rf "$w"' EXIT
export GOTOOLCHAIN=local GOPROXY=off
(cd "$d"; go build -buildvcs=false -trimpath -o "$w/go2rust" .)
rustc_actual=$(command -v rustc); cargo_actual=$(command -v cargo)
mkdir "$w/runtime"
check(){
  local source=$1 alias=$2 cmd=$3 tests=$4
  local generated="$w/generated-$alias" final="$w/relocated-$alias"
  "$w/go2rust" translate --source "$source" --out "$generated"
  "$w/go2rust" translate --source "$source" --out "$w/repeated-$alias"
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
  mv "$generated" "$final"
  (cd "$source"; go test -buildvcs=false ./...; go build -buildvcs=false -trimpath -o "$w/go-$alias" "$cmd")
  run_empty "$w/go-$alias" "$w/go-$alias.out"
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
for feature in closure goroutine invalid;do
 mkdir "$w/$feature"
 printf 'module example.org/deferred\n\ngo 1.23\n' > "$w/$feature/go.mod"
 case "$feature" in
  closure) printf 'package main\nfunc main(){call:=func(){};call()}\n' > "$w/$feature/main.go";;
  goroutine) printf 'package main\nfunc run(){}\nfunc main(){go run()}\n' > "$w/$feature/main.go";;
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
echo 'PASS: 2 independent programs + renamed/changed input; exact native debug/release, 5 named tests, changed Go assertion fails generated Rust, unsupported inputs rejected without partial workspace'
