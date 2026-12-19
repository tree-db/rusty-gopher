#!/usr/bin/env bash
# Both proven representations may share a graph, not a buffer variable.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR
profile=go1.26.3-linux-amd64-v1-heap
test "$(go env GOVERSION GOOS GOARCH | paste -sd /)" = go1.26.3/linux/amd64
mkdir "$w/go" "$w/empty"
printf 'module example.org/buffer-ownership-mix\ngo 1.26.0\n' >"$w/go/go.mod"
cat >"$w/go/main.go" <<'GO'
package main

import ("bytes"; "fmt"; "strings")

func joined(s string) []byte {
    var exclusive bytes.Buffer
    var shared bytes.Buffer
    fresh:=bytes.NewBuffer(make([]byte,0,8))
    fresh.Write([]byte(s))
    p:=&shared
    fresh.WriteTo(p)
    shared.WriteRune('λ')
    payload:=p.String()
    exclusive.WriteString(payload)
    return exclusive.Bytes()
}

func directRead(s string) int {
    var b bytes.Buffer
    b.WriteRune('a')
    n,_:=b.Read([]byte(s))
    return n
}

func explicitRead(s string) string {
    var b bytes.Buffer
    b.Write([]byte("go"))
    length:=len(s)
    storage:=make([]byte,length,length+2)
    copy(storage,[]byte(s))
    view:=storage[:length+2]
    got,_:=b.Read(view)
    return string(view[:got])
}

func main() {
    for _,size:=range []int{0,1,7,8,31,32,33,100,511,512,2048,8192} {
        result:=joined(strings.Repeat("a\xff\x00",size))
        code:=0
        for _,b:=range result { code=code*31+int(b) }
        full:=result[:cap(result)]
        slack:=0
        for _,b:=range full[len(result):] { slack+=int(b) }
        full[cap(result)-1]=123
        same:=result[:cap(result)]
        tail:=same[cap(result)-1]
        input:=strings.Repeat("x",size)
        taken:=directRead(input)
        replay:=explicitRead(input)
        fmt.Println(size,len(result),cap(result),code,slack,tail,taken,replay)
    }
}
GO
compiler=${BUFFER_MIX_COMPILER:-"$w/gopher"}
if [[ -z ${BUFFER_MIX_COMPILER:-} ]]; then
 (cd "$d"; go build -p 1 -buildvcs=false -trimpath -o "$compiler" .)
fi
translate() {
 "$compiler" translate --source "$w/go" --package . --tests omit --append-profile "$profile" --postprocess none --out "$w/$1"
}
go_flags=(-p 1 -buildvcs=false -gcflags=all=-d=variablemakethreshold=0)
(cd "$w/go"; go run "${go_flags[@]}" .) >"$w/expected"
test "$(wc -l <"$w/expected")" -eq 12
translate rust
test -f "$w/rust/go2rust-owned-buffer.json"
grep -Fq 'bytes.NewBuffer (fresh owned empty capacity)' "$w/rust/go2rust-stdlib-adapters.json"
grep -Fq 'let mut g_exclusive = crate::go_slice::OwnedWriteBuffer::default();' "$w/rust/src/ported/main.rs"
grep -Fq 'let g_shared = crate::go_io::BytesBuffer::new();' "$w/rust/src/ported/main.rs"
for mode in debug release; do
 args=()
 [[ "$mode" != release ]] || args+=(--release)
 (cd "$w/rust"; RUSTFLAGS=-Awarnings cargo build --offline --locked --quiet "${args[@]}")
 (cd "$w/empty"; env -i PATH="$w/empty" "$w/rust/target/$mode/go2rust-output") >"$w/actual"
 cmp "$w/expected" "$w/actual"
done
reject() {
 cp "$w/go/main.go" "$w/base.go"
 printf '\n%s\n' "$2" >>"$w/go/main.go"
 (cd "$w/go"; go test "${go_flags[@]}" -count=1 .) >"$w/$1.go"
 if translate "$1" >"$w/$1.log" 2>&1; then
  echo "unexpected translation of $1" >&2; exit 1
 fi
 grep -Fq "$3" "$w/$1.log" || { cat "$w/$1.log" >&2; exit 1; }
 test ! -e "$w/$1"
 mv "$w/base.go" "$w/go/main.go"
}
reject alias-and-bytes 'func conflict() []byte {var b bytes.Buffer; p:=&b; p.WriteRune(120); return b.Bytes()}' \
 'owned bytes.Buffer cannot be copied, captured, or passed by address'
reject read-and-bytes 'func conflict() []byte {var b bytes.Buffer; b.Read(make([]byte,1)); return b.Bytes()}' \
 'owned bytes.Buffer permits only Write, WriteString, and terminal Bytes'
reject copied-shared 'func conflict() string {var b bytes.Buffer; b.WriteRune(120); copy:=b; return copy.String()}' \
 'bytes.Buffer cannot be assigned by value'
reject exposed-conversion 'func conflict(s string) int {b:=[]byte(s); return cap(b)}' \
 'dynamic string-to-byte conversion may expose unmodeled slice capacity'
# Each isolated graph exercises just one #24 admission; none has
# Diff-only owned .Bytes or a separate feature that could mask the check.
for feature in value-local owned-inline owned-adjacent pointer-len pointer-mutation spacing read-reslice; do
 import=bytes
 case "$feature" in
 value-local) use='var b bytes.Buffer; b.Read(make([]byte,1))';;
 owned-inline) use='b:=bytes.NewBuffer(make([]byte,0,8)); b.Write([]byte{1})';;
 owned-adjacent) use='seed:=make([]byte,0,8); b:=bytes.NewBuffer(seed); b.Write([]byte{1})';;
 pointer-len) use='b:=new(bytes.Buffer); b.Len()';;
 pointer-mutation) use='b:=new(bytes.Buffer); b.WriteRune(120)';;
 spacing) import=unicode; use="unicode.IsSpace(' ')";;
 read-reslice) use=;;
 esac
 cat >"$w/go/main.go" <<GO
package main
import ("$import"; "fmt")
//go:noinline
func examine(s string) {b:=[]byte(s); b[0]='x'; fmt.Println(len(b),cap(b),int(b[:2][1]))}
func main() {$use; examine("a")}
GO
 if [[ "$feature" == read-reslice ]]; then
  cat >"$w/go/main.go" <<'GO'
package main
import ("bytes"; "fmt")
//go:noinline
func examine(s string) {
 var b bytes.Buffer
 b.Write([]byte("go"))
 dst:=[]byte(s)
 dst[0]='x'
 n,e:=b.Read(dst[:2])
 if e!=nil { return }
 fmt.Println(n,string(dst[:2]))
}
func main() {examine("a")}
GO
 fi
 (cd "$w/go"; go run "${go_flags[@]}" .) >"$w/$feature.go"
 if translate "$feature" >"$w/$feature.log" 2>&1; then
  echo "capacity escape survived isolated feature $feature" >&2; exit 1
 fi
 grep -Fq 'dynamic string-to-byte conversion may expose unmodeled slice capacity' "$w/$feature.log"
 test ! -e "$w/$feature"
done
echo 'PASS: two actual buffer representations in one Go-free native crate, 12 observable content/capacity records per profile; dual-use buffer and seven isolated boundary probes refused'
