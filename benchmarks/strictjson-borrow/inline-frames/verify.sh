#!/usr/bin/env bash
# Differential check of Go JSON v1 and unchanged TreeDB strictjson.
set -euo pipefail
d=$(cd "$(dirname "$0")" && pwd -P); root=$(cd "$d/../../.." && pwd -P)
c=$(realpath "${1:?usage: verify.sh /path/to/go2rust [seed]}")
seed=${2:-0x413}
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOTOOLCHAIN=local CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR
[[ "$(go version | awk '{print $3,$4}')" == "go1.26.3 linux/amd64" ]]
[[ "$(rustc --version | awk '{print $2}')" == "1.93.1" ]]
cp -a "$root/upstream/strictjson" "$w/source"
(cd "$w/source"; sha256sum -c "$root/benchmarks/strictjson-borrow/SHA256SUMS")
cp -a "$w/source" "$w/go"
mkdir -p "$w/go/cmd/compare"
cp "$d/native.go.in" "$w/go/cmd/compare/main.go"
(cd "$w/go"; go build -p 1 -o "$w/go-run" ./cmd/compare)
python3 -IB "$d/corpus.py" "$seed" > "$w/cases"
"$w/go-run" < "$w/cases" > "$w/expected"
"$c" translate --source "$w/source" --tests include --postprocess none --out "$w/rust"
mkdir "$w/rust/src/bin"
cp "$d/native.rs.in" "$w/rust/src/bin/compare.rs"
for m in debug release;do
 flags=(); [[ "$m" == debug ]] || flags+=(--release)
 (cd "$w/rust"; cargo test --offline --locked --quiet "${flags[@]}" && cargo build --offline --locked --quiet "${flags[@]}" --bin compare)
 "$w/rust/target/$m/compare" < "$w/cases" > "$w/$m"
 cmp "$w/expected" "$w/$m"
done
echo "$(wc -l < "$w/cases") paired scenarios for raw and TreeDB validators, per profile."
(cd "$w"; sha256sum cases expected debug release)
