#!/usr/bin/env bash
# Replay byte-identical stock construction spans, NOT entire stock packages.
# Usage: bash scripts/verify/verify-encoding-initializers.sh BUILT_GO2RUST
set -euo pipefail
[[ $# -eq 1 ]] || exit 2
candidate=$(realpath -e -- "$1")
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
[[ $(rustc --version) == 'rustc 1.93.1 '* ]]
export GOENV=off GOWORK=off GOTOOLCHAIN=local GOTELEMETRY=off
export GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0
export GOPROXY=off GOSUMDB=off GOMAXPROCS=1
unset GODEBUG GOCOMPILEDEBUG GOCACHEPROG
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
mkdir -- "$w/tmp" "$w/tools" "$w/cargo"
export TMPDIR="$w/tmp" GOTMPDIR="$w/tmp"
python3 -IB - "$w" "$(go env GOROOT)" <<'PYTHON'
import hashlib
from pathlib import Path
import sys
work, goroot = map(Path, sys.argv[1:])
sources = {
    "base32": ("3d6d77a6117113a5cd7843f4dd7b0f5aa549b46db6162378c01dc8f5afb18e17",
               "74a0de7fd7bafe8352d624b7573f7862e37a3c732c62ca8275b358f4c1ae644f"),
    "base64": ("e6437c7716ecd1ae91c9d10037362cab186e5873a6365b713e2d8c57d8fc32fc",
               "688c1436bba15bb03541de9bac9a0869489ad36857ac30da11f1a818be63f574"),
}
for codec, (whole_hash, span_hash) in sources.items():
    raw = (goroot/"src"/"encoding"/codec/(codec+".go")).read_bytes()
    assert hashlib.sha256(raw).hexdigest() == whole_hash
    start = raw.index(b"type Encoding struct")
    end = raw.index(b"/*\n * Encoder", start)
    span = raw[start:end]
    assert hashlib.sha256(span).hexdigest() == span_hash
    directory = work/codec
    directory.mkdir()
    (directory/"go.mod").write_text(f"module example.invalid/rg{codec}\n\ngo 1.26.3\n")
    # Only the package declaration is supplied by the harness. Everything
    # from the typed Encoding declaration through the initializer section
    # is unchanged, including panic branches, all methods and initializers.
    license_note = raw[:raw.index(b"// Package")]
    (directory/"encoding_prefix.go").write_bytes(license_note+b"package main\n\n"+span)
    raw_checks = strict_checks = internal_after = ""
    if codec == "base64":
        raw_checks = """println("raw", RawStdEncoding.padChar, RawURLEncoding.padChar, RawStdEncoding == StdEncoding, RawURLEncoding == URLEncoding)
observe(RawStdEncoding)
observe(RawURLEncoding)"""
        internal_after = """println("raw-copy", RawStdEncoding.encode[0], RawStdEncoding.decodeMap[65])"""
        strict_checks = """strict := alias.Strict()
println("strict", strict.strict, alias.strict, strict == alias)"""
    replacement = "HexEncoding" if codec == "base32" else "URLEncoding"
    use = f'''package main
func observe(p *Encoding) {{
    for i := 0; i < len(p.encode); i++ {{ println(p.encode[i]) }}
    for i := 0; i < len(p.decodeMap); i++ {{ println(p.decodeMap[i]) }}
}}
func main() {{
    original := StdEncoding
    alias := original
    repad := original.WithPadding('~')
    println("identity", alias == StdEncoding, repad == StdEncoding, original.padChar, repad.padChar)
    observe(original)
    observe({replacement})
    {raw_checks}
    StdEncoding = {replacement}
    println("rebind", original == StdEncoding, alias == original, StdEncoding.padChar)
    live := alias.encode[:]
    live[0] = 9
    alias.decodeMap[65] = 25
    println("copy", original.encode[0], original.decodeMap[65], repad.encode[0], repad.decodeMap[65])
    {internal_after}
    {strict_checks}
}}
'''
    (directory/"main.go").write_text(use)
    for suffix, expression in (("bad-length", 'NewEncoding("short")'),
                               ("bad-padding", "StdEncoding.WithPadding('A')")):
        invalid = work/f"{codec}-{suffix}"
        invalid.mkdir()
        for name in ("go.mod", "encoding_prefix.go"):
            (invalid/name).write_bytes((directory/name).read_bytes())
        (invalid/"main.go").write_text(
            f'package main\nvar Rejected = {expression}\nfunc main() {{ println("unreachable") }}\n'
        )
    if codec == "base64":
        changed = work/"order"
        changed.mkdir()
        for name in ("go.mod", "encoding_prefix.go"):
            (changed/name).write_bytes((directory/name).read_bytes())
        (changed/"main.go").write_text(use.replace("original.WithPadding('~')",
            "original.WithPadding(change())", 1)
            + "\nfunc change() rune { StdEncoding.padChar = '!'; return '~' }\n")
bad = work/"wide"
bad.mkdir()
(bad/"go.mod").write_text("module example.invalid/rgwide\n\ngo 1.26.3\n")
(bad/"main.go").write_text("""package main
type Wide struct { Cells [4]uint16 }
var Active = &Wide{}
func main(){ println(Active.Cells[0]) }
""")
recover = work/"recover"
recover.mkdir()
(recover/"go.mod").write_text("module example.invalid/rgcatch\n\ngo 1.26.3\n")
(recover/"main.go").write_text("""package main
type Entry struct { Value int }
var Active = &Entry{Value: 4}
func closure() {
    defer func() { _ = recover() }()
    panic("caught")
}
func main(){ closure(); println(Active.Value) }
""")
PYTHON
for codec in base32 base64; do
  (cd "$w/$codec"; go build -p 1 -buildvcs=false -o "$w/$codec.go" .)
  "$w/$codec.go" >"$w/$codec.go.stdout" 2>"$w/$codec.go.stderr"
  test ! -s "$w/$codec.go.stdout"
  grep -qx 'identity true false 61 126' "$w/$codec.go.stderr"
  grep -qx 'rebind false true 61' "$w/$codec.go.stderr"
  grep -qx 'copy 9 25 65 0' "$w/$codec.go.stderr"
  "$candidate" translate --source "$w/$codec" --package . --tests omit \
    --closed-package-init --postprocess none --out "$w/$codec.rust"
  python3 -IB - "$w/$codec" "$w/$codec.rust" <<'PYTHON'
import hashlib, json, sys
from pathlib import Path
source, target = map(Path, sys.argv[1:])
files=json.loads((target/"go2rust-manifest.json").read_bytes())["files"]
assert {row["go"] for row in files} == {"encoding_prefix.go", "main.go"}
for row in files:
    assert hashlib.sha256((source/row["go"]).read_bytes()).hexdigest() == row["sha256"]
    assert (target/row["rust"]).is_file()
PYTHON
done
test "$(wc -l <"$w/base32.go.stderr")" -eq 579
test "$(wc -l <"$w/base64.go.stderr")" -eq 1286
grep -qx 'raw -1 -1 false false' "$w/base64.go.stderr"
grep -qx 'raw-copy 65 0' "$w/base64.go.stderr"
grep -qx 'strict true false false' "$w/base64.go.stderr"
for neg in wide order recover; do
  (cd "$w/$neg"; go build -p 1 -buildvcs=false -o "$w/$neg.go" .)
  status=0
  "$candidate" translate --source "$w/$neg" --package . --tests omit \
    --closed-package-init --postprocess none --out "$w/$neg.denied" \
    >"$w/$neg.out" 2>"$w/$neg.err" || status=$?
  test "$status" -eq 2
  test ! -e "$w/$neg.denied"
done
grep -Fq 'global requires a builtin scalar or pointer to a nonempty plain or fixed-byte local record' "$w/wide.err"
grep -Fq 'separate a map, pointer or slice read from sibling calls into separate statements' "$w/order.err"
grep -Fq 'terminal string panic requires an import-free command without defer, recover, or included tests' "$w/recover.err"
panics=(base32-bad-length base32-bad-padding base64-bad-length base64-bad-padding)
for witness in "${panics[@]}"; do
  (cd "$w/$witness"; go build -p 1 -buildvcs=false -o "$w/$witness.go" .)
  status=0
  "$w/$witness.go" >"$w/$witness.go.stdout" 2>"$w/$witness.go.stderr" || status=$?
  test "$status" -eq 2
  test ! -s "$w/$witness.go.stdout"
  case $witness in
    base32-bad-length) want='panic: encoding alphabet is not 32-bytes long';;
    base64-bad-length) want='panic: encoding alphabet is not 64-bytes long';;
    *)                want='panic: padding contained in alphabet';;
  esac
  head -n 1 "$w/$witness.go.stderr" >"$w/$witness.go.header"
  printf '%s\n' "$want" | cmp - "$w/$witness.go.header"
  ! grep -q unreachable "$w/$witness.go.stderr"
  "$candidate" translate --source "$w/$witness" --package . --tests omit \
    --closed-package-init --postprocess none --out "$w/$witness.rust"
  rm -r -- "$w/$witness"
