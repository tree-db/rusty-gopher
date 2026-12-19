#!/usr/bin/env bash
# Check the exact Go byte and rune semantics of the three string scanners.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
stock_target="$w/target-stock"
mutant_target="$w/target-mutant"
export RUSTFLAGS="-Awarnings"
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
[[ $(go env GOVERSION GOOS GOARCH) == $'go1.26.3\nlinux\namd64' ]]
(cd "$d"; go build -buildvcs=false -trimpath -o "$w/gopher" .)
mkdir "$w/go" "$w/empty"
printf 'module example.org/stringscans\ngo 1.26.0\n' >"$w/go/go.mod"
cat >"$w/go/main.go" <<'GO'
package main
import ("fmt"; text "strings")

func main() {
    sets := []string{"", " ", "\n", tokenBreaks, "cat", "#", "\x00",
        "\xff", "\x80", "\x82", "\xef\xbf\xbd", "\xc0\xaf", "\xc2\x85", "ñ",
        "😀", "αx", "\xff\x00", "x😀","\x9f\x98", "\xed\xa0\x80"}
    for i, s := range cases() {
        fields := text.Fields(s)
        fmt.Println(i,len(fields),cap(fields),fields==nil)
        for _, field := range fields {
            fmt.Println(len(field),field)
        }
        for _, needle := range sets {
            idx := text.Index(s,needle)
            any := text.IndexAny(s,needle)
            fmt.Println(idx,any)
        }
    }
}
GO
# Generate static Go string literals, not translations of a target-specific
# data generator. All 256 isolated bytes intermingle with encoded rune bytes.
python3 - "$w/go/data.go" <<'PY'
import sys
def quote(s):
    return '"' + ''.join(r'\x%02x' % b for b in s) + '"'
all_space = list(range(9,14))+[0x20,0x85,0xa0,0x1680]+list(range(0x2000,0x200b))+[0x2028,0x2029,0x202f,0x205f,0x3000]
not_space = [0,0x1c,0x7f,0x180e,0x200b,0x2060,0xfeff,0xfffd,0x1f600]
samples = [b'', b'\0', b'# note\ncat !< dog, cow;\t', b'cat cat ', b' ;!<x', b'a'*300+b'cat',
           b'\xff\x80', b'\xc2', b'\xf0\x9f\x98', b'x\xef\xbf\xbdx', b'\xed\xa0\x80',
           b'x\xe2\x82\xac y', b'no matching token', b'\t\v \n', b'\xc0\xaf \xc2\x85']
for value in all_space+not_space:
    rune=chr(value).encode('utf-8')
    samples += [rune, b'aa'+rune+b'bb', rune+rune+b'x'+rune+b'y'+rune]
samples += [b'\xc3\xb1'+bytes([b])+b'\xff \xf0\x9f\x98\x80' for b in range(256)]
with open(sys.argv[1],'w') as f:
    f.write('package main\nconst tokenBreaks string = '+quote(b"!;,<#\n \t")+'\nfunc cases() []string { return []string{\n')
    f.writelines(quote(s)+',\n' for s in samples)
    f.write('}}\n')
PY
(cd "$w/go"; go build -buildvcs=false -gcflags=all=-d=variablemakethreshold=0 -o "$w/native-go" .)
"$w/native-go" >"$w/expected"
"$w/gopher" translate --source "$w/go" --package . --tests omit --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$w/rust"
python3 - "$w/rust/go2rust-stdlib-adapters.json" <<'PY'
import json,sys
with open(sys.argv[1]) as f: values=json.load(f)['provided']
assert all(values.count(s)==1 for s in ('strings.Fields','strings.Index','strings.IndexAny'))
PY
(cd "$w/rust"; cargo build --quiet --offline --locked --target-dir "$stock_target"; cargo build --quiet --offline --locked --target-dir "$stock_target" --release)
for mode in debug release; do
    (cd "$w/empty"; env -i PATH="$w/empty" "$stock_target/$mode/go2rust-output") >"$w/result"
    cmp "$w/expected" "$w/result"
done
# Rogue ASCII-only property table must not pass the same raw output oracle.
sed -i 's/0x85 | 0xa0/0x86 | 0xa0/' "$w/rust/src/go_std.rs"
(cd "$w/rust"; cargo build --quiet --offline --locked --target-dir "$mutant_target")
(cd "$w/empty"; env -i PATH="$w/empty" "$mutant_target/debug/go2rust-output") >"$w/mutant"
if cmp -s "$w/expected" "$w/mutant"; then
    echo 'incorrect whitespace property survived' >&2; exit 1
fi

# Plain exported strings are raw bytes (covered by cmerge); named strings still have no const ABI.
mkdir "$w/public"
cp "$w/go/go.mod" "$w/public/go.mod"
printf 'package main\ntype Named string\nconst Published Named = "bytes"\nfunc main(){}\n' >"$w/public/main.go"
(cd "$w/public"; go build -buildvcs=false -o "$w/valid-public-go" .)
if "$w/gopher" translate --source "$w/public" --package . --tests omit --postprocess none --out "$w/refused" >"$w/public.log" 2>&1; then
    echo 'named package string constant should be refused' >&2; exit 1
fi
grep -F 'named package string constant has no Rust ABI' "$w/public.log" >/dev/null
test ! -e "$w/refused"
printf 'string scans: Go/Rust profiles match %s output lines; whitespace mutant rejected\n' "$(wc -l <"$w/expected")"
