#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
# An optional compiler override lets the same witness run against the prior
# translator to document the exact support we are preserving.
if [[ $# = 1 ]]; then compiler=$1; else
 compiler="$w/rusty"
 (cd "$d";go build -buildvcs=false -trimpath -o "$compiler" .)
fi
g="$w/go"; mkdir -p "$g/rows" "$g/cmd"
printf 'module example.org/legacy-record-slices\ngo 1.26.0\n' >"$g/go.mod"
cat >"$g/rows/rows.go" <<'GO'
package rows

type Row struct { V int }
var Rows = []Row{}
var Zero []Row
var privateRows []Row = ([]Row{})
var zero []Row
GO
cat >"$g/rows/observation.go" <<'GO'
package rows
import "fmt"
func PrintPrivate() {
 fmt.Println(len(privateRows),cap(privateRows),privateRows==nil)
 fmt.Println(len(zero),cap(zero),zero==nil)
}
GO
cat >"$g/cmd/main.go" <<'GO'
package main
import (
 "fmt"
 "example.org/legacy-record-slices/rows"
)
func main() {
 fmt.Println(len(rows.Rows),cap(rows.Rows),rows.Rows==nil)
 fmt.Println(len(rows.Zero),cap(rows.Zero),rows.Zero==nil)
 rows.PrintPrivate()
}
GO
(cd "$g";go build -buildvcs=false -o "$w/go-run" ./cmd)
"$w/go-run" >"$w/go.out"
# The observation file describes the Go values only, not translatable uses of
# global slices. Isolate the declarations supported by the previous release.
rm "$g/rows/observation.go"
"$compiler" translate --source "$g" --package ./rows --out "$w/rust"
pkg=$(sed -n 's/^pub mod \(p_[a-f0-9]*\);$/\1/p' "$w/rust/src/lib.rs")
mkdir "$w/rust/examples"
cat >"$w/rust/examples/downstream.rs" <<RS
use go2rust_output::$pkg::{g_Rows,g_Zero,g_privateRows,g_zero,g_Row};
fn observe(s: &go2rust_output::go_slice::Slice<g_Row>) {
  println!("{} {} {}",s.len(),s.cap(),s.is_nil());
}
fn main() {
  g_Rows.with(observe);
  g_Zero.with(observe);
  g_privateRows.with(observe);
  g_zero.with(observe);
}
RS
for mode in debug release;do
 flags=(); if [[ "$mode" = release ]];then flags=(--release);fi
 RUSTFLAGS=-Dprivate_interfaces cargo run --quiet --offline --locked "${flags[@]}" --manifest-path "$w/rust/Cargo.toml" --example downstream >"$w/rust.out"
 cmp "$w/go.out" "$w/rust.out"
done
echo 'PASS: legacy non-generic record-slice globals preserve public Rust names and Go nil/empty semantics in debug and release'

# Retain the known restrictions on new tables. The optional old translator
# mode checks only the compatibility witness, not the new diagnostics.
[[ $# = 0 ]] || exit 0
mkdir "$g/bad"
for case in generic-zero generic-empty-exported ordinary-full-exported ordinary-nil; do
 case "$case" in
 generic-zero) src='type record[T any] struct{V T}; var rows []record[int]' ;;
 generic-empty-exported) src='type record[T any] struct{V T}; var Rows = []record[int]{}' ;;
 ordinary-full-exported) src='type Row struct{V int}; var Rows = []Row{{1}}' ;;
 ordinary-nil) src='type Row struct{V int}; var Rows []Row = nil' ;;
 esac
 printf 'package bad\n%s\n' "$src" >"$g/bad/bad.go"
 (cd "$g";go build -buildvcs=false ./bad)
 if "$compiler" translate --source "$g" --package ./bad --out "$w/reject" >"$w/reject.log" 2>&1; then exit 1;fi
 grep -Fq '"code":"unsupported"' "$w/reject.log"
 grep -Fq 'record table requires' "$w/reject.log"
 test ! -e "$w/reject"
done
echo 'PASS: generic, populated, and nonliteral global table restrictions remain enforced'
