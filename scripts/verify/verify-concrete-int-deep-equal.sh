#!/usr/bin/env bash
set -euo pipefail
cli=$(realpath "${1:?compiled go2rust}")
out=${2:?new evidence directory}
mkdir -- "$out"
out=$(realpath "$out")
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
mkdir "$scratch/source"
cat >"$scratch/source/go.mod" <<'GO'
module example.invalid/concrete-int-deep-equal
go 1.26.3
GO
cat >"$scratch/source/main.go" <<'GO'
package main

import r "reflect"

func countBytes(raw string) int { return len(raw) }
func mark(n int) int { println(n); return n }
func take(a, b int, equal bool) { println(a, b, equal) }

func main() {
	println(countBytes("x\x00y"))
	var n, n2 []int
	empty := []int{}
	a := []int{1, 2, 3}
	alias := a
	equal := []int{1, 2, 3}
	other := []int{1, 2, 4}
	short := a[:2]
	prefix := []int{1, 2}
	shifted := a[1:]
	println(r.DeepEqual(n, n2))
	println(r.DeepEqual(n, empty))
	println(r.DeepEqual(empty, empty))
	println(r.DeepEqual(a, alias))
	println(r.DeepEqual(a, equal))
	println(r.DeepEqual(a, other))
	println(r.DeepEqual(a, short))
	println(r.DeepEqual(short, prefix))
	println(r.DeepEqual(short, shifted))
	a[1] = 7
	println(r.DeepEqual(a, alias))
	println(r.DeepEqual(a, equal))
	take(mark(1), mark(2), r.DeepEqual(a, alias))
}
GO
(cd "$scratch/source" && go build -o "$scratch/native" .)
"$scratch/native" >"$out/go.stdout" 2>"$out/go.stderr"
printf '%s\n' 3 true false true true true false false true false true false 1 2 '1 2 true' | cmp - "$out/go.stderr"
test ! -s "$out/go.stdout"
"$cli" translate --source "$scratch/source" --package . --tests omit --postprocess none --out "$scratch/generated"
cp -R "$scratch/source" "$out/source"
cp -R "$scratch/generated" "$out/generated"
grep -RqF '_g_deq_a.is_nil() == _g_deq_b.is_nil()' "$out/generated/src/ported"
mkdir "$scratch/tools" "$scratch/home"
sys="$(rustc --print sysroot)/bin"
[[ "$("$sys/rustc" --version)" == 'rustc 1.93.1 '* ]]
for tool in cargo rustc rustdoc; do ln -s "$sys/$tool" "$scratch/tools/$tool"; done
for tool in cc gcc as ar ld; do ln -s "$(command -v "$tool")" "$scratch/tools/$tool"; done
if PATH="$scratch/tools" command -v go >/dev/null; then exit 2; fi
for profile in debug release; do
  opt=(); [[ "$profile" != release ]] || opt=(--release)
  (cd "$scratch/generated"; timeout 90s env -i "PATH=$scratch/tools" "HOME=$scratch/home" "CARGO_HOME=$scratch/home/cargo"     CARGO_BUILD_JOBS=1 CARGO_NET_OFFLINE=true RUSTFLAGS=-Awarnings cargo run --offline --locked --quiet "${opt[@]}") >"$out/rust-$profile.stdout" 2>"$out/rust-$profile.stderr"
  cmp "$out/go.stdout" "$out/rust-$profile.stdout"
  cmp "$out/go.stderr" "$out/rust-$profile.stderr"
done

# Independent helper intentionally uses a string length, with no reflect
# expression or other operand beside it. The typed plan must already be
# known while emitting this helper, before main emits any DeepEqual.
python3 -IB - "$scratch/source/main.go" <<'PY'
import sys
from pathlib import Path
path = Path(sys.argv[1])
text = path.read_text()
needle = 'return len(raw)'
assert text.count(needle) == 1
path.write_text(text.replace(needle, 'return (len)(raw)'))
PY
(cd "$scratch/source" && go build -o "$scratch/parenthesized-go" .)
"$scratch/parenthesized-go" >"$out/parenthesized-go.stdout" 2>"$out/parenthesized-go.stderr"
cmp "$out/go.stdout" "$out/parenthesized-go.stdout"
cmp "$out/go.stderr" "$out/parenthesized-go.stderr"
status=0
"$cli" translate --source "$scratch/source" --package . --tests omit --postprocess none --out "$scratch/rejected-parenthesized" >"$out/parenthesized.stdout" 2>"$out/parenthesized.stderr" || status=$?
[[ "$status" == 2 && ! -e "$scratch/rejected-parenthesized" ]]
grep -F 'parenthesized builtin is not lowered with concrete integer slice DeepEqual: len' "$out/parenthesized.stderr"