done
rm -r -- "$w/base32" "$w/base64" "$w/wide" "$w/order" "$w/recover"
sys=$(rustc --print sysroot)/bin
for cmd in rustc rustdoc cargo; do ln -s -- "$sys/$cmd" "$w/tools/$cmd"; done
for cmd in cc gcc as ar ld; do ln -s -- "$(command -v "$cmd")" "$w/tools/$cmd"; done
! PATH="$w/tools" command -v go
native=(env -i "PATH=$w/tools" "HOME=$w" "CARGO_HOME=$w/cargo" "TMPDIR=$w/tmp" CARGO_BUILD_JOBS=1 CARGO_NET_OFFLINE=true)
for codec in base32 base64; do
  for profile in debug release; do
    flags=()
    [[ $profile == debug ]] || flags+=(--release)
    (
      cd "$w/$codec.rust"
      "${native[@]}" cargo build --offline --locked "${flags[@]}" --bins
      "${native[@]}" "target/$profile/go2rust-output" >"$w/$codec.$profile.stdout" 2>"$w/$codec.$profile.stderr"
    )
    cmp -- "$w/$codec.go.stdout" "$w/$codec.$profile.stdout"
    cmp -- "$w/$codec.go.stderr" "$w/$codec.$profile.stderr"
  done
done
for witness in "${panics[@]}"; do
  for profile in debug release; do
    flags=()
    [[ $profile == debug ]] || flags+=(--release)
    (
      cd "$w/$witness.rust"
      "${native[@]}" cargo build --offline --locked "${flags[@]}" --bins
      status=0
      "${native[@]}" "target/$profile/go2rust-output" >"$w/$witness.$profile.stdout" 2>"$w/$witness.$profile.stderr" || status=$?
      test "$status" -eq 2
    )
    test ! -s "$w/$witness.$profile.stdout"
    # Native Go backtraces include real Go frames and executable addresses.
    # Verify the stable panic line/exit, not a fabricated Rust stack report.
    cmp -- "$w/$witness.go.header" "$w/$witness.$profile.stderr"
  done
done
echo 'Stock construction spans only: base32 (579 records), base64 (1286 records) match Go-free Rust debug/release; 4 startup panics match exit/header and 3 unproved shapes refuse atomically.'
