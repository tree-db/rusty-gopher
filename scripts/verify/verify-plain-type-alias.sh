#!/usr/bin/env bash
set -euo pipefail
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
export GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOWORK=off GOTOOLCHAIN=local GOENV=off
export GOFLAGS= GOEXPERIMENT= GOPROXY=off GOSUMDB=off GOMAXPROCS=1
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
test "$(rustc --version | awk '{print $2}')" = 1.93.1
compiler=${1:-"$w/gopher"}
if [[ $# == 0 ]]; then
  (cd -- "$d"; go build -p 1 -trimpath -buildvcs=false -o "$compiler" .)
fi
compiler=$(realpath -- "$compiler")
orig="$(go env GOROOT)/src/internal/types/testdata/fixedbugs/issue26390.go"
printf '%s  %s\n' 58c0661000672adf090b44f1b109c1dd7b6d02f2ea24c11c9e2535b7b37396f5 "$orig" | sha256sum -c
mkdir -- "$w/stock"
cp -- "$orig" "$w/stock/issue26390.go"
printf 'module example.invalid/issue26390\n\ngo 1.26\n' > "$w/stock/go.mod"
(cd -- "$w/stock"; go test -count=1 .)
"$compiler" translate --source "$w/stock" --package . --tests omit --postprocess none --out "$w/stock-rust"
grep -Eq '^pub type g_A = crate::.*::g_T;$' "$w/stock-rust/src/ported/issue26390.rs"
test "$(grep -c 'pub struct ' "$w/stock-rust/src/ported/issue26390.rs")" = 1

cp -a -- "$d/fixtures/plain-type-alias" "$w/go"
(cd -- "$w/go"; go test -count=1 -v ./...) > "$w/go-tests"
test "$(grep -c '^--- PASS:' "$w/go-tests")" = 2
"$compiler" translate --source "$w/go" --package ./consumer --tests unit-examples --postprocess none --out "$w/rust-default"
GODEBUG=gotypesalias=1 "$compiler" translate --source "$w/go" --package ./consumer --tests unit-examples --postprocess none --out "$w/rust-1"
diff -rq "$w/rust-default" "$w/rust-1"
# The poisoned process's Go compatibility mode must fail closed on an
# otherwise qualified graph, not change accepted cases or emitted code.
rc=0
GODEBUG=gotypesalias=0 "$compiler" translate --source "$w/go" --package ./consumer --tests unit-examples --postprocess none --out "$w/rust-0" > "$w/rust-0.log" 2>&1 || rc=$?
[[ "$rc" -eq 2 && ! -e "$w/rust-0" && ! -L "$w/rust-0" ]]
grep -F '"code":"go-alias-profile"' "$w/rust-0.log"
grep -F 'unset GODEBUG=gotypesalias=0 or set gotypesalias=1' "$w/rust-0.log"

# No new profile requirement for a graph with no alias declarations.
mkdir -- "$w/plain"
printf 'module example.invalid/unalias-observer\n\ngo 1.26\n' > "$w/plain/go.mod"
printf 'package plain\nfunc Repeat(n int) int {return n+n}\n' > "$w/plain/p.go"
for ambient in 0 1; do
  GODEBUG="gotypesalias=$ambient" "$compiler" translate --source "$w/plain" --package . --tests omit --postprocess none --out "$w/plain-$ambient"
done
diff -rq "$w/plain-0" "$w/plain-1"
cp -- "$d/oracle/plain-type-alias/probe.go.in" "$w/go/probe.go"
(cd -- "$w/go"; go build -trimpath -buildvcs=false -o "$w/go-probe" ./probe.go)
mkdir -- "$w/rust-1/src/bin"
python3 -I - "$w" "$d" <<'PY'
from pathlib import Path
from hashlib import sha256
import random, sys
w, d = map(Path, sys.argv[1:])
package = 'example.invalid/plain-type-alias/consumer'
m = 'p_' + sha256(package.encode()).hexdigest()[:16]
src = (d/'oracle/plain-type-alias/probe.rs.in').read_text()
(w/'rust-1/src/bin/probe.rs').write_text(src.replace('__PACKAGE__', m))
rng = random.Random(759044)
def u(width, index):
    if index < 8:
        return (0, 1, (1 << width)-1, 1 << (width-1), (1 << width)-2, 1 << (width-1)-1, 255, 256)[index]
    return rng.getrandbits(width)
with (w/'tape').open('w') as f:
    for n in range(4096):
        print(n, *(u(width,n) for width in (32,64,32,16)), file=f)
PY
"$w/go-probe" < "$w/tape" > "$w/go.out"
test "$(wc -l < "$w/go.out")" -eq 4096

# Unsupported valid Go aliases and an effect/trap interleaving must not
# produce partially usable Rust. Check diagnostics, not only nonzero exits.
for case in reference structural generic generic-argument order; do
  mkdir -- "$w/$case"
  printf 'module example.invalid/alias-observer\n\ngo 1.26\n' > "$w/$case/go.mod"
  case $case in
  reference)
    printf 'package sample\ntype R struct { Bytes []byte }; type Alias = R\n' > "$w/$case/p.go"
    want='type alias requires an already selected plain, non-generic named record';;
  structural)
    printf 'package sample\ntype Alias = struct { Field int }\n' > "$w/$case/p.go"
    want='type alias requires an already selected plain, non-generic named record';;
  generic)
    printf 'package sample\ntype R struct { Field int }; type Alias[T any] = R\n' > "$w/$case/p.go"
    want='generic record must be a private named type, not an alias';;
  generic-argument)
    printf 'package sample\ntype R struct { Field int }; type A = R; type table[T any] struct { Data T }; func Make() table[A] { return table[A]{Data: A{Field: 1}} }\n' > "$w/$case/p.go"
    want='generic record type arguments require concrete exact scalars or flat named records';;
  order)
    cat > "$w/$case/p.go" <<'GO'
