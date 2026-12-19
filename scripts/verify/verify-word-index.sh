#!/usr/bin/env bash
set -euo pipefail
repo=$(cd -- "$(dirname -- "$0")/../.."; pwd -P)
work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT
export GOENV=off GOWORK=off GOFLAGS= GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 CGO_ENABLED=0
export CARGO_INCREMENTAL=0
unset GODEBUG GOEXPERIMENT GOCOMPILEDEBUG
[[ $(go env GOVERSION GOOS GOARCH | paste -sd /) == go1.26.3/linux/amd64 ]]
[[ $(rustc --version | cut -d' ' -f2) == 1.93.1 ]]
compiler=${1:-"$work/go2rust"}
if [[ $# == 0 ]]; then (cd "$repo"; go build -p 1 -buildvcs=false -o "$compiler" .); fi
compiler=$(realpath -e "$compiler")
mkdir -p "$work/src" "$work/tools" "$work/home"
cp -R "$repo/upstream/go-glob-51a8f68/." "$work/src/"
(cd "$work/src"; sha256sum -c "$repo/oracle/go-glob/sources.sha256")
"$compiler" translate --source "$work/src" --package . --tests omit --postprocess none --out "$work/crate"
rm -rf -- "$work/src"
mkdir "$work/crate/tests"
cp "$repo/oracle/byte-window-index-word/differential.rs.in" "$work/crate/tests/word_index.rs"
sys=$(rustc --print sysroot)/bin
for tool in cargo rustc rustdoc; do ln -s "$sys/$tool" "$work/tools/$tool"; done
for tool in cc gcc ar as ld; do ln -s "$(command -v "$tool")" "$work/tools/$tool"; done
if PATH="$work/tools" command -v go >/dev/null; then echo "unexpected Go tool" >&2; exit 1; fi
(
  cd "$work/crate"
  for profile in debug release; do
    args=()
    [[ $profile != release ]] || args+=(--release)
    env -i PATH="$work/tools" HOME="$work/home" CARGO_HOME="$work/home" CARGO_BUILD_JOBS=1 \
      CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings \
      cargo test --offline --test word_index "${args[@]}"
  done
)
