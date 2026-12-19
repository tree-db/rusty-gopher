#!/usr/bin/env bash
set -euo pipefail
[[ $# == 2 ]] || { echo "usage: $0 <before compiler> <after compiler>" >&2; exit 2; }
root=$(cd "$(dirname "$0")/../.." && pwd -P)
d="$root/oracle/rune-only-append"; before=$(realpath -e "$1"); after=$(realpath -e "$2")
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 \
  CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local
export CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 CARGO_BUILD_JOBS=1
unset CARGO_TARGET_DIR
[[ $(go version | awk '{print $3,$4}') == 'go1.26.3 linux/amd64' ]]
[[ $(rustc --version | awk '{print $2}') == '1.93.1' ]]
cp -a "$d/source" "$w/go"
for variant in before after; do
  "${!variant}" translate --source "$w/go" --package . --tests omit --postprocess none \
    --append-profile go1.26.3-linux-amd64-v1-heap --out "$w/$variant"
done
python3 -I "$d/shape.py" "$w/before" "$w/after"
mkdir -p "$w/go/cmd/probe"
cp "$d/go.in" "$w/go/cmd/probe/main.go"
(cd "$w/go"; go run -p 1 -gcflags=all=-d=variablemakethreshold=0 ./cmd/probe) >"$w/go.out"
[[ $(wc -l <"$w/go.out") == 365 ]]
printf '%s  %s\n' b0a9033b194e350b1631fb8e93902b545d9a0eb809123e4c50125123b4b0d8ef "$w/go.out" | sha256sum -c
for variant in before after; do
    r="$w/$variant"
    mod=$(sed -n 's/^.*pub mod \(p_[a-f0-9]*\);$/\1/p' "$r/src/lib.rs")
    [[ $mod =~ ^p_[a-f0-9]+$ ]]
    mkdir -p "$r/src/bin"
    sed "s/MODULE/$mod/" "$d/rust.in" >"$r/src/bin/check.rs"
    for profile in debug release; do
        options=()
        if [[ $profile == release ]]; then options+=(--release); fi
        (cd "$r"; cargo build -q --locked --offline "${options[@]}" --bin check) >"$w/cargo.log" 2>&1 ||
            { cat "$w/cargo.log" >&2; exit 1; }
        env -i PATH=/usr/bin:/bin "$r/target/$profile/check" >"$w/$variant-$profile.out"
        cmp "$w/go.out" "$w/$variant-$profile.out"
    done
done
echo "PASS: 365 exact Go/untouched Rust/optimized Rust records per debug and release; order, aliasing, growth, nil, panic; owned path byte-identical"
