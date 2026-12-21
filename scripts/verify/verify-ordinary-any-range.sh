#!/usr/bin/env bash
set -euo pipefail
[[ $# -eq 1 ]] || { echo 'usage: verify-ordinary-any-range.sh /path/to/go2rust' >&2; exit 2; }
compiler=$(realpath "$1")
scratch=$(mktemp -d "${RUNNER_TEMP:-/tmp}/rg-ordinary-any-range.XXXXXXXX")
trap 'rm -rf -- "$scratch"' EXIT
mkdir "$scratch/source" "$scratch/rust-tools" "$scratch/empty" "$scratch/cargo-home"
printf '%s\n' 'module example.org/ordinary-any-range' 'go 1.26.3' >"$scratch/source/go.mod"
cat >"$scratch/source/main.go" <<'GO'
package main

import "fmt"

func describe(v any) int {
	switch x := v.(type) {
	case int:
		return 100 + x
	case uint8:
		return 200 + int(x)
	case string:
		return 300 + len(x)
	default:
		return -1
	}
}

func main() {
	var key, value any
	rows := []byte{3, 5}
	seen := 0
	for key, value = range rows {
		fmt.Println(describe(key), describe(value))
		if seen == 0 {
			rows[1] = 9
		}
		seen++
	}
	for key, value = range map[string]int{"solo": 7} {
		fmt.Println(describe(key), describe(value))
	}
	for key, key = range []int{19} {
		fmt.Println(describe(key))
	}
}
GO
cat >"$scratch/want" <<'WANT'
100 203
101 209
304 107
119
WANT
export GOTOOLCHAIN=local GOPROXY=off GOWORK=off
[[ $(go version) = 'go version go1.26.3 linux/amd64' ]]
(cd "$scratch/source"; go run .) >"$scratch/go.out" 2>"$scratch/go.err"
cmp "$scratch/want" "$scratch/go.out"
test ! -s "$scratch/go.err"
"$compiler" translate --source "$scratch/source" --package . --tests omit --out "$scratch/generated"
python3 -IB - "$scratch" <<'PY'
from pathlib import Path
import hashlib, json, sys
root=Path(sys.argv[1])
generated=root/"generated"
post=json.loads((generated/"go2rust-postprocess.json").read_text())
assert post["schema"]=="go2rust-postprocess/v1" and post["mode"]=="fix"
assert post["rustfmt"].startswith("rustfmt ")
entries=json.loads((generated/"go2rust-manifest.json").read_text())["files"]
assert len(entries)==1 and entries[0]["go"]=="main.go"
assert entries[0]["sha256"]==hashlib.sha256((root/"source/main.go").read_bytes()).hexdigest()
assert (generated/entries[0]["rust"]).resolve().is_relative_to(generated)
assert (generated/entries[0]["rust"]).is_file()
PY
# The float32 slice is admitted as a regular Rust f32 slice, but
# ordinary any intentionally has no float32 dynamic tag.
mkdir "$scratch/unsupported"
cp "$scratch/source/go.mod" "$scratch/unsupported/go.mod"
cat >"$scratch/unsupported/main.go" <<'GO_DENY'
package main

func inspect(v any) int {
	switch v.(type) { case int: return 1; default: return 0 }
}
func main() {
	var value any
	for _, value = range []float32{1} { _ = inspect(value) }
}
GO_DENY
(cd "$scratch/unsupported"; go build -o "$scratch/unsupported-go" .)
status=0
"$compiler" translate --source "$scratch/unsupported" --package . --tests omit \
    --out "$scratch/unsupported-rust" >"$scratch/unsupported.out" 2>"$scratch/unsupported.err" || status=$?
[[ "$status" -eq 2 && ! -e "$scratch/unsupported-rust" ]]
grep -F '"detail":"ordinary closed any range assignment requires an exact supported builtin scalar"' "$scratch/unsupported.err"
rm -rf -- "$scratch/source"
test ! -e "$scratch/source"
rust_bin="$(rustc --print sysroot)/bin"
[[ $("$rust_bin/rustc" --version) == 'rustc 1.93.1 '* ]]
for tool in cargo rustc rustdoc; do
    ln -s "$rust_bin/$tool" "$scratch/rust-tools/$tool"
done
for tool in cc gcc as ld ar; do
    ln -s "$(command -v "$tool")" "$scratch/rust-tools/$tool"
done
for profile in debug release; do
    flags=()
    if [[ "$profile" == release ]]; then flags=(--release); fi
    (unset GOROOT GOPATH GOMODCACHE GOCACHE GOENV; export PATH="$scratch/rust-tools"
      if command -v go >/dev/null; then exit 1; fi
      HOME="$scratch/empty" CARGO_HOME="$scratch/cargo-home" CARGO_TARGET_DIR="$scratch/target" \
        cargo build --offline --locked --manifest-path "$scratch/generated/Cargo.toml" \
        "${flags[@]}" --message-format=json) >"$scratch/$profile.jsonl"
    exe=$(python3 -IB -c 'import json,sys; [v]=[j["executable"] for j in map(json.loads,sys.stdin) if j.get("reason")=="compiler-artifact" and j.get("executable")];print(v)' <"$scratch/$profile.jsonl")
    PATH="$scratch/empty" "$exe" >"$scratch/$profile.out" 2>"$scratch/$profile.err"
    cmp "$scratch/go.out" "$scratch/$profile.out"
    test ! -s "$scratch/$profile.err"
done
printf '%s\n' 'Verified ordinary any existing-variable range key/value assignments: live slice, one-entry map, ordered same-slot writeback.'
