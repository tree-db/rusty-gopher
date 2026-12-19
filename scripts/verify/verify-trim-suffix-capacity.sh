#!/usr/bin/env bash
# Qualify the exact suffix-view capacity bug, explicit storage, and direct
# contents-only conversions. Optional argument is the unpatched translator.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
old=${1:-}
if [[ -n $old ]]; then old=$(realpath "$old"); fi
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
export CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
export GOMAXPROCS=1
test "$(go env GOVERSION GOOS GOARCH | paste -sd /)" = go1.26.3/linux/amd64
profile=go1.26.3-linux-amd64-v1-heap
flag=-gcflags=all=-d=variablemakethreshold=0
(cd "$d"; go build -p 1 -buildvcs=false -trimpath -o "$w/gopher" .)
mkdir -p "$w/go/direct" "$w/go/flow/makebytes" "$w/go/cap" "$w/go/shadow" "$w/go/ok" "$w/go/legacy" "$w/empty"
for src in "$w/go/"*; do
    printf 'module example.org/trimcap\ngo 1.26.0\n' >"$src/go.mod"
done
cat >"$w/go/direct/main.go" <<'GO'
package main

import (
	b "bytes"
	"fmt"
	"strings"
)

//go:noinline
func trimmed(s string) []byte {
	return b.TrimSuffix([]byte(strings.TrimSpace(s)), []byte("c"))
}
func main() {
	s := trimmed(" abc ")
	fmt.Println(len(s), cap(s))
	extra := s[:4]
	fmt.Println(len(extra), int(extra[2]), int(extra[3]))
}
GO
cat >"$w/go/flow/makebytes/allocate.go" <<'GO'
package makebytes
import "strings"

//go:noinline
func Value(s string) []byte {
	b := []byte(strings.TrimSpace(s))
	return b
}
GO
cat >"$w/go/flow/main.go" <<'GO'
package main
import ("bytes"; "fmt"; "example.org/trimcap/makebytes")

//go:noinline
func view(s string) []byte {
	original := makebytes.Value(s)
	q := bytes.TrimSuffix(original, []byte("c"))
	return q
}
func main() {
	q := view(" abc ")
	fmt.Println(len(q),cap(q))
	ext := q[:4]
	fmt.Println(len(ext),int(ext[2]),int(ext[3]))
}
GO
cat >"$w/go/cap/main.go" <<'GO'
package main
import ("bytes"; "fmt")
func visible(s string) int { return cap(([]byte(s))) }
func main() {
    count:=visible("abc")
    suffix:=bytes.TrimSuffix([]byte("abc"), []byte("c"))
    fmt.Println(count,string(suffix))
}
GO
cat >"$w/go/shadow/main.go" <<'GO'
package main
import ("bytes"; "fmt")
func len(s []byte) int { return cap(s) }
func visible(s string) int { return len([]byte(s)) }
func main() {
    count:=visible("abc")
    suffix:=bytes.TrimSuffix([]byte("abc"), []byte("c"))
    fmt.Println(count,string(suffix))
}
GO
cat >"$w/go/ok/main.go" <<'GO'
package main
import (b "bytes"; "fmt"; "strings")

