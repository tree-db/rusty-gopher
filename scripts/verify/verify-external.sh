#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local
(cd "$d";go build -buildvcs=false -trimpath -o "$w/rusty" .)
g="$w/go"; mkdir -p "$g"/{core,oracle,shared,expected}
printf 'module example.org/external\ngo 1.23\n' >"$g/go.mod"
cat >"$g/core/core.go" <<'GO'
package core
import "example.org/external/shared"
func Public(x int) int { return shared.Twice(x) + private() }
func private() int { return 1 }
GO
cat >"$g/shared/shared.go" <<'GO'
package shared
func Twice(x int) int { return x*2 }
GO
cat >"$g/expected/expected.go" <<'GO'
package expected
func Offset() int {return 1}
GO
cat >"$g/oracle/oracle.go" <<'GO'
package oracle
import (
 "example.org/external/core"
 "example.org/external/expected"
 "example.org/external/shared"
)
func Check(x int, got int) bool {
 return got==core.Public(x)&&got==shared.Twice(x)+expected.Offset()
}
GO
cat >"$g/core/public_test.go" <<'GO'
//line logical.go:41
package core_test
import (
 "testing"
 "example.org/external/core"
 "example.org/external/oracle"
)
func TestPublic(t *testing.T) {
 if !oracle.Check(5,core.Public(5)) { t.Errorf("wanted %d",11) }
}
GO
(cd "$g";go test -buildvcs=false -count=1 ./core)
"$w/rusty" translate --source "$g" --package ./core --out "$w/rust"
python3 - "$w/rust/go2rust-manifest.json" <<'PY'
import json,sys
m=json.load(open(sys.argv[1]))
assert [e["go"] for e in m["files"]]==["core/core.go","core/public_test.go","expected/expected.go","oracle/oracle.go","shared/shared.go"]
assert m["files"][1]["rust"] == "src/ported/core/public_test.rs"
assert m["files"][1]["role"]=="test"
assert m["test_only_packages"]==["example.org/external/core_test [example.org/external/core.test]","example.org/external/expected","example.org/external/oracle"]
PY
cargo build --offline --locked --manifest-path "$w/rust/Cargo.toml"
cargo test --offline --locked --manifest-path "$w/rust/Cargo.toml"
cargo test --offline --locked --release --manifest-path "$w/rust/Cargo.toml"
for leaf in core/public_test expected/expected oracle/oracle; do
 path="$w/rust/src/ported/$leaf.rs"
 cp "$path" "$w/clean.rs"
 printf '\ncompile_error!("test module sentinel");\n' >>"$path"
 cargo build --offline --locked --manifest-path "$w/rust/Cargo.toml"
 if cargo test --offline --locked --manifest-path "$w/rust/Cargo.toml" >"$w/test-only.log" 2>&1; then exit 1; fi
 grep -Fq 'test module sentinel' "$w/test-only.log"
 mv "$w/clean.rs" "$path"
done
"$w/rusty" translate --source "$g" --package ./core --tests omit --out "$w/omit"
test ! -e "$w/omit/src/ported/core/public_test.rs"
test ! -e "$w/omit/src/ported/expected"
for flag in unit whole; do
 args=(); if [[ "$flag" = unit ]];then args=(--package ./core --tests unit --test-file public_test.go);fi
 if "$w/rusty" translate --source "$g" "${args[@]}" --out "$w/$flag" >"$w/$flag.log" 2>&1;then exit 1;fi
 grep -q 'external tests require' "$w/$flag.log"
 test ! -e "$w/$flag"
done
cp "$g/core/public_test.go" "$w/clean.go"
printf 'package core\nfunc VisibleOnlyForTests() int {return private()}\n' >"$g/core/export_test.go"
sed -i 's/if !oracle.Check/if core.VisibleOnlyForTests() != 1 || !oracle.Check/' "$g/core/public_test.go"
(cd "$g";go test -buildvcs=false -count=1 ./core)
if "$w/rusty" translate --source "$g" --package ./core --out "$w/mixed" >"$w/mixed.log" 2>&1;then exit 1;fi
grep -Fq 'unsupported rebuilt Go test dependency: example.org/external/oracle [example.org/external/core.test]' "$w/mixed.log"
test ! -e "$w/mixed"
rm "$g/core/export_test.go"
sed 's/if !oracle.Check/if core.private() != 1 || !oracle.Check/' "$w/clean.go" >"$g/core/public_test.go"
if "$w/rusty" translate --source "$g" --package ./core --out "$w/private" >"$w/private.log" 2>&1;then exit 1;fi
grep -q 'private' "$w/private.log"
test ! -e "$w/private"
{ printf '//go:debug panicnil=1\n'; cat "$w/clean.go"; } >"$g/core/public_test.go"
(cd "$g";go test -buildvcs=false -count=1 ./core)
if "$w/rusty" translate --source "$g" --package ./core --out "$w/directive" >"$w/directive.log" 2>&1;then exit 1;fi
grep -q 'external Go compiler directive is not lowered' "$w/directive.log"
test ! -e "$w/directive"
echo 'PASS: external and test-only dependency modules excluded from ordinary Rust build; physical paths and Go visibility retained'
