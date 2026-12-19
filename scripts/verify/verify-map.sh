#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local
(cd "$d"; go build -buildvcs=false -o "$w/go2rust" .)
(cd "$d/fixtures/map"; go test -buildvcs=false ./...; go run -buildvcs=false ./cmd/demo >"$w/go.out")
for dir in rust repeat; do "$w/go2rust" translate --source "$d/fixtures/map" --out "$w/$dir"; done
diff -ru "$w/rust" "$w/repeat"
for profile in debug release;do
 flags=(); if [[ $profile == release ]];then flags+=(--release);fi
 cargo test --locked --offline "${flags[@]}" --manifest-path "$w/rust/Cargo.toml"
 cargo run --locked --offline "${flags[@]}" --manifest-path "$w/rust/Cargo.toml" >"$w/rust.out"
 cmp "$w/go.out" "$w/rust.out"
done
sed -i 's/(v.clone(), true)/(v.clone(), false)/' "$w/rust/src/go_map.rs"
if cargo test --locked --offline --manifest-path "$w/rust/Cargo.toml" >"$w/mutant" 2>&1; then exit 1;fi
grep -q 'TestPresenceAndAlias .*FAILED' "$w/mutant"
mkdir "$w/nil"
cp -a "$d/fixtures/map/." "$w/nil/"
cat >"$w/nil/cmd/demo/main.go" <<'GO'
package main
import "example.org/mapport/ledger"
func main(){var b ledger.Box;ledger.Host(b)[ledger.Key()]=ledger.Hint()}
GO
if (cd "$w/nil"; go run -buildvcs=false ./cmd/demo) >"$w/go-nil" 2>"$w/go-err";then exit 1;fi
"$w/go2rust" translate --source "$w/nil" --out "$w/nil-rs"
if cargo run --locked --offline --manifest-path "$w/nil-rs/Cargo.toml" >"$w/rs-nil" 2>"$w/rs-err"; then exit 1;fi
printf 'host\nkey\nhint\n' >"$w/nil.expected"
cmp "$w/nil.expected" "$w/go-nil"; cmp "$w/nil.expected" "$w/rs-nil"
grep -Fq 'assignment to entry in nil map' "$w/go-err"
grep -Fq 'assignment to entry in nil map' "$w/rs-err"
mkdir "$w/negative"; printf 'module example.org/maprejection\ngo 1.26\n' >"$w/negative/go.mod"
reject(){
 printf '%s\n' "$1" >"$w/negative/main.go"
 (cd "$w/negative"; go test -buildvcs=false ./...)
 if "$w/go2rust" translate --source "$w/negative" --out "$w/invalid" 2>"$w/diag";then exit 1;fi
 grep -Fq "$2" "$w/diag"; test ! -e "$w/invalid"
}
reject 'package negative; func mutate(m map[int]int) int {m[1]=77;return 3};func f(m map[int]int)int{return m[1]+mutate(m)}' 'separate a map, pointer or slice read'
reject 'package negative; func mutate(m map[int]int) int {m[1]=77;return 3};func f(m map[int]int)(int,int){return len(m),mutate(m)}' 'separate a map, pointer or slice read'
reject 'package negative;import "sort";func f(m,other map[int]int){m[sort.Search(1,func(i int) bool{m=other;return true})]=2}' 'cannot rebind a captured variable'
reject 'package negative;func f(m map[int]int){m[1]+=3}' 'only simple map assignment'
reject 'package negative;func f(m map[int]int,a [1]int){for a[0] = range m {}}' 'range bindings must be local identifiers'
echo "PASS: scalar maps, nil vs empty, aliasing and comma-ok, nil-write trace, mutation and order guards"
