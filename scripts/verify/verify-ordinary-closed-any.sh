#!/usr/bin/env bash
set -euo pipefail
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v1
cli=$(realpath "${1:?compiled go2rust}")
report=${2:?new report directory}; mkdir -- "$report"; report=$(realpath "$report")
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
[[ "$(go version)" == 'go version go1.26.3 linux/amd64' ]]
[[ "$(sha256sum "$(go env GOROOT)/test/typeswitch1.go" | cut -d' ' -f1)" == 4fa17f737ff8fdce273a33be7514bf3b8f2f051b05bc8d96180491c0c44634a8 ]]
source="$scratch/source"; mkdir "$source"
cat >"$source/go.mod" <<'GO'
module example.com/switchcontrol
go 1.26.3
GO
cat >"$source/main.go" <<'GO'
package main
import "fmt"
var x = []int{9, 10}
func packageFirst() int { for _, v := range x { return v }; return 0 }
func local(x int) int { return x+1 }
func label(x any) string {
	switch x.(type) {
	case int64: return fmt.Sprint("wide=", x.(int64))
	case uint64: return fmt.Sprint("u=", x.(uint64))
	case int, uint: return fmt.Sprint("small=", x, 7)
	case nil: return fmt.Sprint("nil=", x)
	default: return fmt.Sprint("other=", x)
	}
}
func nilProbe(v any) { fmt.Println(v == (nil), (nil) == v, v != nil, nil != v) }
func countBytes(raw string) int { return len(raw) }
func report(x any) { fmt.Println("raw", x, 8) }
func main() {
	fmt.Println(label(int64(5)), label(uint64(6)), label(uint(1)), label(nil), label(1.5), label("a"))
	report(nil)
	report("")
	fmt.Println(packageFirst(), local(11))
	nilProbe(nil)
	nilProbe(0)
	nilProbe("")
	fmt.Println(countBytes("a\x00b"))
}
GO
(cd "$source"; go build -o "$scratch/native" .)
"$scratch/native" >"$report/go.stdout" 2>"$report/go.stderr"
printf 'wide=5 u=6 small=1 7 nil=<nil> other=1.5 other=a\nraw <nil> 8\nraw  8\n9 12\ntrue true false false\nfalse false true true\nfalse false true true\n3\n' | cmp - "$report/go.stdout"
"$cli" translate --source "$source" --package . --out "$scratch/generated"
grep -F 'pub mod go_closed_any;' "$scratch/generated/src/main.rs"
if grep -F 'pub mod go_recursive_any;' "$scratch/generated/src/main.rs"; then
  echo "ordinary any unexpectedly emitted the recursive payload module" >&2
  exit 1
fi
tools="$scratch/tools"; home="$scratch/home"; mkdir "$tools" "$home"
sys="$(rustc --print sysroot)/bin"
[[ "$("$sys/rustc" --version)" == 'rustc 1.93.1 '* ]]
for tool in cargo rustc rustdoc; do ln -s "$sys/$tool" "$tools/$tool"; done
for tool in cc gcc as ar ld; do ln -s "$(command -v "$tool")" "$tools/$tool"; done
if PATH="$tools" command -v go >/dev/null; then exit 2; fi
for profile in debug release; do
  opt=(); [[ "$profile" != release ]] || opt=(--release)
  (cd "$scratch/generated"; timeout 90s env -i "PATH=$tools" "HOME=$home" "CARGO_HOME=$home/cargo" CARGO_BUILD_JOBS=1 CARGO_NET_OFFLINE=true RUSTFLAGS=-Awarnings cargo run --offline --locked --quiet "${opt[@]}") >"$report/rust-$profile.stdout" 2>"$report/rust-$profile.stderr"
  cmp -- "$report/go.stdout" "$report/rust-$profile.stdout"
  cmp -- "$report/go.stderr" "$report/rust-$profile.stderr"
done
for case in different-local changed-witness grouped sibling-call typed-nil record-field parenthesized-scalar; do
  cp "$source/main.go" "$scratch/positive.go"
  python3 -IB - "$case" "$source/main.go" "$scratch/positive.go" <<'PY'
