#!/usr/bin/env bash
set -euo pipefail
h=$(cd "$(dirname "$0")" && pwd)
repo=$(git -C "$h" rev-parse --show-toplevel)
base=$(git -C "$repo" rev-parse "${1:?previous compiler commit}^{commit}")
candidate=$(git -C "$repo" rev-parse "${2:?candidate compiler commit}^{commit}")
out=${3:?a new output directory}
export GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOFLAGS= GOAMD64=v1 GOEXPERIMENT=
test "$(go env GOVERSION GOOS GOARCH | paste -sd /)" = go1.26.3/linux/amd64
test ! -e "$out"
mkdir -p "$out"
cd "$out"
cp "$h/measure.py" "$h/measure-go-default.py" .
mkdir -p go-src/internal/coverage/slicereader go-src/internal/saferio go-src/cmd/bench bin
{
 printf 'Previous %s / tree %s\n' "$base" "$(git -C "$repo" rev-parse "$base^{tree}")"
 printf 'Candidate %s / tree %s\n' "$candidate" "$(git -C "$repo" rev-parse "$candidate^{tree}")"
 go version
 rustc --version -v
 cargo --version
} | tee build-info.txt
for side in before after;do
 rev=$base
 if [[ "$side" == after ]];then rev=$candidate;fi
 dir="archive/$side"
 mkdir -p "$dir"
 git -C "$repo" archive "$rev" generated/saferio generated/slicereader upstream/go-saferio upstream/go-slicereader | tar -xf - -C "$dir"
 for lib in saferio slicereader;do
  snap="$dir/generated/$lib"
  rust="$lib-$side"
  cp -R "$snap" "$rust"
  mkdir -p "$rust/src/bin"
  name=$(sed -n 's/^pub mod \(p_[a-f0-9]*\);$/\1/p' "$snap/src/lib.rs")
  test -n "$name"
  sed "s/PACKAGE as p/$name as p/" "$h/bench.rs" >"$rust/src/bin/bench.rs"
  printf '\n[features]\nsaferio=[]\nslicereader=[]\ncount_alloc=[]\n' >>"$rust/Cargo.toml"
  suffix=
  if [[ "$side" == after ]];then suffix=-after;fi
  cargo build --offline --locked --release --manifest-path "$rust/Cargo.toml" --bin bench --features "$lib"
  cp "$rust/target/release/bench" "bin/rust-$lib$suffix"
  cargo build --offline --locked --release --manifest-path "$rust/Cargo.toml" --bin bench --features "$lib,count_alloc"
  cp "$rust/target/release/bench" "bin/rust-$lib$suffix-alloc"
  # Besides the driver and two build toggles, compile the exact Git snapshot.
  diff -ru --exclude=target --exclude=Cargo.toml --exclude=bin "$snap" "$rust"
 done
done
diff -ru archive/before/upstream archive/after/upstream
cp archive/before/upstream/go-saferio/*.go go-src/internal/saferio/
cp archive/before/upstream/go-slicereader/*.go go-src/internal/coverage/slicereader/
cp "$h/bench.go.in" go-src/cmd/bench/main.go
printf 'module example.org/rusty-perf\ngo 1.26.0\n' >go-src/go.mod
(cd go-src;go build -buildvcs=false -gcflags=all=-d=variablemakethreshold=0 -o ../bin/go-stock ./cmd/bench)
(cd go-src;go build -buildvcs=false -o ../bin/go-default ./cmd/bench)
