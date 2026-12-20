#!/usr/bin/env bash
set -euo pipefail
cli=$(realpath -e -- "$1")
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v1
unset GOCOMPILEDEBUG RUSTFLAGS CARGO_ENCODED_RUSTFLAGS
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
[[ $(rustc --version) == 'rustc 1.93.1 '* ]]
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
original=$(go env GOROOT)/test/func7.go
printf '%s  %s\n' 'a55b08d1bda943fb7a199dcb29e10835d7d987652627cb4df8c2ed8f0bda0dbb' "$original" | sha256sum -c -
mkdir "$w/tools" "$w/home"
sys=$(rustc --print sysroot)/bin
for tool in cargo rustc rustdoc; do ln -s -- "$sys/$tool" "$w/tools/$tool"; done
for tool in cc gcc as ar ld; do ln -s -- "$(command -v "$tool")" "$w/tools/$tool"; done
for c in original before-after declaration-safe address concurrent sibling-read declaration-read sibling-trap len-parens len-plain len-shadow bool-capacity bool-explicit bool-contents; do
  mkdir "$w/$c"
  printf 'module example.invalid/func7\n\ngo 1.26.3\n' >"$w/$c/go.mod"
done
cp -- "$original" "$w/original/func7.go"
cat >"$w/before-after/main.go" <<'EOF'
package main
var enabled = true
var count bool
func read() bool { return enabled }
func set(v bool) { enabled = v }
func setCount() { count = true }
func main() {
 v := read(); println(v, count)
 set(false)
 setCount()
 v = read(); println(v, count)
 set(true)
 v = read(); println(v, count)
}
EOF
cat >"$w/address/main.go" <<'EOF'
package main
var flag bool
func main(){ p := &flag; flag = true; println(*p) }
EOF
cat >"$w/concurrent/main.go" <<'EOF'
package main
var flag bool
func set(){ flag = true }
func main(){ go set() }
EOF
cat >"$w/sibling-read/main.go" <<'EOF'
package main
var flag bool
func set() bool { flag = true; return true }
func main(){ if flag == set() { println("unspecified") } }
EOF
cat >"$w/declaration-safe/main.go" <<'EOF'
package main
var flag bool
func set() bool { flag = true; return true }
func main() {
 var before, marker = flag, true
 changed := set()
 var after, copied = flag, changed
 println(before, marker, after, copied)
}
EOF
cat >"$w/declaration-read/main.go" <<'EOF'
package main
var flag bool
func set() bool { flag = true; return true }
func main() {
 var a, b = flag, set()
 println(a, b)
}
EOF
cat >"$w/sibling-trap/main.go" <<'EOF'
package main
var flag bool
func set() bool { flag = true; panic("called") }
func use(a int, b bool) {}
func main() {
 a := [1]int{1}
 i := 2
 use(a[i], set())
}
EOF
cat >"$w/len-parens/main.go" <<'EOF'
package main
var ok bool
func main() {
    ok = true
    x := "abc"
    println((len)(x), ok)
}
EOF
cat >"$w/len-plain/main.go" <<'EOF'
package main
var ok bool
func main() {
    ok = true
    x := "abc"
    println(len(x), ok)
}
EOF
cat >"$w/len-shadow/main.go" <<'EOF'
package main
var ok bool
func len(s string) int { return 7 }
func main() {
    ok = true
    x := "abc"
    got := (len)(x)
    println(got, ok)
}
EOF
cat >"$w/bool-capacity/main.go" <<'EOF'
package main
var flag bool
func sample(s string, n int) {
    a := []byte(s)
    a[0] = 42
    flag = len(a[:n]) == n
}
func main() { sample("abc", 4) }
EOF
cat >"$w/bool-explicit/main.go" <<'EOF'
package main
var flag bool
func sample(s string, n int) {
    a := make([]byte, len(s), 8)
    copy(a, []byte(s))
    a[0] = 42
    flag = len(a[:n]) == n
}
func main() { sample("abc", 4) }
EOF
cat >"$w/bool-contents/main.go" <<'EOF'
package main
var flag bool
func sample(s string, n int) {
    flag = len([]byte(s)) == n
}
func main() { sample("abc", 3) }
EOF
for c in original before-after declaration-safe address concurrent sibling-read declaration-read sibling-trap len-parens len-plain len-shadow bool-capacity bool-explicit bool-contents; do
  (cd "$w/$c" && go build -p 1 -o "$w/$c.go-bin" .)
  go_status=0
  "$w/$c.go-bin" >"$w/$c.go.stdout" 2>"$w/$c.go.stderr" || go_status=$?
  case $c in
    sibling-trap)
      test "$go_status" -eq 2
      grep -Fxq 'panic: called' "$w/$c.go.stderr"
      ;;
    declaration-read)
      test "$go_status" -eq 0
      printf 'true true\n' | cmp - "$w/$c.go.stderr"
      ;;
    *) test "$go_status" -eq 0 ;;
  esac
  rm -- "$w/$c.go-bin"
  status=0
  "$cli" translate --source "$w/$c" --package . --tests omit --postprocess none --out "$w/$c.rust" >"$w/$c.translate.out" 2>"$w/$c.translate.err" || status=$?
  if [[ $c != original && $c != before-after && $c != declaration-safe && $c != len-plain && $c != len-shadow &&
        $c != bool-explicit && $c != bool-contents ]]; then
    [[ $status == 2 && ! -e $w/$c.rust ]]
    grep -q '"code":"unsupported"' "$w/$c.translate.err"
    case $c in
      len-parens)
        [[ ! -s "$w/$c.translate.out" && ! -L $w/$c.rust ]]
        python3 -IB - "$w/$c.translate.err" <<'PY'