import sys
from pathlib import Path
case, output, base = sys.argv[1:]
text = Path(base).read_text()
first = 'case int64: return fmt.Sprint("wide=", x.(int64))'
replacements = {
 "different-local": 'case int64: y := x; return fmt.Sprint("wide=", y.(int64))',
 "changed-witness": 'case int64: x = uint64(5); return fmt.Sprint("wide=", x.(uint64))',
 "grouped": 'case int64, int8: return fmt.Sprint("wide=", x.(int64))',
 "sibling-call": 'case int64: return fmt.Sprint(prefix(), x.(int64))',
}
if case == 'parenthesized-scalar':
    assert text.count('return len(raw)') == 1
    Path(output).write_text(text.replace('return len(raw)', 'return (len)(raw)'))
    raise SystemExit(0)
if case == 'record-field':
    Path(output).write_text(text + '\ntype LabelState struct { Current any }\n')
    raise SystemExit(0)
if case == 'typed-nil':
    assert text.count('v == (nil)') == 1
    Path(output).write_text(text.replace('v == (nil)', 'v == any(nil)'))
    raise SystemExit(0)
assert text.count(first) == 1
if case == 'sibling-call':
    unrelated_range = 'func packageFirst() int { for _, v := range x { return v }; return 0 }'
    assert text.count(unrelated_range) == 1
    text = text.replace(unrelated_range, 'func packageFirst() int { return 9 }')
Path(output).write_text(text.replace(first, replacements[case]) + '\nfunc prefix() string { return "wide=" }\n')
PY
  (cd "$source"; go build -o "$scratch/native" .)
  "$scratch/native" >"$report/$case.go.stdout" 2>"$report/$case.go.stderr"
  cmp -- "$report/go.stdout" "$report/$case.go.stdout"
  status=0
  "$cli" translate --source "$source" --package . --out "$scratch/rejected-$case" >"$report/$case.stdout" 2>"$report/$case.stderr" || status=$?
  [[ "$status" == 2 && ! -e "$scratch/rejected-$case" ]]
  wanted='ordinary closed any assertion requires an unchanged singleton type-switch witness'
  if [[ "$case" == sibling-call ]]; then
    wanted='ordinary closed any formatting mixes calls with potentially trapping operands'
  elif [[ "$case" == parenthesized-scalar ]]; then
    wanted='parenthesized builtin is not lowered with ordinary closed any: len'
  elif [[ "$case" == record-field ]]; then
    wanted='retaining ordinary closed any in a record field is not lowered'
  elif [[ "$case" == typed-nil ]]; then
    wanted='ordinary closed any comparison supports only == nil or != nil'
  fi
  grep -F "$wanted" "$report/$case.stderr"
  mv "$scratch/positive.go" "$source/main.go"
done

# A read-only dynamic byte conversion is compatible with nil comparisons.
# A direct returned conversion is not proven contents-only, even when this
# particular Go caller checks only length. No input extends the byte slice.
capacity="$scratch/capacity"; mkdir "$capacity"
cp "$source/go.mod" "$capacity/go.mod"
cat >"$capacity/main.go" <<'GO'
package main
func isInt(v any) bool { switch v.(type) { case int: return true }; return false }
func size(v any, raw string) int {
	if v == nil { return len([]byte(raw)) }
	return -1
}
func main() {
	if !isInt(1) || size(nil, "abc") != 3 { panic("unexpected capacity control result") }
}
GO
(cd "$capacity"; go build -o "$scratch/capacity-go" .)
"$scratch/capacity-go" >"$report/capacity-go.stdout" 2>"$report/capacity-go.stderr"
"$cli" translate --source "$capacity" --package . --out "$scratch/capacity-rust"
for profile in debug release; do
  opt=(); [[ "$profile" != release ]] || opt=(--release)
  (cd "$scratch/capacity-rust"; timeout 90s env -i "PATH=$tools" "HOME=$home" "CARGO_HOME=$home/cargo" CARGO_BUILD_JOBS=1 CARGO_NET_OFFLINE=true RUSTFLAGS=-Awarnings cargo run --offline --locked --quiet "${opt[@]}") >"$report/capacity-$profile.stdout" 2>"$report/capacity-$profile.stderr"
  cmp -- "$report/capacity-go.stdout" "$report/capacity-$profile.stdout"
  cmp -- "$report/capacity-go.stderr" "$report/capacity-$profile.stderr"