func safe(raw, needle string) {
	s := strings.TrimSpace(raw)
	m := make([]byte,len(s),9)
	n := copy(m, ([]byte(s)))
	q := b.TrimSuffix(m, []byte(needle))
	expanded := q[:4]
	fmt.Println("explicit",n,len(q),cap(q),int(expanded[2]),int(expanded[3]))
	q[0]='K'
	fmt.Println("alias",string(m))

	k := b.TrimSuffix([]byte("a" + "bc"), []byte("c"))
	a := k[:3]
	a[0]='X'
	fmt.Println("constant",len(k),cap(k),string(a),string(k))
	z := b.TrimSuffix([]byte{'q',0,'z'}, []byte("z"))
	ze := z[:3]
	fmt.Println("literal",len(z),cap(z),int(ze[1]),int(ze[2]))
	empty := b.TrimSuffix([]byte(""),[]byte(""))
	var absent []byte
	fmt.Println("empty",empty==nil,cap(empty),b.TrimSuffix(absent,nil)==nil)

	readLen := len([]byte(raw))
	chain := len(((b.TrimSuffix(b.TrimSuffix(([]byte(s)), []byte(needle)), []byte("b")))))
	copied := make([]byte,3)
	copy(copied,b.TrimSuffix([]byte(s),[]byte(needle)))
	// Check the independently safe local bounds before the calls; keep
	// the temporary conversion inside its contents-only consumer.
	copiedPrefix := copied[:2]
	eq := b.Equal(b.TrimSuffix([]byte(s),[]byte(needle)),copiedPrefix)
	edit := b.ReplaceAll([]byte(s),[]byte(needle),[]byte("!!!"))
	roundtrip := string(b.TrimSuffix([]byte(s), []byte(needle)))
	fmt.Println("consumers",readLen,chain,eq,string(edit),roundtrip)
}

func main() { safe(" abc ", "c") }
GO
cat >"$w/go/legacy/main.go" <<'GO'
package main
import "fmt"
func converted(s string) []byte { return []byte(s) }
func main() { fmt.Println(string(converted("unchanged"))) }
GO

translate() {
    "$1" translate --source "$w/go/$2" --package . --tests omit --postprocess none --out "$w/$3" "${@:4}"
}
run_rust() {
    local crate=$1 mode=$2 flags=()
    if [[ $mode == release ]]; then flags+=(--release); fi
    RUSTFLAGS=-Awarnings cargo build --offline --locked --quiet "${flags[@]}" \
        --manifest-path "$w/$crate/Cargo.toml" --target-dir "$w/target-$crate"
    (cd "$w/empty"; env -i PATH="$w/empty" "$w/target-$crate/$mode/go2rust-output")
}
for src in direct flow cap shadow ok legacy; do
    (cd "$w/go/$src"; go build -p 1 -buildvcs=false "$flag" -o "$w/go-$src" .)
    "$w/go-$src" >"$w/want-$src"
done
printf '2 8\n4 99 0\n' >"$w/cap-witness"
cmp "$w/cap-witness" "$w/want-direct"
cmp "$w/cap-witness" "$w/want-flow"

if [[ -n $old ]]; then
    translate "$old" direct old --append-profile "$profile"
    if run_rust old debug >"$w/old.out" 2>"$w/old.err"; then
        echo 'expected original Rust output to trap on a Go-legal reslice' >&2; exit 1
    fi
    grep -Fxq '2 3' "$w/old.out"
    grep -Fq 'slice bounds out of range' "$w/old.err"
fi
for src in direct flow cap shadow; do
    if translate "$w/gopher" "$src" "refused-$src" --append-profile "$profile" >"$w/refuse-$src" 2>&1; then
        echo "capacity-visible conversion translated: $src" >&2; exit 1
    fi
    grep -Fq 'dynamic string-to-byte conversion may expose unmodeled slice capacity' "$w/refuse-$src"
    test ! -e "$w/refused-$src"
done

translate "$w/gopher" ok ok --append-profile "$profile"
translate "$w/gopher" legacy legacy
printf 'explicit 3 2 9 99 0\nalias Kbc\nconstant 2 3 Xbc Xb\nliteral 2 3 0 122\nempty false 0 true\nconsumers 5 1 true ab!!! ab\n' >"$w/positive"
cmp "$w/positive" "$w/want-ok"
for profile in debug release; do
    run_rust ok "$profile" >"$w/got-$profile"
    cmp "$w/want-ok" "$w/got-$profile"
done
run_rust legacy debug >"$w/got-legacy"
cmp "$w/want-legacy" "$w/got-legacy"
printf 'PASS suffix-view capacity: Go len=2 cap=8 and [:4] legal; refused direct and aliased uncertain conversions; explicit storage, constants, and contents-only native parity\n'
