#!/usr/bin/env bash
# Standalone caller probe; this does not qualify the TreeDB JSON test.
set -euo pipefail
[[ $# == 3 ]] || { echo "usage: $0 {OLD_GO2RUST|--standalone} NEW_GO2RUST FRESH_OUTPUT" >&2; exit 2; }
old=
if [[ "$1" != --standalone ]]; then
  old=$(realpath -e -- "$1")
fi
bin=$(realpath -e -- "$2")
mkdir -- "$3"
out=$(realpath -e -- "$3")
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
mkdir "$w/src" "$w/tools" "$w/home"
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOTOOLCHAIN=local GOOS=linux GOARCH=amd64 GOAMD64=v1
export CGO_ENABLED=0 GOMAXPROCS=1 GOPROXY=off GOSUMDB=off GOTELEMETRY=off
unset GODEBUG GOCOMPILEDEBUG GOCACHEPROG CARGO_TARGET_DIR RUSTFLAGS CARGO_ENCODED_RUSTFLAGS
if [[ -n "${RG_HEX_CACHEPROG:-}" ]]; then export GOCACHEPROG="$RG_HEX_CACHEPROG"; fi
[[ "$(go version)" == 'go version go1.26.3 linux/amd64' ]]
[[ "$(rustc --version | awk '{print $2}')" == 1.93.1 ]]
printf 'module example.invalid/hexdecodecaller\n\ngo 1.26.3\n' >"$w/src/go.mod"
cat >"$w/src/main.go" <<'GO'
package main
import ("errors"; hx "encoding/hex"; "fmt")
func check(s string) {
    b, err := hx.DecodeString(s)
    fmt.Println(len(b), cap(b), b == nil)
    for _, v := range b[:cap(b)] { fmt.Println(v) }
    if err != nil { fmt.Println(err.Error()) }
}
func main() {
    check("")
    check("aB00Ff")
    check("61Z020")
    check("61fZ")
    check("61F")
    check("61Z")
    check("!")
    check("\xff")
    check("\xc3\xa9")
    check("00\x00\xff")
    check("00\xa0")
    check("00\xa1")
    _, a := hx.DecodeString("00z0")
    _, b := hx.DecodeString("00z")
    _, other := hx.DecodeString("00y0")
    _, odd := hx.DecodeString("f")
    _, odd2 := hx.DecodeString("000")
    sameText := errors.New(a.Error())
    fmt.Println(a == b, a == other, odd == odd2, odd == a, a == sameText)
    one, _ := hx.DecodeString("0aFf")
    two, _ := hx.DecodeString("0aFf")
    shadow := one[:]
    one[0] = 99
    fmt.Println(shadow[0], two[0])
}
GO
(cd "$w/src"; go run -p 1 -buildvcs=false .) >"$out/go"
grep -Fx 'true false true false false' "$out/go" >/dev/null
grep -Fx '99 10' "$out/go" >/dev/null
translate() {
  local target=$1; shift
  "$bin" translate --source "$w/src" --package . --tests omit --postprocess none --out "$target" "$@"
}
translate "$out/native"
translate "$w/twin"
diff -rq "$out/native" "$w/twin"
translate "$w/explicit-heap" --append-profile go1.26.3-linux-amd64-v1-heap
python3 -I -B - "$out/native" "$w/explicit-heap" <<'PYMETA'
import json
from pathlib import Path
import sys
for root, append_profile in zip(sys.argv[1:], ("", "go1.26.3-linux-amd64-v1-heap"), strict=True):
    observed = json.loads((Path(root) / "go2rust-hex-decode-string-profile.json").read_text())
    expected = {
        "adapter": "encoding/hex.DecodeString", "append_profile": append_profile,
        "effective_goflags": "", "effective_goexperiment": "",
        "go_amd64": "v1", "go_arch": "amd64", "go_os": "linux", "go_version": "go1.26.3",
        "source_sha256": "b3344957ddc5d4090972f94b552a5a7a5bdfb8174a189df033adb0ede97002ba",
    }
    if observed != expected:
        raise SystemExit(f"unexpected bounded hex profile: {observed}")
PYMETA
# Keep the real stock file and signature unchanged. Replace the effective
# implementation through cmd/go's overlay and prove Go sees the change.
python3 -I -B - "$(go env GOROOT)/src/encoding/hex/hex.go" "$w" <<'PYOVERLAY'
import json
from pathlib import Path
import sys
src, root = map(Path, sys.argv[1:])
s = src.read_text()
old = "n, err := Decode(dst, []byte(s))\n\treturn dst[:n], err"
new = "n, err := Decode(dst, []byte(s))\n\tif n > 0 { dst[0] ^= 1 }\n\treturn dst[:n], err"
if s.count(old) != 1:
    raise SystemExit("could not patch the exact DecodeString body for overlay control")
overlay = root / "replacement.go"
overlay.write_text(s.replace(old, new))
(root / "overlay.json").write_text(json.dumps({"Replace": {str(src): str(overlay)}}))
# Resolve this value via the effective go env, not a process GOFLAGS override.
(root / "goenv").write_text(f"GOFLAGS=-overlay={root / 'overlay.json'}\n")
PYOVERLAY
(
  unset GOFLAGS
  export GOENV="$w/goenv"
  cd "$w/src"; go run -p 1 -buildvcs=false .
) >"$out/go-overlay"
rc=0; cmp -s "$out/go" "$out/go-overlay" || rc=$?
[[ "$rc" == 1 ]]
rc=0
(
  unset GOFLAGS
  export GOENV="$w/goenv"
  translate "$w/deny-overlay"
) >"$out/overlay.log" 2>&1 || rc=$?
[[ "$rc" == 2 && ! -e "$w/deny-overlay" && ! -L "$w/deny-overlay" ]]
grep -F '"code":"hex-profile"' "$out/overlay.log" >/dev/null
# Same physical stock hash, same effective flags, and the same exported
# function signature, but a second active file changes the sentinel.
# Symlink the toolchain skeleton; do not copy or modify the installed GOROOT.
stock_root=$(go env GOROOT)
extra_root="$w/supplemented-go"
mkdir -p "$extra_root/src/encoding/hex"
for child in "$stock_root/"*; do
  [[ "${child##*/}" == src ]] || ln -s -- "$child" "$extra_root/${child##*/}"
done
for child in "$stock_root/src/"*; do
  [[ "${child##*/}" == encoding ]] || ln -s -- "$child" "$extra_root/src/${child##*/}"
done
for child in "$stock_root/src/encoding/"*; do
  [[ "${child##*/}" == hex ]] || ln -s -- "$child" "$extra_root/src/encoding/${child##*/}"
done
for child in "$stock_root/src/encoding/hex/"*; do
  ln -s -- "$child" "$extra_root/src/encoding/hex/${child##*/}"
done
cat >"$extra_root/src/encoding/hex/supplement.go" <<'EXTRA'
package hex
import "errors"
func init() { ErrLength = errors.New("sentinel injected by supplemental source") }
EXTRA
cmp "$stock_root/src/encoding/hex/hex.go" "$extra_root/src/encoding/hex/hex.go"
(
  export GOROOT="$extra_root"
  [[ -z "$(go env GOFLAGS)" ]]
  cd "$w/src"
  go run -p 1 -buildvcs=false .
) >"$out/go-supplemented"
grep -Fx 'sentinel injected by supplemental source' "$out/go-supplemented" >/dev/null
rc=0
(GOROOT="$extra_root" translate "$w/deny-supplemental") >"$out/supplemental.log" 2>&1 || rc=$?
[[ "$rc" == 2 && ! -e "$w/deny-supplemental" && ! -L "$w/deny-supplemental" ]]
grep -F '"code":"hex-profile"' "$out/supplemental.log" >/dev/null
grep -F 'requires the canonical standard encoding/hex dependency with only hex.go and no alternate source files' "$out/supplemental.log" >/dev/null
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s -- "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s -- "$(realpath -- "$(command -v "$x")")" "$w/tools/$x"; done
! PATH="$w/tools" command -v go >/dev/null
for profile in debug release; do
  mode=(); if [[ "$profile" == release ]]; then mode=(--release); fi
  env -i HOME="$w/home" PATH="$w/tools" CARGO_HOME="$w/home/cargo" TMPDIR="$w" \
    CARGO_INCREMENTAL=0 CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_TARGET_DIR="$w/target" RUSTFLAGS=-Awarnings \
    "$w/tools/cargo" run -j1 --offline --locked --quiet --manifest-path "$out/native/Cargo.toml" "${mode[@]}" >"$out/$profile"
  cmp "$out/go" "$out/$profile"
done
for kind in other-selector function-value sentinel type-selector; do
  case "$kind" in
    other-selector) extra='_ = hx.EncodeToString(nil)';;
    function-value) extra='f := hx.DecodeString; _, _ = f("00")';;
    sentinel) extra='_ = hx.ErrLength';;
    type-selector) extra='_ = hx.InvalidByteError(0)';;
  esac
  cat >"$w/src/main.go" <<GO