done
python3 -IB - "$capacity/main.go" <<'PY'
import sys
from pathlib import Path
path = Path(sys.argv[1])
text = path.read_text()
assert text.count('len([]byte(raw))') == 1
path.write_text(text.replace('len([]byte(raw))', 'len(unproved(raw))') +
                '\nfunc unproved(raw string) []byte { return []byte(raw) }\n')
PY
(cd "$capacity"; go build -o "$scratch/capacity-escape-go" .)
"$scratch/capacity-escape-go" >"$report/capacity-escape-go.stdout" 2>"$report/capacity-escape-go.stderr"
cmp -- "$report/capacity-go.stdout" "$report/capacity-escape-go.stdout"
cmp -- "$report/capacity-go.stderr" "$report/capacity-escape-go.stderr"
status=0
"$cli" translate --source "$capacity" --package . --out "$scratch/rejected-capacity" >"$report/capacity-escape.stdout" 2>"$report/capacity-escape.stderr" || status=$?
[[ "$status" == 2 && ! -e "$scratch/rejected-capacity" ]]
grep -F 'dynamic string-to-byte conversion may expose unmodeled slice capacity in a graph using ordinary closed any nil comparisons' "$report/capacity-escape.stderr"

# The in-bounds read makes both native controls ordinary successful runs.
# Only the packed spelling exposes a call and a potentially trapping sibling.
fence="$scratch/order-fence"; mkdir "$fence"
cp "$source/go.mod" "$fence/go.mod"
cat >"$fence/main.go" <<'GO'
package main
func isInt(v any) bool { switch v.(type) { case int: return true }; return false }
func finished() any { println("checked"); return nil }
func send(n int, ok bool) { println(n, ok) }
func main() {
	values := []int{9, 4}
	idx := 1
	value := values[idx]
	ok := finished() == nil
	if isInt(1) { send(value, ok) }
}
GO
(cd "$fence"; go build -o "$scratch/fence-go" .)
"$scratch/fence-go" >"$report/fence-go.stdout" 2>"$report/fence-go.stderr"
printf 'checked\n4 true\n' | cmp - "$report/fence-go.stderr"
"$cli" translate --source "$fence" --package . --out "$scratch/fence-rust"
for profile in debug release; do
  opt=(); [[ "$profile" != release ]] || opt=(--release)
  (cd "$scratch/fence-rust"; timeout 90s env -i "PATH=$tools" "HOME=$home" "CARGO_HOME=$home/cargo" CARGO_BUILD_JOBS=1 CARGO_NET_OFFLINE=true RUSTFLAGS=-Awarnings cargo run --offline --locked --quiet "${opt[@]}") >"$report/fence-$profile.stdout" 2>"$report/fence-$profile.stderr"
  cmp -- "$report/fence-go.stdout" "$report/fence-$profile.stdout"
  cmp -- "$report/fence-go.stderr" "$report/fence-$profile.stderr"
