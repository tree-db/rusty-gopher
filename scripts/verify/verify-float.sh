#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
(cd "$d";go build -buildvcs=false -trimpath -o "$w/rusty" .)
mkdir -p "$w/go/probe"
printf 'module example.org/float\ngo 1.26.0\n' >"$w/go/go.mod"
cp "$d/oracle/float/core.go" "$w/go/probe/core.go"
cp "$d/oracle/float/go.go" "$w/go/main.go"
(cd "$w/go";go build -buildvcs=false -o "$w/go-run" .)
"$w/go-run" >"$w/go.out"
test "$(wc -l <"$w/go.out")" -eq 21
sed -n '14p' "$w/go.out" | grep -qx '0000000000000000'
"$w/rusty" translate --source "$w/go" --package ./probe --out "$w/rust"
if [[ -d "$d/generated/binary64" ]];then diff -ru "$d/generated/binary64" "$w/rust";fi
p=$(sed -n 's/^pub mod \(p_[a-f0-9]*\);$/\1/p' "$w/rust/src/lib.rs")
mkdir -p "$w/rust/src/bin"
sed "s/PACKAGE/$p/" "$d/oracle/float/rust.rs" >"$w/rust/src/bin/check.rs"
for profile in debug release;do
 flags=();if [[ "$profile" = release ]];then flags=(--release);fi
 cargo build --offline --locked "${flags[@]}" --manifest-path "$w/rust/Cargo.toml" --bin check
 env -i PATH=/usr/bin:/bin "$w/rust/target/$profile/check" >"$w/rust.out"
 cmp "$w/go.out" "$w/rust.out"
done
if GOFLAGS=-trimpath "$w/rusty" translate --source "$w/go" --package ./probe --out "$w/other-profile" >"$w/other" 2>&1;then exit 1;fi
grep -q '"code":"float-profile"' "$w/other"
test ! -e "$w/other-profile"
for case in mapkey cast single format mixed;do
 case "$case" in
 mapkey) content='package bad; func F() {m:=map[float64]int{0:1};_ = m}' ;;
 cast) content='package bad; func F(x float64) int {return int(x)}' ;;
 single) content='package bad; func F(x float32) float32 {return x+x}' ;;
 format) content='package bad; import "fmt";func F(x float64) {fmt.Println(x)}' ;;
 mixed) content='package bad; type N struct{X float64}; func F(x N) struct{X float64} {return x}' ;;
 esac
 mkdir -p "$w/go/$case"
 printf '%s\n' "$content" >"$w/go/$case/core.go"
 (cd "$w/go";go build -buildvcs=false "./$case")
 if "$w/rusty" translate --source "$w/go" --package "./$case" --out "$w/reject-$case" >"$w/reject" 2>&1;then exit 1;fi
 grep -q '"code":"unsupported"' "$w/reject"
 test ! -e "$w/reject-$case"
done
echo 'PASS: 21 binary64 records including signed zero, contraction, floor and NaN class; unsupported forms/profile rejected'

# Exercise the generated target guard without requiring another Rust sysroot:
# make this host fail the architecture predicate, leaving cfg(test) untouched.
wrong_arch() {
 sed -i 's/"x86_64"/"aarch64"/g' "$1/src/lib.rs"
}
expect_restriction() {
 if cargo "$@" >"$w/target.log" 2>&1; then exit 1; fi
 grep -Fq 'Go binary64 profile requires x86_64 Linux' "$w/target.log"
}
wrong_arch "$w/rust"
expect_restriction build --lib --offline --locked --manifest-path "$w/rust/Cargo.toml"

mkdir -p "$w/go/core" "$w/go/helper"
printf 'package core\nfunc One() int { return 1 }\n' >"$w/go/core/core.go"
printf 'package helper\nimport "math"\nfunc Check() bool { x:=1.5; return math.Floor(-x)==-2 }\n' >"$w/go/helper/helper.go"
for mode in external dependency internal; do
 case "$mode" in
 external) code='package core_test; import "testing"; func TestFloat(t *testing.T) { x:=1.5; if x!=1.5 { t.Errorf("float") } }' ;;
 dependency) code='package core_test; import ("testing"; "example.org/float/helper"); func TestFloat(t *testing.T) { if !helper.Check() { t.Errorf("float") } }' ;;
 internal) code='package core; import "testing"; func TestFloat(t *testing.T) { x:=1.5; if x!=1.5 { t.Errorf("float") } }' ;;
 esac
 printf '%s\n' "$code" >"$w/go/core/core_test.go"
 (cd "$w/go";go test -buildvcs=false -count=1 ./core)
 "$w/rusty" translate --source "$w/go" --package ./core --out "$w/$mode"
 grep -Fq '"test_only": true' "$w/$mode/go2rust-float-profile.json"
 args=(--offline --locked --manifest-path "$w/$mode/Cargo.toml")
 cargo test --lib "${args[@]}"
 wrong_arch "$w/$mode"
 cargo build --lib "${args[@]}"
 expect_restriction test --no-run --lib "${args[@]}"
done
"$w/rusty" translate --source "$w/go" --package ./core --tests omit --out "$w/omit"
test ! -e "$w/omit/go2rust-float-profile.json"
cargo build --lib --offline --locked --manifest-path "$w/omit/Cargo.toml"
echo 'PASS: binary64 target guard follows production, internal tests, external tests, and test-only dependencies'
