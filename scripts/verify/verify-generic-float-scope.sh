#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
(cd "$d"; go build -buildvcs=false -trimpath -o "$w/rusty" .)
mkdir "$w/go"
printf 'module example.org/floatscope\ngo 1.26.0\n' >"$w/go/go.mod"
cat >"$w/go/core.go" <<'GO'
package floatscope

func tag[T int|float64]() bool { var x T; return x == T(0) }
func Public() bool { return tag[int]() }
GO
cat >"$w/go/core_test.go" <<'GO'
package floatscope

import "testing"

func TestGenericFloatScope(t *testing.T) {
 if !tag[float64]() { t.Fatal("wrong specialized value") }
}
GO
if [[ "${1:-}" = records ]]; then
 printf '\ntype hidden[T any] struct{V T}\n' >>"$w/go/core.go"
 cat >>"$w/go/core_test.go" <<'GO'

func TestRecordFloatScope(t *testing.T) {
 var z hidden[float64]
 if z.V != 0 { t.Fatal("nonzero record") }
}
GO
fi
(cd "$w/go"; go test -buildvcs=false -count=1 .)
"$w/rusty" translate --source "$w/go" --out "$w/testonly" --postprocess none
"$w/rusty" translate --source "$w/go" --package . --out "$w/omit" --tests omit --postprocess none
grep -q '"test_only": true' "$w/testonly/go2rust-float-profile.json"
grep -B1 'Go binary64 profile requires' "$w/testonly/src/lib.rs" | grep -Fxq '#[cfg(test)]'
test ! -e "$w/omit/go2rust-float-profile.json"
cargo test --offline --locked --manifest-path "$w/testonly/Cargo.toml"
cargo test --offline --locked --release --manifest-path "$w/testonly/Cargo.toml"
printf '\nfunc PublicFloat() bool {return tag[float64]()}\n' >>"$w/go/core.go"
"$w/rusty" translate --source "$w/go" --out "$w/production" --postprocess none
test -f "$w/production/go2rust-float-profile.json"
! grep -q '"test_only": true' "$w/production/go2rust-float-profile.json"
grep -q 'Go binary64 profile requires' "$w/production/src/lib.rs"
if grep -B1 'Go binary64 profile requires' "$w/production/src/lib.rs" | grep -Fxq '#[cfg(test)]';then exit 1;fi
echo "PASS: test-only float specialization and production control (${1:-function})"
