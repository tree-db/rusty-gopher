#!/usr/bin/env bash
set -euo pipefail
cli=$(realpath "${1:?compiled go2rust}")
report=${2:?new evidence directory}
mkdir -- "$report"; report=$(realpath "$report")
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
[[ "$(go version)" == 'go version go1.26.3 linux/amd64' ]]
root="$(go env GOROOT)"
mkdir -p "$scratch/source/owner"
printf 'module example.invalid/bounded-unique\n\ngo 1.26.3\n' >"$scratch/source/go.mod"
cp -- "$root/test/typeparam/issue48462.dir/a.go" "$scratch/source/owner/a.go"
printf '5795d5bab59c51db78af4d1fbffdbf8a1dc844a3bfe71e7bef5a749d7d80c255  %s\n' "$scratch/source/owner/a.go" | sha256sum -c -
cat >"$scratch/source/main.go" <<'GO'
package main
import a "example.invalid/bounded-unique/owner"
func mark(n int) int { println(n); return n }
func main() {
	e := []int{1, 2, 2, 3, 1, 6}
	got := a.Unique(e)
	println(len(got), cap(got), got == nil)
	full := got[:8]
	for _, v := range full { println(v) }
	var z []int
	empty := a.Unique(z)
	println(len(empty), cap(empty), empty == nil)
	all := a.Unique([]int{mark(0), mark(-2), 7, 3, 8, 9, 1, 2})
	println(len(all), cap(all), all == nil)
	for _, v := range all { println(v) }
}
GO
(cd "$scratch/source"; go build -o "$scratch/native" .)
"$scratch/native" >"$report/go.stdout" 2>"$report/go.stderr"
printf '4 8 false\n1\n2\n3\n6\n0\n0\n0\n0\n0 8 false\n0\n-2\n8 8 false\n0\n-2\n7\n3\n8\n9\n1\n2\n' | cmp - "$report/go.stderr"
test ! -s "$report/go.stdout"
"$cli" translate --source "$scratch/source" --package . --tests omit --postprocess none --out "$scratch/generated"
cp -R "$scratch/source" "$report/fixture"
cp -R "$scratch/generated" "$report/generated"
grep -RqF "continue 'input" "$report/generated/src/ported"
grep -RqF 'out.view(Some(0), Some(used), Some(8))' "$report/generated/src/ported"
mkdir "$scratch/tools" "$scratch/home"
sys="$(rustc --print sysroot)/bin"
[[ "$("$sys/rustc" --version)" == 'rustc 1.93.1 '* ]]
for tool in cargo rustc rustdoc; do ln -s "$sys/$tool" "$scratch/tools/$tool"; done
for tool in cc gcc as ar ld; do ln -s "$(command -v "$tool")" "$scratch/tools/$tool"; done
if PATH="$scratch/tools" command -v go >/dev/null; then exit 2; fi
for profile in debug release; do
  opt=(); [[ "$profile" != release ]] || opt=(--release)
  (cd "$scratch/generated"; timeout 90s env -i "PATH=$scratch/tools" "HOME=$scratch/home" "CARGO_HOME=$scratch/home/cargo" \
      CARGO_BUILD_JOBS=1 CARGO_NET_OFFLINE=true RUSTFLAGS=-Awarnings cargo run --offline --locked --quiet "${opt[@]}") >"$report/rust-$profile.stdout" 2>"$report/rust-$profile.stderr"
  cmp "$report/go.stdout" "$report/rust-$profile.stdout"
  cmp "$report/go.stderr" "$report/rust-$profile.stderr"
done

sed 's/7, 3, 8, 9, 1, 2/7, 3, 8, 9, 1, 2, 12/' "$scratch/source/main.go" > "$scratch/large.go"
mv "$scratch/large.go" "$scratch/source/main.go"
status=0
"$cli" translate --source "$scratch/source" --package . --tests omit --postprocess none --out "$scratch/refuse" \
    >"$report/refuse.stdout" 2>"$report/refuse.stderr" || status=$?
test "$status" -eq 2
test ! -e "$scratch/refuse"
grep -F 'proved initial capacity covering input' "$report/refuse.stderr"

# These synthetic controls are valid, short Go inputs. Runtime lengths
# are within the capacity; compilation still requires an explicit proof of
# positional length and an unchanged local header.
for shape in keyed rebound; do
  case "$shape" in
    keyed) body='got := a.Unique([]int{3: 7, 1: 2}); println(len(got))' ;;
    rebound) body='input := []int{1, 2}; input = []int{2, 1, 3}; got := a.Unique(input); println(len(got))' ;;
  esac
  cat >"$scratch/source/main.go" <<GO
package main
import a "example.invalid/bounded-unique/owner"
func main() { $body }
GO
  (cd "$scratch/source"; go build -o "$scratch/native-$shape" .)
  status=0
  "$cli" translate --source "$scratch/source" --package . --tests omit --postprocess none --out "$scratch/refuse-$shape" \
      >"$report/refuse-$shape.stdout" 2>"$report/refuse-$shape.stderr" || status=$?
  test "$status" -eq 2
  test ! -e "$scratch/refuse-$shape"
  grep -F 'proved initial capacity covering input' "$report/refuse-$shape.stderr"
done

# These are ordinary valid Go callers of the unchanged implementation. The
# existing typed guard rejects currently unsupported parenthesized builtins
# instead of publishing Rust with an unresolved function reference.
for builtin in len cap; do
  cat >"$scratch/source/main.go" <<GO
package main
import a "example.invalid/bounded-unique/owner"
func main() {
    got := a.Unique([]int{1})
    println(($builtin)(got))
}
GO
  (cd "$scratch/source"; go build -o "$scratch/native-$builtin" .)
  status=0
  "$cli" translate --source "$scratch/source" --package . --tests omit --postprocess none --out "$scratch/refuse-$builtin" \
      >"$report/refuse-$builtin.stdout" 2>"$report/refuse-$builtin.stderr" || status=$?
  test "$status" -eq 2
  test ! -e "$scratch/refuse-$builtin"
  grep -F "parenthesized builtin is not lowered with bounded fixed-capacity stable slice scan: $builtin" "$report/refuse-$builtin.stderr"
done