package main
import hx "encoding/hex"
func main() {
    _, _ = hx.DecodeString("aA")
    $extra
}
GO
  (cd "$w/src"; go run -p 1 -buildvcs=false .)
  rc=0; translate "$w/deny-$kind" >"$out/$kind.log" 2>&1 || rc=$?
  [[ "$rc" == 2 && ! -e "$w/deny-$kind" && ! -L "$w/deny-$kind" ]]
  grep -F '"detail":"unsupported import encoding/hex"' "$out/$kind.log" >/dev/null
done
cat >"$w/src/main.go" <<'GO'
package main
import "encoding/hex"
func Decode(s string) ([]byte, error) { return hex.DecodeString(s) }
func Length(s string) int { return (len)(s) }
func main() {}
GO
(cd "$w/src"; go run -p 1 -buildvcs=false .)
rc=0; translate "$w/deny-grouped" >"$out/grouped.log" 2>&1 || rc=$?
[[ "$rc" == 2 && ! -e "$w/deny-grouped" && ! -L "$w/deny-grouped" ]]
grep -F 'parenthesized builtin is not lowered with encoding/hex.DecodeString: len' "$out/grouped.log" >/dev/null
cat >"$w/src/main.go" <<'GO'
package main
import "fmt"
func main() { fmt.Println(len("unrelated")) }
GO
if [[ -n "$old" ]]; then
  "$old" translate --source "$w/src" --package . --tests omit --postprocess none --out "$w/unrelated-old"
fi
translate "$w/unrelated-new"
[[ ! -e "$w/unrelated-new/src/go_hex_decode.rs" ]]
if [[ -n "$old" ]]; then
  diff -rq "$w/unrelated-old" "$w/unrelated-new"
  printf '%s\n' 'Unrelated old/new output is byte-identical.'
else
  printf '%s\n' 'Unrelated program does not activate the hex runtime (standalone mode; no old compiler comparison).'
fi
printf '%s\n' 'DecodeString direct-call probe: byte-exact output, partial capacity, error identity, independent backing; 7 atomic refusals.'