done
python3 -IB - "$fence/main.go" <<'PY'
import sys
from pathlib import Path
path = Path(sys.argv[1])
text = path.read_text()
split = "value := values[idx]\n\tok := finished() == nil\n\tif isInt(1) { send(value, ok) }"
assert text.count(split) == 1
path.write_text(text.replace(split, "if isInt(1) { send(values[idx], finished() == nil) }"))
PY
(cd "$fence"; go build -o "$scratch/fence-packed-go" .)
"$scratch/fence-packed-go" >"$report/fence-packed-go.stdout" 2>"$report/fence-packed-go.stderr"
cmp -- "$report/fence-go.stdout" "$report/fence-packed-go.stdout"
cmp -- "$report/fence-go.stderr" "$report/fence-packed-go.stderr"
status=0
"$cli" translate --source "$fence" --package . --out "$scratch/rejected-fence" >"$report/fence-packed.stdout" 2>"$report/fence-packed.stderr" || status=$?
[[ "$status" == 2 && ! -e "$scratch/rejected-fence" ]]
# The pre-existing storage-order check runs before the native operand fence.
grep -F 'separate a map, pointer or slice read from sibling calls into separate statements' "$report/fence-packed.stderr"
# Signed scalar shifts with the observed positive count are safe. A signed
# runtime count still needs the native operand fence, not storage ordering.
scalar_fence="$scratch/order-scalar-fence"; mkdir "$scalar_fence"
cp "$source/go.mod" "$scalar_fence/go.mod"
cat >"$scalar_fence/main.go" <<'GO'
package main
import "fmt"
func isInt(v any) bool { switch v.(type) { case int: return true }; return false }
func finished() any { fmt.Println("checked"); return nil }
func send(n int, ok bool) { fmt.Println(n, ok) }
func main() {
	distance := 2
	value := 1 << distance
	ok := finished() == nil
	if isInt(1) { send(value, ok) }
}
GO
(cd "$scalar_fence"; go build -o "$scratch/scalar-fence-go" .)
"$scratch/scalar-fence-go" >"$report/scalar-fence-go.stdout" 2>"$report/scalar-fence-go.stderr"
printf 'checked\n4 true\n' | cmp - "$report/scalar-fence-go.stdout"
test ! -s "$report/scalar-fence-go.stderr"
"$cli" translate --source "$scalar_fence" --package . --out "$scratch/scalar-fence-rust"
for profile in debug release; do
  opt=(); [[ "$profile" != release ]] || opt=(--release)
  (cd "$scratch/scalar-fence-rust"; timeout 90s env -i "PATH=$tools" "HOME=$home" "CARGO_HOME=$home/cargo" CARGO_BUILD_JOBS=1 CARGO_NET_OFFLINE=true RUSTFLAGS=-Awarnings cargo run --offline --locked --quiet "${opt[@]}") >"$report/scalar-fence-$profile.stdout" 2>"$report/scalar-fence-$profile.stderr"
  cmp -- "$report/scalar-fence-go.stdout" "$report/scalar-fence-$profile.stdout"
  cmp -- "$report/scalar-fence-go.stderr" "$report/scalar-fence-$profile.stderr"
done
python3 -IB - "$scalar_fence/main.go" <<'PY'
import sys
from pathlib import Path
path = Path(sys.argv[1])
text = path.read_text()
split = "value := 1 << distance\n\tok := finished() == nil\n\tif isInt(1) { send(value, ok) }"
assert text.count(split) == 1
path.write_text(text.replace(split, "if isInt(1) { send(1 << distance, finished() == nil) }"))
PY
(cd "$scalar_fence"; go build -o "$scratch/scalar-fence-packed-go" .)
"$scratch/scalar-fence-packed-go" >"$report/scalar-fence-packed-go.stdout" 2>"$report/scalar-fence-packed-go.stderr"
cmp -- "$report/scalar-fence-go.stdout" "$report/scalar-fence-packed-go.stdout"
cmp -- "$report/scalar-fence-go.stderr" "$report/scalar-fence-packed-go.stderr"
status=0
"$cli" translate --source "$scalar_fence" --package . --out "$scratch/rejected-scalar-fence" >"$report/scalar-fence-packed.stdout" 2>"$report/scalar-fence-packed.stderr" || status=$?
[[ "$status" == 2 && ! -e "$scratch/rejected-scalar-fence" ]]
grep -F 'ordinary call mixes calls with potentially trapping operands' "$report/scalar-fence-packed.stderr"

# Same spelling is not a builtin when the Go object is a package function.
# Keep the ordinary-any planner active so this tests the typed gate itself.
shadow="$scratch/shadow"; mkdir "$shadow"
cp "$source/go.mod" "$shadow/go.mod"
cat >"$shadow/main.go" <<'GO'
package main
func len(raw string) int { if raw == "ab" { return 9 }; return 0 }
func isInt(v any) bool { switch v.(type) { case int: return true }; return false }
func main() { println((len)("ab"), isInt(1)) }
GO
(cd "$shadow"; go build -o "$scratch/shadow-go" .)
"$scratch/shadow-go" >"$report/shadow-go.stdout" 2>"$report/shadow-go.stderr"
printf '9 true\n' | cmp - "$report/shadow-go.stderr"
"$cli" translate --source "$shadow" --package . --out "$scratch/shadow-rust"
for profile in debug release; do
  opt=(); [[ "$profile" != release ]] || opt=(--release)
  (cd "$scratch/shadow-rust"; timeout 90s env -i "PATH=$tools" "HOME=$home" "CARGO_HOME=$home/cargo" CARGO_BUILD_JOBS=1 CARGO_NET_OFFLINE=true RUSTFLAGS=-Awarnings cargo run --offline --locked --quiet "${opt[@]}") >"$report/shadow-$profile.stdout" 2>"$report/shadow-$profile.stderr"
  cmp -- "$report/shadow-go.stdout" "$report/shadow-$profile.stdout"
  cmp -- "$report/shadow-go.stderr" "$report/shadow-$profile.stderr"
