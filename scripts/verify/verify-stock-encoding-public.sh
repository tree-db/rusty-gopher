#!/usr/bin/env bash
# Exercise selected original stock Encode APIs across real Go package edges.
# This is not a whole stock package or a stock-original-test replay.
# Usage: bash scripts/verify/verify-stock-encoding-public.sh BUILT_GO2RUST
set -euo pipefail
[[ $# -eq 1 ]] || exit 2
cli=$(realpath -e -- "$1")
root=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
[[ $(rustc --version) == 'rustc 1.93.1 '* ]]
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
mkdir -- "$w/source" "$w/tmp" "$w/tools" "$w/cargo"
export GOENV=off GOWORK=off GOTOOLCHAIN=local GOTELEMETRY=off
export GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0
export GOPROXY=off GOSUMDB=off GOMAXPROCS=1 TMPDIR="$w/tmp" GOTMPDIR="$w/tmp"
unset GODEBUG GOCOMPILEDEBUG GOCACHEPROG
cp -- "$root/oracle/encoding-public/main.go.in" "$w/source/main.go"
printf 'module example.invalid/rgpubcodec\n\ngo 1.26.3\n' >"$w/source/go.mod"
python3 -IB - "$w/source" "$(go env GOROOT)" <<'PYTHON'
from pathlib import Path
import hashlib
import sys
work, goroot = map(Path, sys.argv[1:])
original = {
    "base32": ("3d6d77a6117113a5cd7843f4dd7b0f5aa549b46db6162378c01dc8f5afb18e17",
               "74a0de7fd7bafe8352d624b7573f7862e37a3c732c62ca8275b358f4c1ae644f",
               "d9060248524a0268f4ce1b3cf348fd0b6a3c8583e14013a50c1dbfdbf785cd17",
               "cff684569b91c234f2a02d4cc52c954232a04c429d0b41b0baeacfb5aa9dbe46",
               "0ba9aa321620b8f99f9f30bfb526c5a6484127c53926c4f34ee4853ed776b438",
               "0f1431b76db7e07f07fd13d48cf449a76a385f6ac7d35e18bb14138d3bd51c6f"),
    "base64": ("e6437c7716ecd1ae91c9d10037362cab186e5873a6365b713e2d8c57d8fc32fc",
               "688c1436bba15bb03541de9bac9a0869489ad36857ac30da11f1a818be63f574",
               "c562c8166c319123f1d09c754209051acc1f51c9a4488c12a26a06717b6bd6bb",
               "cff684569b91c234f2a02d4cc52c954232a04c429d0b41b0baeacfb5aa9dbe46",
               "b6aa918ac0297b3adf3d1abfeca7a794c86c9c55ad9c1793223a8479584ead21"),
}
for codec, (full, *expected) in original.items():
    data = (goroot/"src"/"encoding"/codec/(codec+".go")).read_bytes()
    assert hashlib.sha256(data).hexdigest() == full
    start = data.index(b"type Encoding struct")
    end = data.index(b"/*\n * Encoder", start)
    pieces = [data[start:end]]
    methods = [b"Encode", b"EncodeToString", b"EncodedLen"]
    if codec == "base32":
        methods.append(b"AppendEncode")
    for method in methods:
        start = data.index(b"func (enc *Encoding) "+method+b"(")
        end = data.index(b"\n}\n", start)+3
        pieces.append(data[start:end])
    assert [hashlib.sha256(span).hexdigest() for span in pieces] == expected
    leaf = work/codec
    leaf.mkdir()
    license_header = data[:data.index(b"// Package")]
    imports = b'import "slices"\n\n' if codec == "base32" else b""
    (leaf/"encoding.go").write_bytes(license_header+b"package "+codec.encode()+b"\n\n"+imports+b"".join(pieces))
PYTHON
(cd "$w/source"; go build -p 1 -buildvcs=false -gcflags=all=-d=variablemakethreshold=0 -o "$w/go-bin" .)
"$w/go-bin" >"$w/go.stdout" 2>"$w/go.stderr"
test ! -s "$w/go.stdout"
test "$(wc -l <"$w/go.stderr")" -eq 510
grep -qx 'rfc MZXW6YTBOI====== Zm9vYmFy' "$w/go.stderr"
grep -qx 'rebind false false' "$w/go.stderr"
grep -qx 'raw MY Zg' "$w/go.stderr"
grep -qx '12 16 leadMY======' "$w/go.stderr"
grep -qx '12 96 leadMY======' "$w/go.stderr"
grep -qx '108 33' "$w/go.stderr" # changed output does not change a reallocated prefix
grep -qx '33 33' "$w/go.stderr"  # retained backing does change the original prefix
"$cli" translate --source "$w/source" --package . --tests omit --closed-package-init \
  --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$w/crate"
grep -Fq '"implementation":"slices.Grow"' "$w/crate/go2rust-slices-grow-profile.json"
cp -R -- "$w/source" "$w/unproved"
printf '\nfunc hiddenClone(s []byte) []byte { return slices.Clone(s) }\n' >>"$w/unproved/base32/encoding.go"
(cd "$w/unproved"; go build -p 1 -buildvcs=false -o "$w/unproved-go" .)
status=0
"$cli" translate --source "$w/unproved" --package . --tests omit --closed-package-init \
  --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$w/unproved.rust" \
  >"$w/unproved.out" 2>"$w/unproved.err" || status=$?
test "$status" -eq 2
test ! -e "$w/unproved.rust"
grep -Fq '"code":"closed-package-init"' "$w/unproved.err"
python3 -IB - "$w/source" "$w/crate" <<'PYTHON'
import hashlib, json, sys
from pathlib import Path
source, crate = map(Path, sys.argv[1:])
rows = json.loads((crate/"go2rust-manifest.json").read_bytes())["files"]
assert len(rows) == 3
assert {row["go"] for row in rows} == {"main.go", "base32/encoding.go", "base64/encoding.go"}
for row in rows:
    assert hashlib.sha256((source/row["go"]).read_bytes()).hexdigest() == row["sha256"]
    assert (crate/row["rust"]).is_file()
PYTHON
rm -r -- "$w/source" "$w/unproved"
sys=$(rustc --print sysroot)/bin
for cmd in rustc rustdoc cargo; do ln -s -- "$sys/$cmd" "$w/tools/$cmd"; done
for cmd in cc gcc as ar ld; do ln -s -- "$(command -v "$cmd")" "$w/tools/$cmd"; done
! PATH="$w/tools" command -v go
native=(env -i "PATH=$w/tools" "HOME=$w" "CARGO_HOME=$w/cargo" "TMPDIR=$w/tmp" CARGO_BUILD_JOBS=1 CARGO_NET_OFFLINE=true)
for profile in debug release; do
  flags=()
  [[ $profile == debug ]] || flags+=(--release)
  (
    cd "$w/crate"
    "${native[@]}" cargo build --offline --locked "${flags[@]}" --bins
    "${native[@]}" "target/$profile/go2rust-output" >"$w/$profile.stdout" 2>"$w/$profile.stderr"
  )
  cmp -- "$w/go.stdout" "$w/$profile.stdout"
  cmp -- "$w/go.stderr" "$w/$profile.stderr"
done
echo '510 Go observations matched in both Go-free Rust profiles: public base32/base64 Encode, plus base32 AppendEncode bytes/capacity/alias behavior (52 rows); unproved slices imports refuse. Selected original spans only.'
