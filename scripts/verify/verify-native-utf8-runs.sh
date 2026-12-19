#!/usr/bin/env bash
set -euo pipefail
[[ $# = 1 || $# = 2 ]] || { echo 'usage: verify-native-utf8-runs.sh /exact/go2rust [/pinned/aipermission/backend]' >&2; exit 2; }
compiler=$(realpath "$1")
here=$(cd "$(dirname "$0")/../.." && pwd)
proof="$here/oracle/native-utf8-runs"
fixture="$here/fixtures/native-utf8-runs"
w=$(mktemp -d)
if [[ ${RG_UTF8_RUNS_KEEP_WORK:-0} = 1 ]]; then
    printf 'Retained evidence directory: %s\n' "$w"
else
    trap 'rm -rf "$w"' EXIT
fi
export GOENV=off GOWORK=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0
export GOTOOLCHAIN=local GOPROXY=off GOFLAGS='' GOEXPERIMENT='' GOMAXPROCS=1 CARGO_NET_OFFLINE=true
go version|grep -Fx 'go version go1.26.3 linux/amd64'
rust_bin=$(rustc --print sysroot)/bin
rc="$rust_bin/rustc"; rd="$rust_bin/rustdoc"; ca="$rust_bin/cargo"
"$rc" --version|grep -E '^rustc 1\.93\.1 '
"$ca" --version|grep -E '^cargo 1\.93\.1 '
mkdir "$w/native-tools"
for b in cc as ld ar; do ln -s "$(command -v "$b")" "$w/native-tools/$b"; done
env PATH="$w/native-tools" /bin/sh -c '! command -v go && ! command -v gofmt'
sha256sum "$compiler"
cargo_native(){
    local dir="$1"; shift
    env PATH="$w/native-tools" RUSTC="$rc" RUSTDOC="$rd" CARGO_HOME="$w/cargo-home" \
        CARGO_TARGET_DIR="$w/targets/$(basename "$dir")" "$ca" "$@" --offline --locked -j1 --manifest-path "$dir/Cargo.toml"
}
cp -a "$fixture" "$w/go-oracle"
mkdir -p "$w/go-oracle/cmd/probe"
cp "$proof/oracle.go.in" "$w/go-oracle/cmd/probe/main.go"
(cd "$w/go-oracle"; go build -mod=readonly -buildvcs=false -o "$w/probe" ./cmd/probe)
"$compiler" translate --source "$fixture" --package . --tests omit --postprocess none --out "$w/native"
python3 "$proof/tape.py" >"$w/tape"
"$w/probe" <"$w/tape" >"$w/go.rows"
python3 - "$w/native" "$proof/probe.rs.in" <<'PY'
from pathlib import Path
import re,sys
dst,src=map(Path,sys.argv[1:])
group=re.findall(r"pub mod (p_[a-f0-9]+);",(dst/"src/lib.rs").read_text())
assert len(group)==1,group
(dst/"src/probe.rs").write_text(src.read_text().replace("__GROUP__",group[0]))
with (dst/"Cargo.toml").open("a") as f:
    f.write('\n[[bin]]\nname="probe"\npath="src/probe.rs"\n')
PY
for m in debug release; do
    a=(); [[ "$m" = debug ]] || a+=(--release)
    cargo_native "$w/native" run --bin probe "${a[@]}" <"$w/tape" >"$w/rust-$m.rows" 2>"$w/native-$m.log" || { cat "$w/native-$m.log"; exit 1; }
    cmp "$w/go.rows" "$w/rust-$m.rows"
done
[[ $(wc -l <"$w/go.rows") = $(wc -l <"$w/tape") ]]
wc -l "$w/go.rows"
sha256sum "$w/tape" "$w/go.rows" "$w/rust-debug.rows" "$w/rust-release.rows"
python3 "$proof/guards.py" "$compiler" "$w"
for n in repair-only boundary-only repair-shared; do
    for m in debug release; do
        a=(); [[ "$m" = debug ]] || a+=(--release)
        cargo_native "$w/$n/$n" test "${a[@]}" >"$w/$n-$m.log" 2>&1 || { cat "$w/$n-$m.log"; exit 1; }
        grep -F 'test result: ok. 1 passed; 0 failed; 0 ignored' "$w/$n-$m.log"
    done
done
if [[ $# = 2 ]]; then
    backend=$(realpath "$2")
    (cd "$backend"; sha256sum -c "$proof/boundedtext.sha256")
    # Check the complete directory is included, not extracted individual helpers.
    [[ $(find "$backend/internal/boundedtext" -maxdepth 1 -type f -name '*.go' -printf '%f\n' |sort) = $'truncate.go\ntruncate_test.go' ]]
    (cd "$backend"; go test -mod=readonly -count=1 -v ./internal/boundedtext) |tee "$w/boundedtext-go.log"
    grep -q '^--- PASS: TestTruncateUTF8KeepsSuffixInsideByteBudget ' "$w/boundedtext-go.log"
    [[ $(grep -c '^    --- PASS: TestTruncateUTF8KeepsSuffixInsideByteBudget/' "$w/boundedtext-go.log") = 7 ]]
    [[ $(grep -c '^    --- PASS: FuzzTruncateUTF8IsValidAndBounded/seed#' "$w/boundedtext-go.log") = 3 ]]
    "$compiler" translate --source "$backend" --package ./internal/boundedtext --tests unit-examples --postprocess none --out "$w/boundedtext"
    python3 - "$w/boundedtext/go2rust-test-selection.json" <<'PY'
import json,sys
roots=json.load(open(sys.argv[1]))["roots"]
assert {(x["name"],x["kind"],x["selected"]) for x in roots}=={
    ("TestTruncateUTF8KeepsSuffixInsideByteBudget","unit",True),
    ("FuzzTruncateUTF8IsValidAndBounded","fuzz",False),
}
PY
    for m in debug release; do
        a=(); [[ "$m" = debug ]] || a+=(--release)
        cargo_native "$w/boundedtext" test "${a[@]}" >"$w/boundedtext-$m.log" 2>&1 || { cat "$w/boundedtext-$m.log"; exit 1; }
        grep -F 'test result: ok. 1 passed; 0 failed; 0 ignored' "$w/boundedtext-$m.log"
    done
else
    echo 'Pinned downstream package was not requested. Fixture evidence only.'
fi
