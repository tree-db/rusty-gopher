#!/usr/bin/env bash
# Only audited read-only byte pipelines may pass beside mutable reads.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
unset CARGO_TARGET_DIR
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
export RUSTFLAGS="-Awarnings"
(cd "$d"; go build -buildvcs=false -trimpath -o "$w/gopher" .)
mkdir "$w/go" "$w/empty"
printf 'module example.org/readonlybytes\ngo 1.26.0\n' >"$w/go/go.mod"
cat >"$w/go/main.go" <<'GO'
package main
import ("bytes"; "fmt")

type Record struct{ Data []byte }
func pipeline(source []byte) []byte {
    local := bytes.ReplaceAll(source, []byte{0xff,0}, []byte("λ"))
    local = bytes.TrimSuffix(local, []byte{4})
    return local
}
func aliasView(source []byte) []byte {
    return bytes.TrimSuffix(source, []byte{4})
}
func observe(left byte, mid []byte, right byte) []byte {
    fmt.Println(left, right, len(mid), cap(mid), string(mid))
    return mid
}
func main() {
    for _,b := range []byte{0,0x80,0xff,4,6,16} {
        p := &Record{Data: []byte{b,0,0xff,0,4}}
        fresh:=observe(p.Data[0],pipeline(p.Data),p.Data[4])
        fresh[0]=99
        first:=p.Data[0]
        fmt.Println("fresh",first)
        alias:=observe(p.Data[0],aliasView(p.Data),p.Data[4])
        alias[0]=77
        first=p.Data[0]
        fmt.Println("alias",first)
    }
}
GO
translate() {
    "$w/gopher" translate --source "$1" --package . --tests omit --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$2"
}
(cd "$w/go"; go build -buildvcs=false -gcflags=all=-d=variablemakethreshold=0 -o "$w/native-go" .)
"$w/native-go" >"$w/expected"
translate "$w/go" "$w/rust"
(cd "$w/rust"; cargo build --quiet --offline --locked; cargo build --quiet --offline --locked --release)
for mode in debug release; do
    (cd "$w/empty"; env -i PATH="$w/empty" "$w/rust/target/$mode/go2rust-output") >"$w/result"
    cmp "$w/expected" "$w/result"
done
reject() {
    local kind=$1 body=$2 call=$3
    mkdir "$w/$kind"
    cp "$w/go/go.mod" "$w/$kind/go.mod"
    cat >"$w/$kind/main.go" <<GO
package main
import "bytes"
type Record struct{ Data []byte }
func normal(a []byte) []byte { return bytes.TrimSuffix(a, []byte{4}) }
func transform(a []byte) []byte { $body }
func combine(a byte,b []byte) byte { return a+b[0] }
func main(){
    p:=&Record{Data:[]byte{1,4}}
    _=combine(p.Data[0], $call)
}
GO
    (cd "$w/$kind"; go build -buildvcs=false -o "$w/go-$kind" .)
    if translate "$w/$kind" "$w/denied-$kind" >"$w/$kind.log" 2>&1; then
        echo "$kind was not rejected" >&2; exit 1
    fi
    grep -F 'separate a map, pointer or slice read from sibling calls' "$w/$kind.log" >/dev/null
    test ! -e "$w/denied-$kind"
}
reject alias-store 'alias:=a; alias[0]=8; return bytes.TrimSuffix(a,[]byte{4})' 'transform(p.Data)'
reject append-store 'return append(a[:0],byte(9))' 'transform(p.Data)'
reject dirty-operand 'a[0]=9; return a' 'normal(transform(p.Data))'
printf 'readonly byte effects: %s exact outputs/profile; aliased byte stores, append, and effects in arguments refused\n' "$(wc -l <"$w/expected")"
