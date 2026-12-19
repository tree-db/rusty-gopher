#!/usr/bin/env bash
# Compare contents, capacity, nil/empty and format effects before any
# claim that the final bytes can be safely moved out of a local buffer.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
unset CARGO_TARGET_DIR
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
export RUSTFLAGS="-Awarnings"
(cd "$d"; go build -buildvcs=false -trimpath -o "$w/gopher" .)
mkdir "$w/go" "$w/empty"
printf 'module example.org/ownedbuffer\ngo 1.26.0\n' >"$w/go/go.mod"
cat >"$w/go/main.go" <<'GO'
package main
import ( "bytes"; f "fmt" )

func marker(x int) string { f.Println("arg",x); return "λ\xff\x00" }
func num(x int) int { f.Println("num",x); return x }

func run(size, mode int) []byte {
    var buf bytes.Buffer
    if size < 0 {
        return buf.Bytes()
    }
    if mode & 1 == 0 {
        n,err:=buf.Write(nil)
        f.Println("empty",n,err==nil)
    }
    payload:=bytes.Repeat([]byte{0xfc,'\n','x',0,0x81},size)
    if mode & 2 == 0 {
        n,err:=buf.Write(payload)
        f.Println("bulk",n,err==nil)
    } else {
        for off:=0; off<len(payload); {
            next:=off+97
            if next>len(payload) {next=len(payload)}
            n,err:=buf.Write(payload[off:next])
            off+=n
            if err!=nil {return buf.Bytes()}
        }
    }
    if mode & 4 != 0 {
        n,err:=f.Fprintf(&buf, "%s %d %%\n",marker(size),num(-size))
        f.Println("formatted",n,err==nil)
        count,er:=buf.WriteString("last\x80")
        f.Println("text",count,er==nil)
    }
    return buf.Bytes()
}

func main(){
    for _,size:=range []int{-1,0,1,12,13,15,16,22,23,25,26,50,51,52,100,101,
        254,255,256,700,1024,4096,6552,6553,6554,6555,8000,13107,13108,20001} {
        for mode:=0;mode<8;mode++ {
            value:=run(size,mode)
            k,h:=0,0
            for _,b:=range value {h=h*31+int(b)}
            full:=value[:cap(value)]
            for _,b:=range full[len(value):] {k+=int(b)}
            f.Println(size,mode,value==nil,len(value),cap(value),h,k)
            if len(full)>0 {
                j:=len(full)-1
                old:=full[j]
                full[j]=77
                again:=value[:cap(value)]
                now:=again[j]
                f.Println("tail",old,now)
            }
        }
    }
}
GO
translate() {
    "$w/gopher" translate --source "$1" --package . --tests omit --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$2"
}
(cd "$w/go"; go build -buildvcs=false -gcflags=all=-d=variablemakethreshold=0 -o "$w/native-go" .)
"$w/native-go" >"$w/expected"
translate "$w/go" "$w/rust"
python3 - "$w/rust/go2rust-owned-buffer.json" <<'PY'
import json,sys
with open(sys.argv[1]) as f: p=json.load(f)
assert p["sha256"]=="4457385c174f963728d57902c5b474dacf5c2b7226f103045371a2b4cde7f119"
assert p["scope"]=="write-only local values with terminal Bytes transfer"
PY
(cd "$w/rust"; cargo build --quiet --offline --locked; cargo build --quiet --offline --locked --release)
for mode in debug release; do
    (cd "$w/empty"; env -i PATH="$w/empty" "$w/rust/target/$mode/go2rust-output") >"$w/result"
    cmp "$w/expected" "$w/result"
done
grep -F 'Some(Rc::new(RefCell::new(self.data)))' "$w/rust/src/go_slice.rs" >/dev/null
grep -E '^ +64$' "$w/rust/src/go_slice.rs" >/dev/null
sed -i 's/^                64$/                80/' "$w/rust/src/go_slice.rs"
(cd "$w/rust"; cargo build --quiet --offline --locked)
(cd "$w/empty"; env -i PATH="$w/empty" "$w/rust/target/debug/go2rust-output") >"$w/mutant"
if cmp -s "$w/expected" "$w/mutant"; then
    echo 'incorrect Buffer capacity survived' >&2; exit 1
fi
reject() {
    local kind=$1 step=$2 why=$3
    mkdir "$w/$kind"
    cp "$w/go/go.mod" "$w/$kind/go.mod"
    cat >"$w/$kind/main.go" <<GO
package main
import "bytes"
func run() []byte {
    var buf bytes.Buffer
    $step
    return buf.Bytes()
}
func main(){run()}
GO
    (cd "$w/$kind"; go build -buildvcs=false -o "$w/go-$kind" .)
    if translate "$w/$kind" "$w/denied-$kind" >"$w/$kind.log" 2>&1; then
        echo "$kind was not rejected" >&2; exit 1
    fi
    grep -F "$why" "$w/$kind.log" >/dev/null || { cat "$w/$kind.log"; exit 1; }
    test ! -e "$w/denied-$kind"
}
reject view 'p:=buf.Bytes(); if len(p)>0{p[0]=10}' 'sole direct return expression'
reject address 'p:=&buf; p.WriteString("alias")' 'copied, captured, or passed'
reject copy 'fresh:=buf; fresh.WriteString("copy")' 'copied, captured, or passed'
reject capture 'f:=func(){buf.WriteString("child")}; f()' 'copied, captured, or passed'
reject read 'buf.Read([]byte{})' 'permits only Write, WriteString, and terminal Bytes'
printf 'owned Buffer: %s exact outputs per profile; capacity mutant and 5 unsupported cases caught\n' "$(wc -l <"$w/expected")"
