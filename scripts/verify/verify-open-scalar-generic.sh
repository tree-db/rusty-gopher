#!/usr/bin/env bash
set -euo pipefail
[[ $# == 2 ]]
root=$(cd "$(dirname "$0")/../.."; pwd -P); c=$(realpath "$1")
o=$2; mkdir "$o"; o=$(realpath "$o")
scratch=$(mktemp -d); trap 'rm -rf -- "$scratch"' EXIT
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR RUSTFLAGS CARGO_ENCODED_RUSTFLAGS
[[ $(go version) == "go version go1.26.3 linux/amd64" ]]
[[ $(rustc --version | awk '{print $2}') == 1.93.1 ]]
goroot=$(go env GOROOT)
(cd "$goroot/src/cmp" && printf '%s  %s\n' \
  9d8e18366a1a20d2a1981b7f6a0fe53362e801d9ca20eeee56d65536124dd91b cmp.go \
  e6b076d02183cec141cd4ede570942623c20e0e5e50604c0b5fea2987a6a2795 cmp_test.go | sha256sum -c)
translate() { "$c" translate --source "$goroot/src" --stock-stdlib --package ./cmp --postprocess none "$@"; }
translate --tests omit --out "$o/cmp-native"
translate --tests omit --out "$scratch/repeated"
diff -rq "$o/cmp-native" "$scratch/repeated"
cp "$root/oracle/public-scalar/go.in" "$scratch/go-witness.go"
go run "$scratch/go-witness.go" >"$o/go-witness.txt"
[[ $(wc -l <"$o/go-witness.txt") == 143 ]]
go test -v -count=1 cmp >"$o/go-original.txt"
mkdir -p "$scratch/external/src" "$scratch/tools" "$scratch/home"
cat >"$scratch/external/Cargo.toml" <<TOML
[package]
name = "external-cmp-consumer"
version = "0.0.0"
edition = "2021"
[dependencies]
go2rust-output = {path = "$o/cmp-native"}
TOML
group=$(python3 -I - "$o/cmp-native/src/lib.rs" <<'PY'
import re,sys
x,=re.findall(r'pub mod (p_[0-9a-f]+)',open(sys.argv[1]).read())
print(x)
PY
)
sed "s/PACKAGE/$group/" "$root/oracle/public-scalar/rust.in" >"$scratch/external/src/main.rs"
sys="$(rustc --print sysroot)/bin"
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$scratch/tools/$x"; done
for x in cc gcc ld as ar; do ln -s "$(command -v "$x")" "$scratch/tools/$x"; done
! PATH="$scratch/tools" command -v go
native() { env -i HOME="$scratch/home" PATH="$scratch/tools" CARGO_HOME="$scratch/home" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$scratch/tools/cargo" "$@"; }
native generate-lockfile --offline --manifest-path "$scratch/external/Cargo.toml"
for mode in debug release; do
 flags=(); [[ $mode != release ]] || flags+=(--release)
 native run --offline --locked --quiet --manifest-path "$scratch/external/Cargo.toml" "${flags[@]}" >"$o/rust-$mode-witness.txt"
 cmp "$o/go-witness.txt" "$o/rust-$mode-witness.txt"
done
cat >"$scratch/external/src/main.rs" <<'RUST'
use go2rust_output::go_public_generic::Comparable;
#[derive(Clone)] struct Impostor;
impl Comparable for Impostor {
    fn go_zero() -> Self { Impostor }
    fn go_eq(&self,_:&Self)->bool { true }
}
fn main() {}
RUST
if native check --offline --locked --manifest-path "$scratch/external/Cargo.toml" >"$o/illegal-impl.txt" 2>&1; then
 echo "downstream arbitrary Comparable incorrectly admitted" >&2; exit 1
fi
grep -F 'Impostor: go_public_generic::sealed::Seal' "$o/illegal-impl.txt"
# These code paths remain honestly separated from the external witness.
# A refusal is recorded, not reclassified as a supported stock test suite.
for root_mode in all or-unit or-example; do
 dst="$scratch/original-$root_mode"; log="$o/rust-$root_mode-translate.log"; rc=0
 if [[ $root_mode == all ]]; then
  translate --tests unit-examples --out "$dst" >"$log" 2>&1 || rc=$?
 elif [[ $root_mode == or-unit ]]; then
  translate --tests unit-examples --omit-unit-root TestCompare --omit-unit-root TestLess --omit-unit-root TestSort --out "$dst" >"$log" 2>&1 || rc=$?
 else
  translate --tests examples --example-root ExampleOr --out "$dst" >"$log" 2>&1 || rc=$?
 fi
 if [[ $rc == 0 ]]; then
  for mode in debug release; do
   flags=(); [[ $mode != release ]] || flags+=(--release)
   native test --offline --locked --lib --manifest-path "$dst/Cargo.toml" "${flags[@]}" >"$o/rust-$root_mode-$mode-tests.txt" 2>&1 || printf '%s native failure, see log\n' "$root_mode"
  done
 else
  [[ $rc == 2 && ! -e "$dst" && ! -L "$dst" ]]
  printf '%s original Rust test selection refused; see log\n' "$root_mode"
 fi
done
for case_name in fixed-tuple variadic-tuple sibling enclosing rebound-scalar rebound-conversion; do
 case_dir="$scratch/reject-$case_name"; mkdir "$case_dir"; cp "$root/oracle/public-scalar/refusals.go.in" "$case_dir/p.go"
 printf '%s\n' 'module example.invalid/refuse' 'go 1.26.3' > "$case_dir/go.mod"
 case "$case_name" in
  fixed-tuple) printf '%s\n' 'func pair()(int,int){return 1,2}' 'func Bad()bool{return Equal[int](pair())}' >>"$case_dir/p.go"; regex='direct arguments|tuple forwarding';;
  variadic-tuple) printf '%s\n' 'func pair()(int,int){return 1,2}' 'func Bad()int{return First[int](pair())}' >>"$case_dir/p.go"; regex='tuple forwarding';;
  sibling) printf '%s\n' '//go:noinline' 'func observe(p *int)int{*p=8;return 8}' 'func Bad(d int)bool{seen:=0;return Equal(10/d,observe(&seen))}' >>"$case_dir/p.go"; regex='potentially trapping operands';;
  enclosing)
   printf '%s\n' '//go:noinline' 'func observe(p *int)int{*p=8;return 8}' 'func Bad(d int,p *int)bool{return (10/d==1)==Equal(observe(p),1)}' >>"$case_dir/p.go"
   cat >"$case_dir/p_test.go" <<'GO'
