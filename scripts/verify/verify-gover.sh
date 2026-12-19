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
check "$stock"; check "$d/upstream/go-gover"
go test -buildvcs=false -count=1 internal/gover
(cd "$d"; go build -buildvcs=false -trimpath -o "$w/rusty" .)
mkdir -p "$w/go/internal/gover" "$w/go/driver"
printf 'module example.org/gover-replay\ngo 1.26.0\n' >"$w/go/go.mod"
cpp="$d/upstream/go-gover"
install -m0644 "$cpp/"*.go "$w/go/internal/gover/"
for dst in rust repeat; do "$w/rusty" translate --source "$w/go" --package ./internal/gover --tests omit --out "$w/$dst";done
diff -ru "$w/rust" "$w/repeat"
if [[ -d "$d/generated/gover" ]];then diff -ru "$d/generated/gover" "$w/rust";fi
grep -Fq 'internal/gover/gover_test.go' "$w/rust/go2rust-manifest.json"
test ! -e "$w/rust/src/ported/internal/gover/gover_test.rs"
cp "$d/oracle/gover/go.go" "$w/go/driver/main.go"
(cd "$w/go"; go build -buildvcs=false -o "$w/oracle-go" ./driver)
python3 "$d/oracle/gover/cases.py" >"$w/in"
"$w/oracle-go" <"$w/in" >"$w/go.out"
test "$(wc -l <"$w/go.out")" -eq 4580
p=$(sed -n 's/^pub mod \(p_[a-f0-9]*\);$/\1/p' "$w/rust/src/lib.rs")
mkdir -p "$w/rust/src/bin"
sed "s/PACKAGE/$p/" "$d/oracle/gover/rust.rs" >"$w/rust/src/bin/oracle.rs"
for mode in debug release;do
 flags=();if [[ "$mode" = release ]];then flags=(--release);fi
 cargo build --offline --locked "${flags[@]}" --manifest-path "$w/rust/Cargo.toml" --bin oracle
 env -i PATH=/usr/bin:/bin "$w/rust/target/$mode/oracle" <"$w/in" >"$w/rust.out"
 cmp "$w/go.out" "$w/rust.out"
done
sed -i 's/std::cmp::Ordering::Less => -1i64/std::cmp::Ordering::Less => 1i64/' "$w/rust/src/ported/internal/gover/gover.rs"
grep -Fq 'Ordering::Less => 1i64' "$w/rust/src/ported/internal/gover/gover.rs"
cargo build --offline --locked --manifest-path "$w/rust/Cargo.toml" --bin oracle
"$w/rust/target/debug/oracle" <"$w/in" >"$w/bad.out"
if cmp -s "$w/go.out" "$w/bad.out";then exit 1;fi
echo 'PASS: unchanged Go version parser production; original Go unit tests pass in Go; 4,580 native Rust differential cases and comparison mutation detected'