import json
import sys
with open(sys.argv[1], encoding="utf-8") as data:
    assert json.load(data) == {
        "code": "unsupported", "path": "main.go", "line": 6, "column": 13,
        "detail": "parenthesized builtin is not lowered with mutable bool command: len",
    }
PY
        ;;
      bool-capacity)
        [[ ! -s "$w/$c.translate.out" && ! -L $w/$c.rust ]]
        python3 -IB - "$w/$c.translate.err" <<'PY'
import json
import sys
with open(sys.argv[1], encoding="utf-8") as data:
    assert json.load(data) == {
        "code": "unsupported", "path": "main.go", "line": 4, "column": 10,
        "detail": "dynamic string-to-byte conversion may expose unmodeled slice capacity "
                  "in a graph using mutable bool command; use make([]byte, len(s)) and "
                  "copy(dst, []byte(s)) for explicit capacity",
    }
PY
        ;;
      declaration-read) grep -Fq 'separate mutable package or pointer reads from sibling calls' "$w/$c.translate.err" ;;
      sibling-trap) grep -Fq 'mutable bool command mixes calls with potentially trapping operands' "$w/$c.translate.err" ;;
    esac
    printf 'refused %s without a crate\n' "$c"
    continue
  fi
  if [[ $status != 0 ]]; then cat "$w/$c.translate.err" >&2; exit "$status"; fi
  if [[ $c == original ]]; then
    cmp -- "$original" "$w/$c/func7.go"
    cp -a "$w/original.rust" "$w/reversed.rust"
  fi
  rm -r -- "$w/$c"
  for profile in debug release; do
    args=()
    [[ $profile == debug ]] || args+=(--release)
    rust=(env -i PATH="$w/tools" HOME="$w/home" CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings)
    (
      cd "$w/$c.rust"
      "${rust[@]}" cargo build --offline --locked "${args[@]}" --message-format=json >"$w/artifacts.json"
      exe=$(python3 -c 'import json,sys; print(next(x["executable"] for x in map(json.loads,sys.stdin) if x.get("executable")))' <"$w/artifacts.json")
      "${rust[@]}" "$exe" >"$w/$c.$profile.stdout" 2>"$w/$c.$profile.stderr"
    )
    cmp -- "$w/$c.go.stdout" "$w/$c.$profile.stdout"
    cmp -- "$w/$c.go.stderr" "$w/$c.$profile.stderr"
    printf 'paired %s %s raw stdout and stderr match\n' "$c" "$profile"
  done
done
printf 'true false\nfalse true\ntrue true\n' | cmp - "$w/before-after.go.stderr"
printf 'false true true true\n' | cmp - "$w/declaration-safe.go.stderr"

# Reverse only the emitted operand evaluations. Keep the same less-than
# comparison when the two operands return. This must hit the original g guard.
python3 - "$w/reversed.rust/src/ported/func7.rs" <<'PY'
from pathlib import Path
import re, sys
p = Path(sys.argv[1])
code = p.read_text()
pattern = r"(?P<left>(?:\w+::)*g_f\(\))\s*<\s*(?P<right>(?:\w+::)*g_g\(\))"
code, n = re.subn(pattern, lambda m: "{ let _right = " + m["right"] + "; let _left = " +
                  m["left"] + "; _left < _right }", code)
assert n == 1, "original ordered eager operands changed shape"
p.write_text(code)
PY
(
  cd "$w/reversed.rust"
  for profile in debug release; do
    args=()
    [[ $profile == debug ]] || args+=(--release)
    "${rust[@]}" cargo build --offline --locked "${args[@]}" --message-format=json >"$w/kill-artifacts.json"
    exe=$(python3 -c 'import json,sys; print(next(x["executable"] for x in map(json.loads,sys.stdin) if x.get("executable")))' <"$w/kill-artifacts.json")
    if "${rust[@]}" "$exe" >"$w/mutant.stdout" 2>"$w/mutant.stderr"; then exit 1; fi
    grep -Fq 'BUG: func7 - called g before f' "$w/mutant.stderr"
    printf 'right-before-left generated mutant caught in %s\n' "$profile"
  done
)
printf '3 true\n' | cmp - "$w/len-parens.go.stderr"
printf '3 true\n' | cmp - "$w/len-plain.go.stderr"
printf '7 true\n' | cmp - "$w/len-shadow.go.stderr"
for c in len-parens len-plain len-shadow; do test ! -s "$w/$c.go.stdout"; done
for c in bool-capacity bool-explicit bool-contents; do
  test ! -s "$w/$c.go.stdout" && test ! -s "$w/$c.go.stderr"
done