package sample

type R struct { Field int }
type A = R
func Mark(b []byte) int { b[0] = 7; return 1 }
func BrokenOrder(d int, b []byte) A { return A{Field: 10/d + Mark(b)} }
GO
    cat > "$w/$case/p_test.go" <<'GO'
package sample
import "testing"
func TestActualGoOrder(t *testing.T) {
    b := []byte{0}
    defer func() { if recover() == nil || b[0] != 7 { t.Fatal("Go failed to perform the effect before panic") } }()
    BrokenOrder(0, b)
}
GO
    want='composite literal mixes calls with potentially trapping operands';;
  esac
  (cd -- "$w/$case"; go test -count=1 .)
  for ambient in default 0 1; do
    alias_env=""
    if [[ "$ambient" != default ]]; then alias_env="gotypesalias=$ambient"; fi
    rc=0
    GODEBUG="$alias_env" "$compiler" translate --source "$w/$case" --package . --tests omit --postprocess none --out "$w/refused-$case-$ambient" > "$w/$case-$ambient.log" 2>&1 || rc=$?
    [[ "$rc" -eq 2 && ! -e "$w/refused-$case-$ambient" && ! -L "$w/refused-$case-$ambient" ]]
    if [[ "$ambient" == 0 ]]; then
      grep -F '"code":"go-alias-profile"' "$w/$case-$ambient.log"
    else
      grep -F "$want" "$w/$case-$ambient.log"
    fi
  done
  cmp "$w/$case-default.log" "$w/$case-1.log"
done

sys="$(rustc --print sysroot)/bin"
mkdir -- "$w/tools" "$w/home"
for name in cargo rustc rustdoc; do
  ln -s "$sys/$name" "$w/tools/$name"
done
for name in cc gcc as ar ld; do
  ln -s "$(command -v "$name")" "$w/tools/$name"
done
if PATH="$w/tools" command -v go >/dev/null; then
  echo 'Go on native PATH' >&2; exit 1
fi
rm -rf -- "$w/go" "$w/stock"
native() {
  env -i HOME="$w/home" PATH="$w/tools" CARGO_HOME="$w/home/cargo" CARGO_BUILD_JOBS=1 \
    CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@"
}
for profile in debug release; do
  flags=(); if [[ "$profile" == release ]]; then flags=(--release); fi
  native check --manifest-path "$w/stock-rust/Cargo.toml" --offline --locked --quiet "${flags[@]}"
  native test --manifest-path "$w/rust-1/Cargo.toml" --offline --locked --quiet --lib "${flags[@]}" > "$w/rust-$profile-tests"
  grep -F '2 passed; 0 failed' "$w/rust-$profile-tests"
  native run --manifest-path "$w/rust-1/Cargo.toml" --offline --locked --quiet --bin probe "${flags[@]}" < "$w/tape" > "$w/rust-$profile.out"
  cmp -- "$w/go.out" "$w/rust-$profile.out"
done
echo 'PASS: unchanged Go issue26390; two native units; 4096 exact cross-package observations per profile; five atomic scope refusals; materialized profile enforced only for alias graphs'
