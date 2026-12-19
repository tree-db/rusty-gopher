#!/usr/bin/env bash
# Pin Go semantics and optionally show the original failures with old
# translators. Unsupported programs must not publish partial crates.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
old=${1:-}
old_path=${2:-}
if [[ -n $old ]]; then old=$(realpath "$old"); fi
if [[ -n $old_path ]]; then old_path=$(realpath "$old_path"); fi
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
test "$(go env GOVERSION GOOS GOARCH | paste -sd /)" = go1.26.3/linux/amd64
profile=go1.26.3-linux-amd64-v1-heap
flag=-gcflags=all=-d=variablemakethreshold=0
(cd "$d"; go build -p 1 -buildvcs=false -trimpath -o "$w/gopher" .)
mkdir -p "$w/go/"{trim,record,plain-record,split,order,ok,base,base-ok,glob/testdata,glob-ok/testdata} "$w/empty"
for path in "$w/go/"*; do
    printf 'module example.org/stringviews\ngo 1.26.0\n' >"$path/go.mod"
done

cat >"$w/go/trim/main.go" <<'GO'
package main
import ("fmt"; str "strings")

//go:noinline
func view(s string) string { return str.TrimSpace(s) }

//go:noinline
func converted(s string) []byte { return []byte(view(s)) }

func main() {
    q:=converted(" abc ")
    fmt.Println(len(q),cap(q))
    t:=q[:4]
    fmt.Println(len(t),int(t[2]),int(t[3]))
}
GO
cat >"$w/go/record/main.go" <<'GO'
package main
import ("fmt"; "strings")

type Row struct{ Value []byte }

//go:noinline
func rows(s string) []Row { return []Row{{Value: []byte(strings.TrimSpace(s))}} }
func main() {
    r:=rows(" abc ")
    q:=r[0].Value
    fmt.Println(len(q),cap(q))
    t:=q[:4]
    fmt.Println(len(t),int(t[2]),int(t[3]))
}
GO
cat >"$w/go/plain-record/main.go" <<'GO'
package main
import "fmt"

type Row struct{ Value []byte }

//go:noinline
func rows(s string) []Row { return []Row{{Value: []byte(s)}} }
func main() {
    r:=rows("abc")
    q:=r[0].Value
    fmt.Println(len(q),cap(q))
    t:=q[:4]
    fmt.Println(len(t),int(t[2]),int(t[3]))
}
GO
cat >"$w/go/split/main.go" <<'GO'
package main
import ("fmt"; "strings")

//go:noinline
func part(s string) string {
    parts:=strings.SplitAfter(s,"|")
    return parts[0]
}

//go:noinline
func converted(s string) []byte { return []byte(part(s)) }
func main() {
    q:=converted("ab|cd")
    fmt.Println(len(q),cap(q))
    t:=q[:4]
    fmt.Println(len(t),int(t[2]),int(t[3]))
}
GO
cat >"$w/go/order/main.go" <<'GO'
package main
import ("fmt"; str "strings")

func mark() string {
    fmt.Println("mark before bounds check")
    return ","
}

//go:noinline
func split(i int) []string {
    a:=[1]string{"a,b"}
    return str.SplitAfter(a[i], mark())
}
func main() { fmt.Println(len(split(3))) }
GO
cat >"$w/go/ok/main.go" <<'GO'
package main
import ("fmt"; str "strings")

type Row struct{ Value []byte }

func first() string { fmt.Println("first"); return "a,b" }
func mark() string { fmt.Println("mark"); return "," }

func indexed(i int) string {
    a:=[1]string{"a,b"}
    p:=str.SplitAfter(a[i], ",")
    return p[0]
}

func explicit(s string) []Row {
    v:=str.TrimSpace(s)
    b:=make([]byte,len(v),8)
    copy(b,[]byte(v))
    return []Row{{Value:b}}
}

func main() {
    ordered:=str.SplitAfter(first(),mark())
    safeIndex:=indexed(0)
    fmt.Println(len(ordered),ordered[1],safeIndex)
    r:=explicit(" ab ")
    q:=r[0].Value
    q[0]='X'
    t:=q[:4]
    fmt.Println(len(q),cap(q),string(t[:2]),int(t[2]),int(t[3]))
    visibleLength:=len([]byte(str.TrimSpace(" cd ")))
    literal:=string([]byte("literal"))
    fmt.Println(visibleLength,literal)
}
GO

# Separate graphs ensure that Base and Glob each activate the typed guard
# without TrimSpace, SplitAfter or a byte-slice record to do it for them.
cat >"$w/go/base/main.go" <<'GO'
package main
import ("fmt"; p "path/filepath")

func F(s string) int {
    b:=[]byte(p.Base(s))
    b[0]=42
    return len(b[:4])
}
func main(){fmt.Println(F("x/a"))}
GO
cat >"$w/go/base-ok/main.go" <<'GO'
package main
import ("fmt"; p "path/filepath")

func report(s string) {
    v:=p.Base(s)
    q:=make([]byte,len(v),8)
    copy(q,[]byte(v))
    count:=len([]byte(p.Base(s)))
    text:=string([]byte(p.Base(s)))
    fmt.Println(count,text,cap(q),int(q[:4][3]))
}
func main(){report("x/a")}
GO
printf 'fixture only\n' >"$w/go/glob/testdata/a"
cp "$w/go/glob/testdata/a" "$w/go/glob-ok/testdata/a"
cat >"$w/go/glob/main.go" <<'GO'
package main
import ("fmt"; p "path/filepath")