done

# The selected command owns the typed switch, while the builtin comes
# from a normal separately translated package without a type switch.
deps="$scratch/ordinary-deps"; mkdir -p "$deps/width"
cat >"$deps/go.mod" <<'GO'
module example.com/ordinary-dependency
go 1.26.3
GO
cat >"$deps/main.go" <<'GO'
package main
import "example.com/ordinary-dependency/width"
func class(box any) int {
	switch box.(type) {
	case int: return 1
	default: return 0
	}
}
func main() {
	items := []int{3, 5, 7}
	size := width.Width(items)
	println(size, class(1))
}
GO
cat >"$deps/width/width.go" <<'GO'
package width
func Width(items []int) int { return cap(items) }
GO
(cd "$deps"; go build -o "$scratch/deps-ordinary-go" .)
"$scratch/deps-ordinary-go" >"$report/deps-ordinary-go.stdout" 2>"$report/deps-ordinary-go.stderr"
printf '3 1\n' | cmp - "$report/deps-ordinary-go.stderr"
"$cli" translate --source "$deps" --package . --out "$scratch/deps-ordinary-rust"
sed -i 's/return cap(items)/return (cap)(items)/' "$deps/width/width.go"
(cd "$deps"; go build -o "$scratch/deps-packed-go" .)
"$scratch/deps-packed-go" >"$report/deps-packed-go.stdout" 2>"$report/deps-packed-go.stderr"
cmp -- "$report/deps-ordinary-go.stdout" "$report/deps-packed-go.stdout"
cmp -- "$report/deps-ordinary-go.stderr" "$report/deps-packed-go.stderr"
status=0
"$cli" translate --source "$deps" --package . --postprocess none --out "$scratch/rejected-deps" >"$report/deps-packed.stdout" 2>"$report/deps-packed.stderr" || status=$?
[[ "$status" == 2 && ! -e "$scratch/rejected-deps" ]]
grep -F 'parenthesized builtin is not lowered with ordinary closed any: cap' "$report/deps-packed.stderr"
cat >>"$deps/width/width.go" <<'GO'
func cap(items []int) int { return len(items) }
GO
(cd "$deps"; go build -o "$scratch/deps-shadow-go" .)
"$scratch/deps-shadow-go" >"$report/deps-shadow-go.stdout" 2>"$report/deps-shadow-go.stderr"
cmp -- "$report/deps-ordinary-go.stdout" "$report/deps-shadow-go.stdout"
cmp -- "$report/deps-ordinary-go.stderr" "$report/deps-shadow-go.stderr"
"$cli" translate --source "$deps" --package . --out "$scratch/deps-shadow-rust"
for fixture in ordinary shadow; do
  for profile in debug release; do
    opt=(); [[ "$profile" != release ]] || opt=(--release)
    (cd "$scratch/deps-$fixture-rust"; timeout 90s env -i "PATH=$tools" "HOME=$home" "CARGO_HOME=$home/cargo" CARGO_BUILD_JOBS=1 CARGO_NET_OFFLINE=true RUSTFLAGS=-Awarnings cargo run --offline --locked --quiet "${opt[@]}") >"$report/deps-$fixture-$profile.stdout" 2>"$report/deps-$fixture-$profile.stderr"
    cmp -- "$report/deps-$fixture-go.stdout" "$report/deps-$fixture-$profile.stdout"
    cmp -- "$report/deps-$fixture-go.stderr" "$report/deps-$fixture-$profile.stderr"
  done
done

