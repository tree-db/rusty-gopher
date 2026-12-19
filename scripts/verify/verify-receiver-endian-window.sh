#!/usr/bin/env bash
set -euo pipefail
[[ $# == 2 ]] || { echo 'usage: verify-receiver-endian-window.sh OLD NEW' >&2; exit 2; }
root=$(cd "$(dirname "$0")/../.." && pwd -P)
f="$root/oracle/receiver-endian-window"
old=$(realpath "$1"); new=$(realpath "$2")
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
unset GOROOT GOCACHEPROG GODEBUG GOCOMPILEDEBUG GOTMPDIR GOTOOLDIR
if [[ -n ${RG_RECEIVER_ENDIAN_GOCACHEPROG:-} ]]; then export GOCACHEPROG="$RG_RECEIVER_ENDIAN_GOCACHEPROG"; fi
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
[[ $(rustc --version) == 'rustc 1.93.1 '* ]]
for c in "$old" "$new"; do
    m=$(go version -m "$c"); [[ ${m%%$'\n'*} =~ [[:blank:]]go1[.]26[.]3$ ]]
done
mkdir -p "$w/go/cmd/probe"
printf 'module example.invalid/receiverword\n\ngo 1.26.3\n' > "$w/go/go.mod"
cp "$f/word.go.in" "$w/go/word.go"
cp "$f/probe.go.in" "$w/go/cmd/probe/main.go"
(cd "$w/go"; go build -p 1 -buildvcs=false -o "$w/go-oracle" ./cmd/probe)
env -i "$w/go-oracle" > "$w/go.out"
[[ $(wc -l < "$w/go.out") == 48 ]]
for lane in old new; do
    c=$old; if [[ $lane == new ]]; then c=$new; fi
    "$c" translate --source "$w/go" --package . --tests omit --postprocess none --out "$w/$lane"
done
[[ $(grep -c '_g_word_row' "$w/new/src/ported/word.rs") == 6 ]]
! grep -q '_g_word_row' "$w/old/src/ported/word.rs"
for lane in old new; do
    group=$(sed -nE 's/^.*pub mod (p_[a-f0-9]{16});$/\1/p' "$w/$lane/src/lib.rs")
    [[ $group =~ ^p_[a-f0-9]{16}$ ]]
    mkdir "$w/$lane/src/bin"
    sed "s/MODULE/$group/g" "$f/probe.rs.in" > "$w/$lane/src/bin/probe.rs"
done
rm -rf -- "$w/go"
rm -f -- "$w/go-oracle"
r=$(rustc --print sysroot)/bin
mkdir "$w/tools" "$w/home"
for t in cargo rustc rustdoc; do ln -s "$(realpath "$r/$t")" "$w/tools/$t"; done
for t in cc gcc as ar ld; do ln -s "$(realpath "$(command -v "$t")")" "$w/tools/$t"; done
! PATH="$w/tools" command -v go
for lane in old new; do
    for profile in debug release; do
        flags=(); if [[ $profile == release ]]; then flags=(--release); fi
        (cd "$w/$lane"; env -i PATH="$w/tools" HOME="$w/home" CARGO_INCREMENTAL=0 \
            CARGO_PROFILE_DEV_DEBUG=0 CARGO_BUILD_JOBS=1 cargo build -q --locked --offline --bin probe "${flags[@]}")
        env -i "$w/$lane/target/$profile/probe" > "$w/$lane-$profile.out"
        cmp "$w/go.out" "$w/$lane-$profile.out"
    done
done
echo 'PASS: 48 Go/old/new native comparison rows; both endian orders and all widths; live backing and separate receiver/suffix/width trap families'