package refuse
import "testing"
func TestGoEffectBeforeEnclosingTrap(t *testing.T) {
 seen:=0
 defer func(){if recover()==nil || seen!=8 {t.Errorf("expected observable write before division panic, got %d",seen)}}()
 Bad(0,&seen)
}
GO
   regex='potentially trapping operands';;
  rebound-scalar|rebound-conversion)
   sed -i '/^func Equal/i //go:noinline' "$case_dir/p.go"
   printf '%s\n' '//go:noinline' 'func mutate(p *int)int{*p=9;return 9}' 'func Bad()bool{a:=1;return Equal(a,mutate(&a))}' >>"$case_dir/p.go"
   if [[ $case_name == rebound-conversion ]]; then sed -i 's/Equal(a,mutate/Equal(int(a),mutate/' "$case_dir/p.go"; fi
   cat >"$case_dir/p_test.go" <<'GO'
package refuse
import "testing"
func TestGoReadsAfterSibling(t *testing.T) { if !Bad() { t.Fatal("Go did not observe sibling mutation") } }
GO
   # The earlier storage-read order proof may reject this same program first.
   regex='stable unaddressed lexical scalars|separate a map, pointer or slice read from sibling calls into separate statements';;
 esac
 (cd "$case_dir"; go test .) >"$o/go-$case_name.txt"
 rc=0
 "$c" translate --source "$case_dir" --package . --tests omit --postprocess none --out "$scratch/output-$case_name" >"$o/rust-$case_name.txt" 2>&1 || rc=$?
 [[ $rc == 2 && ! -e "$scratch/output-$case_name" && ! -L "$scratch/output-$case_name" ]]
 grep -Eq "$regex" "$o/rust-$case_name.txt"
done
printf 'PASS: 143 independent unchanged cmp Go/external Rust consumer records, deterministic native crate\n'
