#!/usr/bin/env bash
# Compare Go and native Rust replacement/suffix bytes, capacity, aliasing and ordering.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
unset CARGO_TARGET_DIR
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
export CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 CARGO_PROFILE_TEST_DEBUG=0
export RUSTFLAGS=-Awarnings
[[ $(go env GOVERSION GOOS GOARCH) == $'go1.26.3\nlinux\namd64' ]]
(cd "$d"; go build -buildvcs=false -trimpath -o "$w/gopher" .)
mkdir "$w/go" "$w/empty"
printf 'module example.org/byteedits\ngo 1.26.0\n' >"$w/go/go.mod"
cat >"$w/go/main.go" <<'GO'
package main
import ("fmt"; raw "bytes")

var suffix = [2]byte{0,255}

func trial(s,old,next []byte) {
    p := raw.ReplaceAll(s,old,next)
    fmt.Println("replace",len(p),cap(p),p==nil,string(p))
    q := raw.TrimSuffix(s,old)
    fmt.Println("suffix",len(q),cap(q),q==nil,string(q))
}

// Use make with an explicit length for a defined incoming capacity. Go may
// give a nonescaping string-to-byte conversion a 32-byte stack scratch array.
func backing(s string) []byte {
    out:=make([]byte,len(s))
    copy(out,[]byte(s))
    return out
}

func note(s string, value []byte) []byte {
    fmt.Println("call",s)
    return value
}

func main() {
    var nilBytes []byte
    trial(nilBytes,nilBytes,nilBytes)
    trial(nilBytes,[]byte{1},nilBytes)
    trial([]byte{},[]byte{1},nilBytes)
    trial([]byte("aaa"),[]byte("a"),nilBytes)
    trial([]byte("aaa"),[]byte("aa"),[]byte("X"))
    staticReplace := raw.ReplaceAll([]byte{0,255,0,255,0},suffix[:],[]byte{0})
    staticTrim := raw.TrimSuffix([]byte{8,0,255},suffix[:])
    fmt.Println("static comparisons",string(staticReplace),string(staticTrim))
    for _, s := range samples() {
        for _, old := range []string{"","a","aa","\x00","\xff","ñ","\x80","\xef\xbf\xbd"} {
            for _, next := range []string{"","X","\x00\xff"} {
                trial(backing(s),backing(old),backing(next))
            }
        }
    }
    base := make([]byte,6,9)
    copy(base,[]byte{8,5,0,255,6,7})
    shortened := raw.TrimSuffix(base[1:4:8], base[2:4])
    unchanged := raw.TrimSuffix(base[1:4:8], []byte{77})
    match := raw.ReplaceAll(base[1:4:8], base[2:4], base[4:5])
    noMatch := raw.ReplaceAll(base[1:4:8], []byte{99}, base[4:5])
    fmt.Println("caps",cap(shortened),cap(unchanged),cap(match),cap(noMatch))
    shortened[0] = 11
    shortened = append(shortened,12)
    unchanged[2] = 13
    match[1] = 14
    noMatch[2] = 15
    if !raw.Equal(base,[]byte{8,11,12,13,6,7}) {panic("wrong source backing")}
    if !raw.Equal(shortened,[]byte{11,12}) || !raw.Equal(match,[]byte{5,14}) || !raw.Equal(noMatch,[]byte{5,0,15}) {panic("wrong independent result")}
    emptyView := raw.TrimSuffix(base[:2], base[:2])
    if emptyView==nil || cap(emptyView)!=9 || len(emptyView)!=0 {panic("wrong empty suffix view")}
    emptyView=append(emptyView,9)
    if base[0]!=9 {panic("empty view does not share backing")}
    p := raw.ReplaceAll(note("one",[]byte("a")),note("two",[]byte("a")),note("three",[]byte("X")))
    q := raw.TrimSuffix(note("four",p),note("five",p))
    fmt.Println("from calls",len(p),len(q),q==nil)
}
GO
python3 - "$w/go/data.go" <<'PY'
import sys
values = [
    b'', b'a', b'aaaa', b'aaa\x00', b'a'*31, b'abc'*29,
    b'\x80\xbf', b'\xc0\xaf', b'\xff\xfe', b'\xc2',
    b'\xf0\x9f\x98', b'\xed\xa0\x80', b'\xf4\x90\x80\x80',
    'aéñ€😀�終'.encode(), b'\x00\xff\x00','😀😀'.encode(), b'xyz'*700,
]
values += [b'\xc3\xb1'+bytes((i,))+b'\x80\xef\xbf\xbd' for i in range(256)]
with open(sys.argv[1],'w') as f:
    f.write("package main\nfunc samples() []string { return []string{\n")
    for s in values:
        f.write('"'+''.join(r'\x%02x'%b for b in s)+'",\n')
    f.write("}}\n")
PY
(cd "$w/go"; go build -buildvcs=false -gcflags=all=-d=variablemakethreshold=0 -o "$w/native-go" .)
"$w/native-go" >"$w/expected"
translate() {
    "$w/gopher" translate --source "$w/go" --package . --tests omit --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$w/$1"
}
translate rust
translate again
diff -ru "$w/rust" "$w/again"
python3 - "$w/rust/go2rust-stdlib-adapters.json" <<'PY'
import json,sys
with open(sys.argv[1]) as f: names=json.load(f)['provided']
for wanted in ('bytes.ReplaceAll (pinned Go heap profile)','bytes.TrimSuffix'):
    assert names.count(wanted)==1, names
PY
(cd "$w/rust"; cargo build --quiet --offline --locked; cargo build --quiet --offline --locked --release)
for mode in debug release; do
    (cd "$w/empty"; env -i PATH="$w/empty" "$w/rust/target/$mode/go2rust-output") >"$w/result"
    cmp "$w/expected" "$w/result"
done
# A copy instead of a shortened view must not pass even if the initial bytes match.
sed -i 's/src.view(None, Some(src.len() as usize - drop), None)/Slice::literal(src.to_vec()[..src.len() as usize - drop].to_vec())/' "$w/rust/src/go_std.rs"
(cd "$w/rust"; cargo build --quiet --offline --locked)
if (cd "$w/empty"; env -i PATH="$w/empty" "$w/rust/target/debug/go2rust-output") >"$w/mutant" 2>&1; then
    echo 'copying suffix view survived' >&2; exit 1
fi
grep -Fq 'wrong source backing' "$w/mutant"

if "$w/gopher" translate --source "$w/go" --package . --tests omit --postprocess none --out "$w/refused" >"$w/no-heap.log" 2>&1; then
    echo 'ReplaceAll without a known heap profile should refuse' >&2; exit 1
fi
grep -Fq 'bytes.ReplaceAll requires the pinned append heap profile' "$w/no-heap.log"
test ! -e "$w/refused"

rm "$w/go/data.go"
cat >"$w/go/main.go" <<'GO'
package main
import ("bytes"; "fmt")
func main() {
    x:=[]byte("xy")
    z:=bytes.TrimSuffix(x,[]byte("y"))
    z[0]='k'
    fmt.Println(string(x),string(z),cap(z))
}
GO
"$w/gopher" translate --source "$w/go" --package . --tests omit --postprocess none --out "$w/trim-only"
(cd "$w/trim-only"; cargo run --quiet --offline --locked) >"$w/trim-result"
grep -qx 'ky k 2' "$w/trim-result"
printf 'byte edits: Go/Rust match %s output rows, aliases and order; copying mutant rejected\n' "$(wc -l <"$w/expected")"
