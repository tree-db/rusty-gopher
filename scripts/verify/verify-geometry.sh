#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
root=$(cd "${1:?provide full github.com/twpayne/go-geom@v1.6.1 module path}" && pwd)
w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
pkg=xy/internal/robustdeterminate
(
 cd "$root"
 printf '%s\n' \
  'ccb1051adb3bc112df590b8c56a7b7bc0b17d5017aef9ab4c30b367bd60c16d8  xy/internal/robustdeterminate/robust_determinate.go' \
  '5770ed590292cad8b5b1dc2ea3ef180d9de5713f28958f0c79cfe77ef361e515  xy/internal/robustdeterminate/robust_determinate_test.go' | sha256sum -c
 go test -buildvcs=false -count=1 -run '^TestSignOfDet2x2$' "./$pkg"
)
(cd "$d";go build -buildvcs=false -trimpath -o "$w/rusty" .)
for target in rust repeat; do "$w/rusty" translate --source "$root" --package "./$pkg" --out "$w/$target";done
diff -ru "$w/rust" "$w/repeat"
python3 - "$w/rust/go2rust-manifest.json" <<'PY'
import json,sys
m=json.load(open(sys.argv[1]))
p="xy/internal/robustdeterminate/robust_determinate"
assert [(e['go'],e['rust'],e['role']) for e in m['files']]==[
 (p+".go","src/ported/"+p+".rs","production"),
 (p+"_test.go","src/ported/"+p+"_test.rs","test")
]
assert m["test_only_packages"] == [m["files"][1]["package"]]
PY

# Use a private replay module so the unchanged upstream checkout stays untouched.
mkdir -p "$w/go/$pkg" "$w/go/xy/driver"
printf 'module github.com/twpayne/go-geom\ngo 1.22\n' >"$w/go/go.mod"
cp "$root/$pkg/robust_determinate.go" "$w/go/$pkg/"
cp "$d/oracle/geometry/go.go" "$w/go/xy/driver/main.go"
(cd "$w/go";go build -buildvcs=false -o "$w/reference" ./xy/driver)
python3 "$d/oracle/geometry/cases.py" "$w/input" "$w/exact"
test "$(wc -l <"$w/exact")" -eq 5120
timeout 10 "$w/reference" <"$w/input" >"$w/go.out"
cmp "$w/exact" "$w/go.out"
p=p_$(printf %s github.com/twpayne/go-geom/xy/internal/robustdeterminate | sha256sum | cut -c1-16)
test -n "$p"
mkdir -p "$w/rust/src/bin"
sed "s/PACKAGE/$p/" "$d/oracle/geometry/rust.rs" >"$w/rust/src/bin/oracle.rs"
for profile in debug release;do
 flags=(); if [[ $profile == release ]];then flags=(--release);fi
 cargo test --offline --locked "${flags[@]}" --manifest-path "$w/rust/Cargo.toml" -- --list >"$w/list"
 test "$(grep -c '::g_TestSignOfDet2x2: test' "$w/list")" -eq 1
 cargo test --offline --locked "${flags[@]}" --manifest-path "$w/rust/Cargo.toml"
 cargo build --offline --locked "${flags[@]}" --manifest-path "$w/rust/Cargo.toml" --bin oracle
 env -i PATH=/usr/bin:/bin timeout 10 "$w/rust/target/$profile/oracle" <"$w/input" >"$w/rust.out"
 cmp "$w/go.out" "$w/rust.out"
done
# A perturbed expectation must fail through the original translated test path.
sed -i '0,/g_sign: (0i64)/s//g_sign: (1i64)/' "$w/rust/src/ported/$pkg/robust_determinate_test.rs"
if cargo test --offline --locked --manifest-path "$w/rust/Cargo.toml" --lib >"$w/mutant" 2>&1;then exit 1;fi
grep -q 'g_TestSignOfDet2x2 .*FAILED' "$w/mutant"
grep -q 'failed: expected' "$w/mutant"
echo 'PASS: unchanged external TestSignOfDet2x2, 5,120 Go/Rust/exact-rational comparisons; altered test fails'
