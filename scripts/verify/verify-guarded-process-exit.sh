#!/usr/bin/env bash
set -euo pipefail
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v1
cli=$(realpath "$1")
mkdir -- "$2"; report=$(realpath "$2")
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir "$w/source"
cat >"$w/source/go.mod" <<'GO'
module example.invalid/guarded-exit
go 1.26.3
GO
cat >"$w/source/main.go" <<'GO'
package main
import process "os"
func stop(code int) {
	if code == 7 { process.Exit(7) }
}
func main() {
	println("before")
	stop(7)
	println("after")
}
GO
(cd "$w/source"; go build -o "$w/native" .)
status=0
"$w/native" >"$report/go.stdout" 2>"$report/go.stderr" || status=$?
[[ "$status" == 7 && ! -s "$report/go.stdout" ]]
printf 'before\n' | cmp - "$report/go.stderr"
"$cli" translate --source "$w/source" --package . --tests omit --out "$w/rust"
grep -F 'std::process::exit(7)' "$w/rust/src/ported/main.rs"
tools="$w/tools"; home="$w/home"; mkdir "$tools" "$home"
sys="$(rustc --print sysroot)/bin"
[[ "$("$sys/rustc" --version)" == 'rustc 1.93.1 '* ]]
for tool in cargo rustc rustdoc; do ln -s "$sys/$tool" "$tools/$tool"; done
for tool in cc gcc as ar ld; do ln -s "$(command -v "$tool")" "$tools/$tool"; done
if PATH="$tools" command -v go >/dev/null; then exit 2; fi
for profile in debug release; do
  opt=(); [[ "$profile" != release ]] || opt=(--release)
  status=0
  (cd "$w/rust"; timeout 90s env -i "PATH=$tools" "HOME=$home" "CARGO_HOME=$home/cargo" CARGO_BUILD_JOBS=1 CARGO_NET_OFFLINE=true RUSTFLAGS=-Awarnings cargo run --offline --locked --quiet "${opt[@]}") >"$report/rust-$profile.stdout" 2>"$report/rust-$profile.stderr" || status=$?
  [[ "$status" == 7 ]]
  cmp -- "$report/go.stdout" "$report/rust-$profile.stdout"
  cmp -- "$report/go.stderr" "$report/rust-$profile.stderr"
done
sed -i 's/process.Exit(7)/process.Exit(code)/' "$w/source/main.go"
(cd "$w/source"; go build -o "$w/dynamic-native" .)
status=0
"$w/dynamic-native" >"$report/dynamic-go.stdout" 2>"$report/dynamic-go.stderr" || status=$?
[[ "$status" == 7 ]]
cmp -- "$report/go.stdout" "$report/dynamic-go.stdout"
cmp -- "$report/go.stderr" "$report/dynamic-go.stderr"
status=0
"$cli" translate --source "$w/source" --package . --tests omit --postprocess none --out "$w/rejected-dynamic" >"$report/dynamic.stdout" 2>"$report/dynamic.stderr" || status=$?
[[ "$status" == 2 && ! -e "$w/rejected-dynamic" ]]
grep -F 'unsupported import os' "$report/dynamic.stderr"
