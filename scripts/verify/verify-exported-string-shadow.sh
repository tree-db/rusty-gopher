#!/usr/bin/env bash
# Go shadowing must work without changing the public raw Rust string exports.
# Optional first argument: the exact compiler predating the leaf symbol fix.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
old=${1:-}
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR
test "$(go env GOVERSION GOOS GOARCH | paste -sd /)" = go1.26.3/linux/amd64
(cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -trimpath -gcflags=example.invalid/go2rust/...=-l -o "$w/gopher" .)
mkdir -p "$w/go" "$w/tools" "$w/home/tmp" "$w/home/cargo"
printf 'module example.org/exported-strings\ngo 1.26.0\n' >"$w/go/go.mod"
cat >"$w/go/public.go" <<'GO'
package publicstrings

const Text = "base\x00\xff"
const Ω string = "\xc3\xa9\x00"
const private = "inline"

func echo(Text string) string { return Text }
func local() string { Text := "local"; return Text }
func result() (Text string) { Text = "result"; return }
func unicodeEcho(Ω string) string { return Ω }
type card struct { label string }
func (Text card) read() string { return Text.label }
func receiver() string { return card{label:"receiver"}.read() }
func Raw() string { return Text }
func unicodeRaw() string { return Ω }
func privateRaw() string { return private }
GO
cat >"$w/go/public_test.go" <<'GO'
package publicstrings
import "testing"
func TestShadow(t *testing.T) {
 if echo("parameter")!="parameter" || local()!="local" || result()!="result" ||
    unicodeEcho("unicode parameter")!="unicode parameter" || receiver()!="receiver" {
  t.Fatal("shadowing did not read the local binding")
 }
 if Raw()!="base\x00\xff" || unicodeRaw()!="\xc3\xa9\x00" || privateRaw()!="inline" {
  t.Fatal("unshadowed constant values changed")
 }
}
GO
(cd "$w/go"; go test -p 1 -buildvcs=false -count=1 -v .) >"$w/go-test"
grep -Fq -- '--- PASS: TestShadow' "$w/go-test"
translate() {
 "$1" translate --source "$w/go" --package . --tests include --postprocess none --out "$w/$2"
}
sys=$(rustc --print sysroot)/bin
for v in cargo rustc rustdoc; do ln -s "$sys/$v" "$w/tools/$v";done
for v in cc gcc as ar ld; do ln -s "$(command -v "$v")" "$w/tools/$v";done
! PATH="$w/tools" command -v go
native() {
 local dir=$1; shift
 env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" CARGO_BUILD_JOBS=1 \
   CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings \
   "$w/tools/cargo" "$@" --manifest-path "$w/$dir/Cargo.toml"
}
if [[ -n "$old" ]];then
 translate "$old" before
 for mode in debug release; do
  flags=(); if [[ "$mode" == release ]];then flags+=(--release);fi
  if native before check --offline --locked --lib "${flags[@]}" >"$w/old-$mode.log" 2>&1;then exit 1;fi
  grep -Fq 'error[E0530]: function parameters cannot shadow constants' "$w/old-$mode.log"
  grep -Fq 'g_Text' "$w/old-$mode.log"
 done
 echo 'Pre-fix: pinned Go passed, but old Rust refused g_Text in both profiles'
fi
translate "$w/gopher" after
sym=$(python3 - "$w/after/go2rust-manifest.json" <<'PY'
import hashlib,json,sys
m=json.load(open(sys.argv[1]))["files"]
print("p_"+hashlib.sha256(m[0]["package"].encode()).hexdigest()[:16])
PY
)
mkdir "$w/after/src/bin"
sed "s/PORTPKG/$sym/g" >"$w/after/src/bin/export_consumer.rs" <<'RS'
use go2rust_output::PORTPKG::{g_Raw,g_Text,u_cea9};
fn main() {
    let text: &'static [u8] = g_Text;
    let unicode: &'static [u8] = u_cea9;
    assert_eq!(text,b"base\x00\xff");
    assert_eq!(unicode,b"\xc3\xa9\x00");
    assert_eq!(g_Raw().bytes(),text);
}
RS
rm -rf "$w/go"
for mode in debug release; do
 flags=(); if [[ "$mode" == release ]];then flags+=(--release);fi
 native after test --offline --locked --lib "${flags[@]}" >"$w/tests-$mode"
 grep -Fq '1 passed; 0 failed' "$w/tests-$mode"
 native after run --offline --locked --quiet --bin export_consumer "${flags[@]}"
done
echo 'PASS: exported ASCII and Unicode strings keep their public Rust ABI and raw bytes; Go parameter, result, receiver and local shadowing all work'
