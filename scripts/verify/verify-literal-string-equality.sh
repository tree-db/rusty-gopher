#!/usr/bin/env bash
# Compiler is supplied explicitly; no time thresholds or compiler build.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd -P); f="$d/oracle/literal-string-equality"
c=$(realpath "${1:?usage: verify-literal-string-equality.sh /path/to/go2rust}")
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= CGO_ENABLED=0 GOAMD64=v1 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings
unset CARGO_TARGET_DIR
[[ "$(go version | awk '{print $3,$4}')" == "go1.26.3 linux/amd64" ]]
[[ "$(rustc --version | awk '{print $2}')" == "1.93.1" ]]
mkdir "$w/go"; cp "$f/main.go.in" "$w/go/main.go"; cp "$f/go.mod.in" "$w/go/go.mod"
(cd "$w/go"; go run -p 1 -buildvcs=false .) > "$w/go.trace"
cmp "$f/expected.txt" "$w/go.trace"
"$c" translate --source "$w/go" --package . --tests omit --postprocess none --out "$w/rust"
for mode in debug release;do
 flags=();[[ "$mode" == debug ]] || flags+=(--release)
 (cd "$w/rust";cargo run --quiet --offline --locked "${flags[@]}") > "$w/$mode"
 cmp "$w/go.trace" "$w/$mode"
done
echo 'PASS: byte literals, dynamic fallback, exact once-only effects and short-circuit behavior in both profiles'
