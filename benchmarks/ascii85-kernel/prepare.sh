#!/usr/bin/env bash
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
repo=$(git -C "$here" rev-parse --show-toplevel)
prior=$(git -C "$repo" rev-parse "${1:?qualified archive commit}^{commit}")
candidate=$(git -C "$repo" rev-parse "${2:?optimized commit}^{commit}")
out=${3:?new output directory}
export GOTOOLCHAIN=local GOWORK=off GOAMD64=v1 GOFLAGS= GOEXPERIMENT= GOPROXY=off
test "$(go env GOVERSION GOOS GOARCH | paste -sd /)" = go1.26.3/linux/amd64
test ! -e "$out"
mkdir -p "$out"
cd "$out"
mkdir -p bin go/encoding/ascii85 go/cmd/bench
cp "$here/measure.py" .
for mode in base-full pure-store;do
 hash=$prior; if [[ $mode == pure-store ]];then hash=$candidate;fi
 printf '%s %s tree %s\n' "$mode" "$hash" "$(git -C "$repo" rev-parse "$hash^{tree}")"
 mkdir "$mode-archive"
 git -C "$repo" archive "$hash" generated/ascii85 upstream/go-ascii85 | tar -xf - -C "$mode-archive"
 cp -R "$mode-archive/generated/ascii85" "$mode"
 pkg=$(sed -n 's/^pub mod \(p_[a-f0-9]*\);$/\1/p' "$mode/src/lib.rs")
 test -n "$pkg"
 mkdir -p "$mode/src/bin"
 sed "s/PACKAGE as a/$pkg as a/" "$here/bench.rs" >"$mode/src/bin/bench.rs"
 printf '\n[features]\nalloc=[]\n' >>"$mode/Cargo.toml"
 diff -ru --exclude=bin --exclude=Cargo.toml "$mode-archive/generated/ascii85" "$mode"
 cargo build --offline --locked --release --manifest-path "$mode/Cargo.toml" --bin bench
 cp "$mode/target/release/bench" "bin/$mode"
 cargo build --offline --locked --release --manifest-path "$mode/Cargo.toml" --features alloc --bin bench
 cp "$mode/target/release/bench" "bin/$mode-alloc"
done
diff -ru base-full-archive/upstream pure-store-archive/upstream
cp base-full-archive/upstream/go-ascii85/*.go go/encoding/ascii85/
cp "$here/bench.go.in" go/cmd/bench/main.go
printf 'module example.org/ascii85-replay\ngo 1.26.0\n' >go/go.mod
(cd go;go build -buildvcs=false -gcflags=all=-d=variablemakethreshold=0 -o ../bin/go ./cmd/bench)
printf 'Toolchain:\n';go version;rustc --version
