#!/usr/bin/env bash
# Usage: [FIXED_ROW_RANGE_COMPILER=/path/to/go2rust] ./verify-fixed-record-value-range.sh [pre-range-fix-go2rust]
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd -P)
old=${1:-}
if [[ -n "$old" ]]; then old=$(realpath -e -- "$old"); fi
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w"/{go-home,native-home,tools,tmp,results,source/{recursive,shared,semantics,ordinary}}
export HOME="$w/go-home" XDG_CONFIG_HOME="$w/go-home/config" TMPDIR="$w/tmp"
export GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
test "$(rustc --version | awk '{print $2}')" = '1.93.1'
go telemetry off
c=${FIXED_ROW_RANGE_COMPILER:-"$w/gopher"}
if [[ -z ${FIXED_ROW_RANGE_COMPILER:-} ]]; then
 (cd "$d"; GOGC=25 GOMEMLIMIT=550MiB go build -p 1 -buildvcs=false -trimpath -gcflags=example.invalid/go2rust/...=-l -o "$c" .)
fi
c=$(realpath -e -- "$c")
s="$w/source"
printf 'module example.org/fixed-row-range\ngo 1.26.0\n' >"$s/go.mod"
# Equivalent, pinned-toolchain reproduction of the reported recursion.
# This table fits the existing 64 KiB rule; the old per-frame clone did not.
cat >"$s/recursive/main.go" <<'GO'
package main

import "fmt"

type Row struct{ A, B int64 }

var table = [4096]Row{{1, 2}}

func sum(n int) int64 {
	if n == 0 {
		return 0
	}
	for _, row := range table {
		if row.A != 0 {
			return row.A + sum(n-1)
		}
	}
	return 0
}

func main() { fmt.Println(sum(128)) }
GO
cat >"$s/shared/rows.go" <<'GO'
package shared

type Row struct{ A, B int64 }

var Table = [5]Row{0: {1, 10}, 2: {3, 30}, {4, 40}, 4: {5, 50}}

func At(i int) Row { return Table[i] }
GO
cat >"$s/semantics/main.go" <<'GO'
package main

import (
	"fmt"
	tab "example.org/fixed-row-range/shared"
)

func main() {
	for i, value := range (tab.Table) {
		if i == 1 {
			continue
		}
		other := tab.At(i)
		fmt.Println("row", i, value.A, value.B, other.A)
		value.A = 99
		if i == 3 {
			break
		}
	}
	var i int
	var row tab.Row
	for i, row = range tab.Table {
		if i != 2 {
			continue
		}
		row.B = -8
		break
	}
	fmt.Println("assigned", i, row.A, row.B)
	copyValue := tab.Table
	copyValue[2] = tab.Row{A: 19}
	original := tab.At(2)
	fmt.Println("copies", copyValue[2].A, original.A, original.B)
	sum := 0
	for j := range tab.Table {
		if j == 3 {
			continue
		}
		sum += j
	}
	blank := 0
	for j, _ := range (tab.Table) {
		blank += j
		if j == 2 {
			break
		}
	}
	count := 0
	for range tab.Table {
		count++
	}
	fmt.Println("indexes", sum, blank, count)
}
GO
cat >"$s/ordinary/main.go" <<'GO'
package main

import "fmt"

type Row struct{ A int }

func input() [3]Row {
	fmt.Println("input")
	return [3]Row{{1}, {2}, {3}}
}