func F() int {
    paths,e:=p.Glob("testdata/*")
    if e!=nil || len(paths)!=1 {return -1}
    b:=[]byte(paths[0])
    b[0]=42
    return len(b[:12])
}
func main(){fmt.Println(F())}
GO
cat >"$w/go/glob-ok/main.go" <<'GO'
package main
import ("fmt"; p "path/filepath")

func main(){
    paths,e:=p.Glob("testdata/*")
    if e!=nil || len(paths)!=1 {panic("expected one fixture")}
    n:=len([]byte(paths[0]))
    q:=make([]byte,n,16)
    copy(q,[]byte(paths[0]))
    text:=string([]byte(paths[0]))
    fmt.Println(n,text,cap(q),int(q[:12][11]))
}
GO

translate() {
    local selection=(--tests omit)
    if [[ $2 == glob || $2 == glob-ok ]];then
        selection=(--tests include --test-fixtures testdata)
    fi
    "$1" translate --source "$w/go/$2" --package . "${selection[@]}" --postprocess none --append-profile "$profile" --out "$w/$3"
}
native() {
    local src=$1 mode=$2 flags=()
    if [[ $mode == release ]]; then flags+=(--release); fi
    RUSTFLAGS=-Awarnings cargo build --offline --locked --quiet "${flags[@]}" \
        --manifest-path "$w/$src/Cargo.toml" --target-dir "$w/target-$src"
    (cd "$w/empty"; env -i PATH="$w/empty" "$w/target-$src/$mode/go2rust-output")
}
for src in trim record plain-record split order ok base base-ok glob glob-ok; do
    (cd "$w/go/$src"; go build -p 1 -buildvcs=false "$flag" -o "$w/go-$src" .)
done
for src in trim record plain-record split; do
    "$w/go-$src" >"$w/go-$src.out"
    third=99
    if [[ $src == split ]]; then third=124; fi
    printf '3 8\n4 %s 0\n' "$third" >"$w/cap"
    cmp "$w/cap" "$w/go-$src.out"
    if [[ -n $old ]]; then
        translate "$old" "$src" "old-$src"
        if native "old-$src" debug >"$w/old.out" 2>"$w/old.err"; then
            echo "expected original Rust $src to trap" >&2; exit 1
        fi
        grep -Fxq '3 3' "$w/old.out"
        grep -Fq 'slice bounds out of range' "$w/old.err"
    fi
    if translate "$w/gopher" "$src" "refused-$src" >"$w/denial" 2>&1; then
        echo "capacity-visible conversion translated: $src" >&2; exit 1
    fi
    grep -Fq 'dynamic string-to-byte conversion may expose unmodeled slice capacity' "$w/denial"
    test ! -e "$w/refused-$src"
done
if "$w/go-order" >"$w/go-order.out" 2>"$w/go-order.err"; then
    echo 'expected the original Go bounds panic' >&2; exit 1
fi
grep -Fxq 'mark before bounds check' "$w/go-order.out"
grep -Fq 'index out of range' "$w/go-order.err"
if [[ -n $old ]]; then
    translate "$old" order old-order
    if native old-order debug >"$w/old-order.out" 2>"$w/old-order.err"; then
        echo 'expected the original Rust bounds panic' >&2; exit 1
    fi
    test ! -s "$w/old-order.out" # Previously skipped the observable call.
    grep -Fq 'index out of bounds' "$w/old-order.err"
fi
if translate "$w/gopher" order refused-order >"$w/denial" 2>&1; then
    echo 'ambiguous SplitAfter order translated' >&2; exit 1
fi
grep -Fq 'string adapter arguments mix calls with potentially trapping operands' "$w/denial"
test ! -e "$w/refused-order"

"$w/go-ok" >"$w/go-ok.out"
printf 'first\nmark\n2 b a,\n2 8 Xb 0 0\n2 literal\n' >"$w/want-ok"
cmp "$w/want-ok" "$w/go-ok.out"
translate "$w/gopher" ok ok
for src in base glob; do
    (cd "$w/go/$src"; "$w/go-$src") >"$w/go-$src.out"
    if [[ $src == base ]];then
        grep -Fxq '4' "$w/go-$src.out"
        api=Base
    else
        grep -Fxq '12' "$w/go-$src.out"
        api=Glob
    fi
    if [[ -n $old_path ]];then
        translate "$old_path" "$src" "old-$src"
        for mode in debug release;do
            if native "old-$src" "$mode" >"$w/old.out" 2>"$w/old.err";then
                echo "expected old Rust $src $mode to trap" >&2; exit 1
            fi
            grep -Fq 'slice bounds out of range' "$w/old.err"
        done
    fi
    if translate "$w/gopher" "$src" "refused-$src" >"$w/denial" 2>&1; then
        echo "capacity-visible path conversion translated: $src" >&2; exit 1
    fi
    grep -Fq "dynamic string-to-byte conversion may expose unmodeled slice capacity in a graph using path/filepath.$api" "$w/denial"
    test ! -e "$w/refused-$src"
done
(cd "$w/go/base-ok"; "$w/go-base-ok") >"$w/go-base-ok.out"
(cd "$w/go/glob-ok"; "$w/go-glob-ok") >"$w/go-glob-ok.out"
grep -Fxq '1 a 8 0' "$w/go-base-ok.out"
grep -Fxq '10 testdata/a 16 0' "$w/go-glob-ok.out"
translate "$w/gopher" base-ok base-ok
translate "$w/gopher" glob-ok glob-ok
rm -rf "$w/go"
for src in ok base-ok glob-ok;do
    for mode in debug release; do
        native "$src" "$mode" >"$w/$mode.out"
        cmp "$w/go-$src.out" "$w/$mode.out"
    done
done
printf 'PASS: pinned Go capacity and atomic typed refusals for trim/split/record/Base/Glob, exact supported views and call order in Rust debug/release\n'
