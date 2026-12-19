#!/usr/bin/env bash
set -euo pipefail
[[ $# == 2 ]]
root=$(cd "$(dirname "$0")/../..";pwd)
compiler=$(realpath "$1")
mkdir "$2";o=$(realpath "$2"); s=$(mktemp -d);trap 'rm -rf -- "$s"' EXIT
export GOENV=off GOFLAGS= GOWORK=off GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 GOMAXPROCS=1 CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOTELEMETRY=off
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR CARGO_ENCODED_RUSTFLAGS RUSTFLAGS
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
[[ $(rustc --version|awk '{print $2}') == 1.93.1 ]]
goroot=$(go env GOROOT)
(cd "$goroot/src/mime/quotedprintable";sha256sum -c "$root/oracle/native-byte-trim/mime-source.sha256")
"$compiler" translate --stock-stdlib --source "$goroot/src" --package ./mime/quotedprintable --tests omit --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$o/generated"
"$compiler" translate --stock-stdlib --source "$goroot/src" --package ./mime/quotedprintable --tests omit --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$s/repeated"
diff -rq "$o/generated" "$s/repeated"
oracle="$root/oracle/native-mime-production"
cp "$oracle/reader-writer.go.in" "$s/reference.go"
go build -p 1 -ldflags="-s -w" -o "$s/go-reference" "$s/reference.go"
python3 -I "$oracle/input.py" "$o/input.tsv"
"$s/go-reference" <"$o/input.tsv" >"$o/go.stdout"
[[ $(wc -l <"$o/go.stdout") == 153 ]]
printf '%s  %s\n' 8b9675929a8160e393761a3f83e52f470ced5d930044161f5ad5ed72ebdd85b0 "$o/go.stdout"|sha256sum -c
mkdir -p "$s/consumer/src" "$s/tools" "$s/home"
cat >"$s/consumer/Cargo.toml" <<EOF
[package]
name = "quotedprintable-native-replay"
version = "0.0.0"
edition = "2021"
[dependencies]
go2rust-output = {path = "$o/generated"}
EOF
group=$(sed -n 's/.*pub mod \(p_[0-9a-f]*\);/\1/p' "$o/generated/src/lib.rs")
[[ $group =~ ^p_[a-f0-9]{16}$ ]]
sed "s/PACKAGE_GROUP/$group/" "$oracle/reader-writer.rs.in" >"$s/consumer/src/main.rs"
sys=$(rustc --print sysroot)/bin
for n in cargo rustc rustdoc;do ln -s "$sys/$n" "$s/tools/$n";done
for n in cc gcc ld as ar;do ln -s "$(command -v "$n")" "$s/tools/$n";done
! PATH="$s/tools" command -v go
native() { env -i PATH="$s/tools" HOME="$s/home" CARGO_HOME="$s/home/cargo" CARGO_TARGET_DIR="$s/target" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$s/tools/cargo" "$@"; }
native generate-lockfile --manifest-path "$s/consumer/Cargo.toml" --offline
for mode in debug release;do
 flags=();[[ $mode == debug ]]||flags+=(--release)
 native run --quiet --manifest-path "$s/consumer/Cargo.toml" --locked --offline "${flags[@]}" <"$o/input.tsv" >"$o/rust-$mode.stdout"
 cmp "$o/go.stdout" "$o/rust-$mode.stdout"
done
printf '%s\n' 'PASS: 153 unchanged Go MIME production/library observations match generated Go-free Rust in both modes.'