func main() {
	table := input()
	for i, row := range table {
		fmt.Println(i, row.A)
		table[2] = Row{A: 99}
	}
	x, y := 0, 0
	for i := range input() {
		x += i
	}
	for i, _ := range input() {
		y += i
	}
	fmt.Println("index totals", x, y)
}
GO
printf '128\n' >"$w/results/recursive.expected"
cat >"$w/results/semantics.expected" <<'LINES'
row 0 1 10 1
row 2 3 30 3
row 3 4 40 4
assigned 2 3 -8
copies 19 3 30
indexes 7 3 5
LINES
cat >"$w/results/ordinary.expected" <<'LINES'
input
0 1
1 2
2 3
input
input
index totals 3 3
LINES
translate(){
 "$1" translate --source "$s" --package "./$2" --tests omit --postprocess none --out "$w/$3"
}
for mode in recursive semantics ordinary; do
 (cd "$s"; go build -p 1 -buildvcs=false -o "$w/go-$mode" "./$mode")
 (ulimit -s 8192; "$w/go-$mode") >"$w/results/$mode.go"
 cmp "$w/results/$mode.expected" "$w/results/$mode.go"
 translate "$c" "$mode" "rust-$mode"
done
translate "$c" recursive repeated
diff -rq "$w/rust-recursive" "$w/repeated"
if [[ -n "$old" ]]; then
 translate "$old" recursive old-recursive
 translate "$old" ordinary old-ordinary
 diff -rq "$w/old-ordinary" "$w/rust-ordinary"
 grep -Fq 'let _grange = ' "$w/old-recursive/src/ported/recursive/main.rs"
fi
python3 -I - "$w" <<'PY'
from pathlib import Path
import re, sys
w = Path(sys.argv[1])
leaf = lambda mode: (w/f"rust-{mode}"/"src/ported"/mode/"main.rs").read_text()
read = '.with(|_g_table| _g_table.get(_gri as usize).expect("array index out of range").clone());'
recursive, semantics, ordinary = (leaf(n) for n in ("recursive", "semantics", "ordinary"))
assert recursive.count(read) == 1 and not "let _grange = " in recursive
assert recursive.index(read) < recursive.index("::g_sum(", recursive.index(read))
assert semantics.count(read) == 2 and not "let _grange = " in semantics
assert ".with(|_g_global| _g_global.clone())" in semantics # explicit whole-array copy
assert ordinary.count("let _grange = ") == 1
assert "_grange[_gri as usize].clone()" in ordinary
assert len(re.findall(r"let _ = .*::g_input\(\);", ordinary)) == 2 # both evaluated index-only operands
PY
rm -rf -- "$s"
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
if PATH="$w/tools" command -v go >/dev/null; then
 echo 'Go unexpectedly available on the native Rust PATH' >&2
 exit 1
fi
native(){
 (ulimit -c 0; ulimit -s 8192; cd "$w/$1"; shift; env -i PATH="$w/tools" HOME="$w/native-home" TMPDIR="$w/tmp" CARGO_HOME="$w/native-home/cargo" \
  CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@")
}
if [[ -n "$old" ]]; then
 native old-recursive build --locked --offline --quiet
 if (ulimit -c 0; ulimit -s 8192; env -i PATH="$w/tools" HOME="$w/native-home" "$w/old-recursive/target/debug/go2rust-output") >"$w/results/old-debug.out" 2>"$w/results/old-debug.err"; then
  echo 'Expected the old debug compiler to retain the 64 KiB frame blowup' >&2
  exit 1
 fi
 test ! -s "$w/results/old-debug.out"
 grep -Fq 'stack overflow' "$w/results/old-debug.err"
 echo 'BASELINE: old debug Rust overflows with an 8 MiB stack'
fi
for profile in debug release; do
 flags=(); [[ "$profile" != release ]] || flags=(--release)
 for mode in recursive semantics ordinary; do
  native "rust-$mode" run --locked --offline --quiet "${flags[@]}" >"$w/results/$mode.$profile"
  cmp "$w/results/$mode.go" "$w/results/$mode.$profile"
 done
done
if [[ -n ${FIXED_ROW_RANGE_REPLAY_OUT:-} ]]; then
 mkdir -- "$FIXED_ROW_RANGE_REPLAY_OUT"
 cp -- "$w/results/"* "$FIXED_ROW_RANGE_REPLAY_OUT/"
fi
sha256sum "$w/results/"*.go
echo 'PASS: exact immutable table value ranges clone one row; Go/debug/release match at 8 MiB; ordinary snapshots preserved'
