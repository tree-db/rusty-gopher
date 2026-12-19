#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local
test "$(go env GOVERSION)" = go1.26.3
stock=$(go env GOROOT)/src/internal/gover
check() { (cd "$1"; printf '%s\n' \
 '676d41a053ac52e7dbb95c0a6581d17ffe98a1b170f7e826b1a2c2e746186ba5  gover.go' \
 'c1d3c0d4e0c27b363b5b52a870f3e56b09ec7d5ccd4543463722987e9145a2b9  gover_test.go' | sha256sum -c); }
check "$stock";check "$d/upstream/go-gover"
go test -buildvcs=false -count=1 -v internal/gover >"$w/go-list"
test "$(grep -c '^--- PASS: Test' "$w/go-list")" -eq 5
(cd "$d"; go build -buildvcs=false -trimpath -o "$w/rusty" .)
p=internal/gover
mkdir -p "$w/go/$p"
printf 'module example.org/gover-replay\ngo 1.26.0\n' >"$w/go/go.mod"
install -m0644 "$d/upstream/go-gover/"*.go "$w/go/$p/"
for dst in rust repeat; do "$w/rusty" translate --source "$w/go" --package "./$p" --out "$w/$dst";done
diff -ru "$w/rust" "$w/repeat"
if [[ -d "$d/generated/gover-tests" ]];then diff -ru "$d/generated/gover-tests" "$w/rust";fi
python3 - "$w/rust" "$w/go/$p/gover_test.go" <<'PY'
import json,pathlib,re,sys
root=pathlib.Path(sys.argv[1])
s=pathlib.Path(sys.argv[2]).read_text()
tables=dict(re.findall(r'(?m)^var ([a-z]+Tests) = [^\n]+\{\n(.*?)^\}',s,re.S|re.I))
assert {k:len(re.findall(r'(?m)^\s*\{',v)) for k,v in tables.items()}=={
 'compareTests':25,'parseTests':13,'langTests':5,'isLangTests':10,'isValidTests':14
}
m=json.loads((root/'go2rust-manifest.json').read_text())
assert [(x['go'],x['role']) for x in m['files']]==[('internal/gover/gover.go','production'),('internal/gover/gover_test.go','test')]
g=json.loads((root/'go2rust-specializations.json').read_text())
r=json.loads((root/'go2rust-generic-records.json').read_text())
assert len(g)==len(r)==4 and all(x['test_only'] for x in g+r)
b=next(x for x in g if x['function']=='test1' and x['go_type_args']==['string','bool'])
src=(root/'src/ported/internal/gover/gover_test.rs').read_text()
assert src.count(b['rust_symbol'])==3
PY
for profile in debug release;do
 flags=();if [[ "$profile" = release ]];then flags=(--release);fi
 cargo test --offline --locked "${flags[@]}" --manifest-path "$w/rust/Cargo.toml" -- --list >"$w/test-list"
 for n in Compare Parse Lang IsLang IsValid;do test "$(grep -c "::g_Test$n: test" "$w/test-list")" -eq 1;done
 cargo test --offline --locked "${flags[@]}" --manifest-path "$w/rust/Cargo.toml"
done
# Prove the ordinary Rust build really excludes the translated test file.
printf '\ncompile_error!("gover test poison");\n' >>"$w/repeat/src/ported/$p/gover_test.rs"
cargo build --offline --locked --manifest-path "$w/repeat/Cargo.toml"
if cargo test --offline --locked --manifest-path "$w/repeat/Cargo.toml" >"$w/poison" 2>&1;then exit 1;fi
grep -Fq 'gover test poison' "$w/poison"

# Both use test1[string,bool]; swapping only the callback must fail IsValid, not IsLang.
sed -i 's/isValidTests, "IsValid", IsValid)/isValidTests, "IsValid", IsLang)/' "$w/go/$p/gover_test.go"
grep -Fq 'isValidTests, "IsValid", IsLang)' "$w/go/$p/gover_test.go"
if (cd "$w/go";go test -buildvcs=false -count=1 -v "./$p") >"$w/go-bad" 2>&1;then exit 1;fi
test "$(grep -c '^--- FAIL: Test' "$w/go-bad")" -eq 1
grep -q '^--- FAIL: TestIsValid ' "$w/go-bad"
"$w/rusty" translate --source "$w/go" --package "./$p" --out "$w/mutant"
for profile in debug release;do
 flags=();if [[ "$profile" = release ]];then flags=(--release);fi
 if cargo test --offline --locked "${flags[@]}" --manifest-path "$w/mutant/Cargo.toml" >"$w/rust-bad" 2>&1;then exit 1;fi
 grep -q '::g_TestIsValid .*FAILED' "$w/rust-bad"
 grep -Fq '4 passed; 1 failed' "$w/rust-bad"
 grep -Fq 'IsValid(1.21rc2)' "$w/rust-bad"
done
echo 'PASS: all five unchanged Go version tests, 67 fixture rows, 4 generic helper instances, exact callback mutation caught in Go and Rust'
