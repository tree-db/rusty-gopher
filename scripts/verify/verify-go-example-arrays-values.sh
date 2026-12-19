#!/usr/bin/env bash
# Composition verifier: Arrays and Values originals, shared crate, and Methods smoke.
set -euo pipefail
[[ $# == 2 ]] || { echo 'usage: verify-go-example-arrays-values.sh /path/to/existing-compiler /path/to/pinned-gobyexample' >&2; exit 2; }
c=$(realpath -e -- "$1")
upstream=$(realpath -e -- "$2")
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
export GOENV=off GOWORK=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0
export GOFLAGS= GOEXPERIMENT= GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOMAXPROCS=1
export CARGO_INCREMENTAL=0 CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR RUSTFLAGS
bash "$d/scripts/verify/verify-go-by-example-arrays.sh" "$c" "$upstream/examples/arrays/arrays.go" "$w/arrays-evidence"
diff -ru "$d/generated/go-by-example-arrays" "$w/arrays-evidence/generated"
bash "$d/scripts/verify/verify-go-default-float-print.sh" "$c" "$upstream"
translate() {
  "$c" translate --source "$1" --package . --tests omit --postprocess none --out "$2"
}
translate "$d/upstream/gobyexample-values-0383d41" "$w/values-replay"
diff -ru -x EXPECTED.stdout -x MANIFEST.sha256 "$d/generated/go-example-values" "$w/values-replay"
mkdir "$w/tools" "$w/home" "$w/go" "$w/mixed"
sys=$(rustc --print sysroot)/bin
for tool in cargo rustc rustdoc; do ln -s -- "$sys/$tool" "$w/tools/$tool"; done
for tool in cc gcc as ar ld; do ln -s -- "$(realpath -- "$(command -v "$tool")")" "$w/tools/$tool"; done
if PATH="$w/tools" command -v go >/dev/null; then exit 1; fi
methods="$d/oracle/gobyexample-methods/original"
cmp "$upstream/examples/methods/methods.go" "$methods/methods.go"
printf '%s  %s\n' e45520c211458cfeca1319c01657b537f3bbe23ee6aa2dc6456257b0a9292b27 "$methods/methods.go" | sha256sum -c
translate "$methods" "$w/methods-replay"
diff -ru "$d/generated/gobyexample-methods" "$w/methods-replay"
(cd "$methods"; go run -p 1 -buildvcs=false .) >"$w/methods-go.stdout"
cmp "$d/oracle/gobyexample-methods/receipts/original-go.out" "$w/methods-go.stdout"
for profile in debug release; do
  flags=(); [[ $profile == debug ]] || flags+=(--release)
  env -i PATH="$w/tools" HOME="$w/home" CARGO_HOME="$w/home/cargo" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" run --offline --locked --quiet "${flags[@]}" --manifest-path "$w/methods-replay/Cargo.toml" >"$w/methods-$profile.stdout"
  cmp "$w/methods-go.stdout" "$w/methods-$profile.stdout"
  rm -rf -- "$w/methods-replay/target"
done
method_guard="$d/oracle/gobyexample-methods/controls/grouped-builtin"
(cd "$method_guard"; go run -p 1 -buildvcs=false .) >"$w/method-guard-go.stdout"
printf '5\n3\n' | cmp - "$w/method-guard-go.stdout"
rc=0
translate "$method_guard" "$w/method-guard-refused" >"$w/method-guard-refused.json" 2>&1 || rc=$?
[[ $rc == 2 && ! -e $w/method-guard-refused && ! -L $w/method-guard-refused ]]
python3 -I - "$w/method-guard-refused.json" <<'PYMETHOD'
import json, sys
with open(sys.argv[1]) as f:
    r = json.load(f)
assert r['code']=='unsupported' and r['path']=='main.go' and r['detail']=='parenthesized builtin is not lowered with implicit record value receivers: len', r
PYMETHOD
printf '%s\n' 'Unchanged Methods snapshot, native stdout in both profiles, and grouped-builtin guard verified.'
printf 'module example.invalid/gobyexample/arrayfloat\n\ngo 1.26.3\n' >"$w/go/go.mod"
cat >"$w/go/main.go" <<'GO'
package main

import "fmt"

func main() {
 var a [2][2]int
 i := 1
 a[i][1] = 9
 fmt.Println("array", a)
 fmt.Println("float", float32(0.000244140625), 1.25)
 fmt.Println("row", a[i])
}
GO
(cd "$w/go"; go run -p 1 -buildvcs=false .) >"$w/go.stdout"
translate "$w/go" "$w/rust"
translate "$w/go" "$w/rust-repeat"
diff -ru "$w/rust" "$w/rust-repeat"
leaf="$w/rust/src/ported/main.rs"
for symbol in display_fixed_int_array append_go_shortest_f32 append_go_shortest_f64; do grep -Fq "$symbol" "$leaf"; done
for profile in debug release; do
  flags=(); [[ $profile == debug ]] || flags+=(--release)
  env -i PATH="$w/tools" HOME="$w/home" CARGO_HOME="$w/home/cargo" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" run --offline --locked --quiet "${flags[@]}" --manifest-path "$w/rust/Cargo.toml" >"$w/$profile.stdout"
  cmp "$w/go.stdout" "$w/$profile.stdout"
  rm -rf -- "$w/rust/target"
done
# A mixed package is supported. One Println mixing arrays and floats is not.
cp "$w/go/go.mod" "$w/mixed/go.mod"
sed 's/fmt.Println("row", a\[i\])/fmt.Println(a, 1.25)/' "$w/go/main.go" >"$w/mixed/main.go"
(cd "$w/mixed"; go run -p 1 -buildvcs=false .) >"$w/mixed.stdout"
grep -Fq '[[0 0] [0 9]] 1.25' "$w/mixed.stdout"
rc=0
translate "$w/mixed" "$w/refused" >"$w/refused.json" 2>&1 || rc=$?
[[ $rc == 2 && ! -e $w/refused && ! -L $w/refused ]]
python3 -I - "$w/refused.json" <<'PY'
import json, sys
with open(sys.argv[1]) as f:
    r = json.load(f)
assert r['code']=='unsupported' and r['path']=='main.go' and 'fixed int array Println accepts only builtin integer, boolean and string siblings' in r['detail'], r
PY
sha256sum "$w/go.stdout" "$w/debug.stdout" "$w/release.stdout"
printf '%s\n' 'Unchanged Arrays and Values crate snapshots, same-crate native array/float paths, and unsupported mixed Println verified.'
