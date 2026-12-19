#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
export GOWORK=off GOTOOLCHAIN=local GOPROXY=off GOFLAGS= GOAMD64=v1
mkdir -p "$w/go" "$w/empty"
printf 'module example.org/slice-copy-control\ngo 1.26.0\n' >"$w/go/go.mod"
cat >"$w/go/main.go" <<'GO'
package main

import (
	"fmt"
	"strings"
)

func show(label string, xs []string) {
	fmt.Println(label, len(xs), cap(xs), strings.Join(xs, "|"))
}

func main() {
	forward := []string{"a", "β", "c", "d", "e", "f"}
	n0 := copy(forward[1:5], forward[:4])
	fmt.Println(n0)
	show("forward overlap", forward)
	back := []string{"a", "β", "c", "d", "e", "f"}
	n1 := copy(back[0:4], back[1:5])
	fmt.Println(n1)
	show("back overlap", back)

	var nils []string
	src := []string{"A", "\xff\x00", "k", "l"}
	own := make([]string, 2, 7)
	n2 := copy(own, src)
	fmt.Println(n2)
	show("cross-bank copy", own)
	show("separate inplace", append(own, src...))
	show("empty source", append(own, nils...))
	show("nil head", append(nils, src...))
	overlap := []string{"a", "b", "c", "d", "e", "f", "g"}
	show("same bank", append(overlap[:2:7], overlap[1:5]...))
	show("same backing changed", overlap)

	grow := []string{"a", "b", "c", "d", "e", "f", "g"}
	moved := append(grow[:2:2], grow[1:5]...)
	moved[0] = "h"
	show("same bank grow", moved)
	show("old bank preserved", grow)

	disjoint := src[:1:1]
	more := append(disjoint, forward...)
	more[0] = "J"
	show("cross-bank grow", more)
	show("source bank unchanged", src)
	grown := append(back[:2:2], []string{}...)
	show("zero tail no alloc", grown)
}
GO
compiler=${1:-}
if [[ -z "$compiler" ]];then
 (cd "$d";go build -buildvcs=false -trimpath -o "$w/compiler" .)
 compiler="$w/compiler"
fi
(cd "$w/go";go build -buildvcs=false -gcflags=all=-d=variablemakethreshold=0 -o "$w/go-run" .)
"$w/go-run" >"$w/expected"
"$compiler" translate --source "$w/go" --append-profile go1.26.3-linux-amd64-v1-heap --out "$w/rust"
for profile in debug release;do
 flags=();if [[ $profile == release ]];then flags=(--release);fi
 cargo build --offline --locked "${flags[@]}" --manifest-path "$w/rust/Cargo.toml"
 (cd "$w/empty";env -i PATH="$w/empty" "$w/rust/target/$profile/go2rust-output") >"$w/observed"
 cmp "$w/expected" "$w/observed"
done
# Damaging either alias branch must fail the unchanged fixture. Guard
# against validating only the disjoint fast paths or the growing case.
rt="$w/rust/src/go_slice.rs"
cp "$rt" "$w/original-runtime.rs"
for fn in copy_from append_slice;do
 python3 - "$w/original-runtime.rs" "$rt" "$fn" <<'PY_MUTATION'
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
fn=s.index("pub fn "+sys.argv[3]+"(")
i=s.index("if Rc::ptr_eq(dst, src)",fn)
Path(sys.argv[2]).write_text(s[:i]+s[i:].replace("if Rc::ptr_eq(dst, src)","if false",1))
PY_MUTATION
 cargo build --offline --locked --manifest-path "$w/rust/Cargo.toml"
 if (cd "$w/empty";env -i PATH="$w/empty" "$w/rust/target/debug/go2rust-output") >"$w/negative.out" 2>"$w/negative.err";then exit 1;fi
 grep -q 'already borrowed' "$w/negative.err"
done
echo 'PASS: non-Copy Go strings, forward/reverse overlap, disjoint copies, shared and disjoint append with and without growth, nil/empty, optional capacity unchanged; broken alias branches rejected'
