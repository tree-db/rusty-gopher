#!/usr/bin/env bash
set -euo pipefail
[[ $# == 2 ]]
root=$(cd "$(dirname "$0")/../.."; pwd -P)
c=$(realpath "$1"); o=$2; mkdir "$o"; o=$(realpath "$o")
s=$(mktemp -d); trap 'rm -rf -- "$s"' EXIT
mkdir "$s/go" "$s/tools" "$s/home"
printf '%s\n' 'module example.invalid/livebufio' 'go 1.26.3' >"$s/go/go.mod"
cp "$root/oracle/typed-bufio/command.go.in" "$s/go/main.go"
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR RUSTFLAGS CARGO_ENCODED_RUSTFLAGS
[[ $(go version) == "go version go1.26.3 linux/amd64" ]]
[[ $(rustc --version | awk '{print $2}') == 1.93.1 ]]
(cd "$s/go"; go run .) >"$o/stock.txt"
"$c" translate --source "$s/go" --package . --tests omit --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$o/generated"
"$c" translate --source "$s/go" --package . --tests omit --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$s/repeat"
diff -rq "$o/generated" "$s/repeat"
cmp "$root/internal/compiler/runtime/native_bufio.rs" "$o/generated/src/go_native_bufio.rs"
rm -rf "$s/go"
sys="$(rustc --print sysroot)/bin"
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$s/tools/$x"; done
for x in cc gcc ld as ar; do ln -s "$(command -v "$x")" "$s/tools/$x"; done
! PATH="$s/tools" command -v go
for mode in debug release;do
 flags=(); [[ $mode == debug ]] || flags+=(--release)
 env -i PATH="$s/tools" HOME="$s/home" CARGO_HOME="$s/home" CARGO_TARGET_DIR="$s/target"     CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings     "$s/tools/cargo" run --quiet --manifest-path "$o/generated/Cargo.toml" --offline --locked "${flags[@]}" >"$o/rust-$mode.txt"
 cmp "$o/stock.txt" "$o/rust-$mode.txt"
done
for name in refuse-cycle refuse-exposed-cap refuse-wrapped-error;do
 src="$s/$name";mkdir "$src"
 printf '%s\n' 'module example.invalid/bufio-refusal' 'go 1.26.3' >"$src/go.mod"
 cp "$root/oracle/typed-bufio/$name.go.in" "$src/main.go"
 (cd "$src";go run .) >"$o/$name-stock.txt"
 rc=0
 "$c" translate --source "$src" --package . --tests omit --postprocess none --out "$src-unexpected" >"$o/$name-rust.txt" 2>&1||rc=$?
 [[ $rc == 2 && ! -e "$src-unexpected" && ! -L "$src-unexpected" ]]
 if [[ $name == refuse-cycle ]]; then
   grep -Eq 'ownership cycles|leaf-owned' "$o/$name-rust.txt"
   cmp <(printf '16\ntrue\n') "$o/$name-stock.txt"
 elif [[ $name == refuse-wrapped-error ]]; then
   grep -F 'native bufio requires the current builtin error identity profile' "$o/$name-rust.txt"
   cmp <(printf 'true\n') "$o/$name-stock.txt"
 else
   grep -E 'dynamic string-to-byte conversion may expose unmodeled slice capacity' "$o/$name-rust.txt"
 fi
done
# Probe production and original tests of the real unchanged stock consumer.
# No successful Rust consumer inference from a changed first diagnostic.
goroot=$(go env GOROOT)
go test -count=1 -v mime/quotedprintable >"$o/quoted-printable-go-original.txt"
for mode in omit unit-examples;do
 rc=0
 "$c" translate --stock-stdlib --source "$goroot/src" --package ./mime/quotedprintable --tests "$mode" --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$o/quoted-$mode" >"$o/quoted-$mode-translation.txt" 2>&1 || rc=$?
 if [[ $rc != 0 ]]; then [[ $rc == 2 && ! -e "$o/quoted-$mode" && ! -L "$o/quoted-$mode" ]]; fi
done
