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
arithmetic=(arith-binary-div arith-binary-rem arith-assign-div arith-assign-rem arith-binary-left arith-binary-right arith-assign-left arith-assign-right arith-safe arith-ordinary)
arithmetic_order=(arith-constant-len arith-constant-short arith-evaluated-sibling arith-dynamic-short arith-dead-if arith-if-initializer)
scoped_control=(bool-live-panic bool-dynamic-panic bool-dead-panic bool-numeric-panic range-index-only range-evaluated range-body bool-dead-for bool-live-for-init bool-dead-switch bool-switch-init bool-switch-label bool-dead-rebind bool-var-extent bool-dead-extent-address stack-small-bool stack-small-int stack-wide-bool stack-wide-int)
for c in original before-after declaration-safe address concurrent sibling-read declaration-read sibling-trap len-parens len-plain len-shadow bool-capacity bool-explicit bool-contents bounds-array bounds-slice bounds-string bounds-fixed bounds-rebound "${arithmetic[@]}" "${arithmetic_order[@]}" "${scoped_control[@]}"; do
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
    a := make([]byte, 3, 8)
    copy(a, []byte(s))
    a[0] = 42
    flag = len(a[:4]) == n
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
for c in "${arithmetic[@]}"; do
  if [[ $c == arith-ordinary ]]; then printf 'package main\nfunc main() { i := 2; println(8 / i); }\n' >"$w/$c/main.go"; continue; fi
  case "$c" in
    arith-binary-div) body='i := 0; println(7 / i)';;
    arith-binary-rem) body='i := 0; println(7 % i)';;
    arith-assign-div) body='i := 0; v := 7; v /= i; println(v)';;
    arith-assign-rem) body='i := 0; v := 7; v %= i; println(v)';;
    arith-binary-left) body='i := -1; println(1 << i)';;
    arith-binary-right) body='i := -1; println(1 >> i)';;
    arith-assign-left) body='i := -1; v := 7; v <<= i; println(v)';;
    arith-assign-right) body='i := -1; v := 7; v >>= i; println(v)';;
    arith-safe) body='i := uint64(65); v := -9223372036854775808; b := 3; b <<= i; c := -4; c >>= i; println(v / -1, v % -1, b, c)';;
  esac
  printf 'package main\nvar ok bool\nfunc main() { ok = true; %s }\n' "$body" >"$w/$c/main.go"
done
cat >"$w/arith-constant-len/main.go" <<'EOF'
package main
var flag bool
func main() { flag = true; i := 0; println(len([1]int{7 / i}), flag) }
EOF
cat >"$w/arith-constant-short/main.go" <<'EOF'
package main
var flag bool
func main() { flag = true; i := 0; j := -1; println(false && 7/i > 0, true || 1<<j > 0, flag) }
EOF
cat >"$w/arith-evaluated-sibling/main.go" <<'EOF'
package main
var flag bool
func main() { flag = true; i := 0; j := 0; println(len([1]int{7 / i}), 7 / j, flag) }
EOF
cat >"$w/arith-dynamic-short/main.go" <<'EOF'
package main
var flag bool
func main() { flag = true; i := 0; println(flag && 7/i > 0) }
EOF
cat >"$w/arith-dead-if/main.go" <<'EOF'
package main
var flag bool
func main(){ flag=true; i:=0; if false {println(7/i)}; if true {println(flag)} else {println(7/i)} }
EOF
cat >"$w/arith-if-initializer/main.go" <<'EOF'
package main
var flag bool
func main(){ flag=true; i:=0; if x:=7/i; false {println(x)}; println(flag) }
EOF
cat >"$w/bool-live-panic/main.go" <<'EOF'
package main
var flag bool
func main(){flag=true; if flag {panic("bad")}}
EOF
cat >"$w/bool-dynamic-panic/main.go" <<'EOF'
package main
var flag bool
func main(){flag=true; msg:="bad"; if flag {panic(msg)}}
EOF
cat >"$w/bool-dead-panic/main.go" <<'EOF'
package main
var flag bool
func main(){flag=true; msg:="dead"; if false {panic(msg)}; if true {println(flag)} else {panic(msg)}}
EOF
cat >"$w/bool-numeric-panic/main.go" <<'EOF'
package main
var flag bool
func main(){flag=true; if flag {panic(42)}}
EOF
cat >"$w/range-index-only/main.go" <<'EOF'
package main
var flag bool
func main(){flag=true; i:=0; for k := range [1]int{7/i} {println(k,flag)}}
EOF
cat >"$w/range-evaluated/main.go" <<'EOF'
package main
var flag bool
func main(){flag=true; i:=0; for k,v := range [1]int{7/i} {println(k,v,flag)}}
EOF
cat >"$w/range-body/main.go" <<'EOF'
package main
var flag bool
func main(){flag=true; i:=0; j:=0; for k := range [1]int{7/i} {println(k,7/j,flag)}}
EOF
cat >"$w/bool-dead-switch/main.go" <<'EOF'
package main
var flag bool
func main(){flag=true;i:=0;switch 1 {case 2:println(7/i); case 1:println(flag); default:println(7/i)}}
EOF
cat >"$w/bool-switch-init/main.go" <<'EOF'
package main
var flag bool
func main(){flag=true;i:=0;switch j:=7/i; 1 {case 2:println(j)};println(flag)}
EOF
cat >"$w/bool-switch-label/main.go" <<'EOF'
package main
var flag bool
func main(){flag=true;i:=0;switch 1 {case 7/i: println(false)};println(flag)}
EOF
cat >"$w/bool-var-extent/main.go" <<'EOF'
package main
var flag bool
func main(){flag=true;var a []byte=make([]byte,1); println(a[0],flag)}
EOF
cat >"$w/bool-dead-extent-address/main.go" <<'EOF'
package main
var flag bool
func main(){flag=true;a:=make([]byte,1);println(len([1]*[]byte{&a}),a[0])}
EOF
cat >"$w/bool-dead-rebind/main.go" <<'EOF'
package main
var flag bool
func main(){flag=true;a:=make([]byte,1);if false {a=nil};println(a[0],flag)}
EOF
cat >"$w/bool-dead-for/main.go" <<'EOF'
package main
var flag bool
func main(){ flag=true; i:=0; j:=7; for j=9; false; j/=i {println(7/i)}; println(j,flag) }
EOF
cat >"$w/bool-live-for-init/main.go" <<'EOF'
package main
var flag bool
func main(){ flag=true; i:=0; for j:=7/i; false; {println(j)}; println(flag) }
EOF
for profile in bool int; do
  for spec in small:3 wide:257; do
    name=${spec%:*}
    length=${spec#*:}
    if [[ $profile == bool ]]; then
      declaration='var flag bool'
      setup='flag=true'
    else
      declaration='var x,y int'
      setup='x,y=1,2'
    fi
    printf 'package main\n%s\nfunc main(){%s; var a [%s]int; println(a[0])}\n' \
      "$declaration" "$setup" "$length" >"$w/stack-$name-$profile/main.go"
  done
done
cat >"$w/bounds-array/main.go" <<'EOF'
package main
var flag bool
func main() { flag = true; i := 2; x := [1]int{1}; println(x[i]) }
EOF
cat >"$w/bounds-slice/main.go" <<'EOF'
package main
var flag bool
func main() { flag = true; x := make([]byte, 1, 2); i := 3; println(len(x[:i])) }
EOF
cat >"$w/bounds-string/main.go" <<'EOF'
package main
var flag bool
func main() { flag = true; s := "x"; i := 2; println(s[i]) }
EOF
cat >"$w/bounds-fixed/main.go" <<'EOF'
package main
var flag bool
func main() { flag = true; a := make([]byte, 2, 4); a[1] = 9; b := a[:4]; println(a[1], len(b), "ok"[1]) }
EOF
cat >"$w/bounds-rebound/main.go" <<'EOF'
package main
var flag bool
func main() { flag = true; a := make([]byte, 1, 4); a = nil; println(a[0]) }
EOF
for c in original before-after declaration-safe address concurrent sibling-read declaration-read sibling-trap len-parens len-plain len-shadow bool-capacity bool-explicit bool-contents bounds-array bounds-slice bounds-string bounds-fixed bounds-rebound "${arithmetic[@]}" "${arithmetic_order[@]}" "${scoped_control[@]}"; do
  (cd "$w/$c" && go build -p 1 -o "$w/$c.go-bin" .)
  go_status=0
  GOTRACEBACK=none "$w/$c.go-bin" >"$w/$c.go.stdout" 2>"$w/$c.go.stderr" || go_status=$?
  case $c in
    arith-*-div|arith-*-rem|arith-evaluated-sibling|arith-dynamic-short|arith-if-initializer|range-evaluated|range-body|bool-live-for-init|bool-switch-init|bool-switch-label)
      test "$go_status" = 2; test ! -s "$w/$c.go.stdout"
      printf 'panic: runtime error: integer divide by zero\n' | cmp - "$w/$c.go.stderr"
      ;;
    arith-*-left|arith-*-right)
      test "$go_status" = 2; test ! -s "$w/$c.go.stdout"
      printf 'panic: runtime error: negative shift amount\n' | cmp - "$w/$c.go.stderr"
      ;;
    bounds-array)
      test "$go_status" = 2; test ! -s "$w/$c.go.stdout"
      printf '%s\n' 'panic: runtime error: index out of range [2] with length 1' | cmp - "$w/$c.go.stderr"
      ;;
    bounds-slice)
      test "$go_status" = 2; test ! -s "$w/$c.go.stdout"
      printf '%s\n' 'panic: runtime error: slice bounds out of range [:3] with capacity 2' | cmp - "$w/$c.go.stderr"
      ;;
    bounds-string)
      test "$go_status" = 2; test ! -s "$w/$c.go.stdout"
      printf '%s\n' 'panic: runtime error: index out of range [2] with length 1' | cmp - "$w/$c.go.stderr"
      ;;
    bounds-rebound)
      test "$go_status" = 2; test ! -s "$w/$c.go.stdout"
      printf '%s\n' 'panic: runtime error: index out of range [0] with length 0' | cmp - "$w/$c.go.stderr"
      ;;
    bool-live-panic|bool-dynamic-panic)
      test "$go_status" = 2; test ! -s "$w/$c.go.stdout"
      printf 'panic: bad\n' | cmp - "$w/$c.go.stderr"
      ;;
    bool-numeric-panic)
      test "$go_status" = 2; test ! -s "$w/$c.go.stdout"
      printf 'panic: 42\n' | cmp - "$w/$c.go.stderr"
      ;;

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
        $c != bool-explicit && $c != bool-contents && $c != arith-safe && $c != arith-ordinary &&
        $c != bounds-fixed && $c != arith-constant-len && $c != arith-constant-short && $c != arith-dead-if &&
        $c != bool-live-panic && $c != bool-dead-panic && $c != bool-numeric-panic && $c != range-index-only &&
        $c != bool-dead-for && $c != bool-dead-switch && $c != bool-dead-rebind && $c != bool-var-extent && $c != bool-dead-extent-address && $c != stack-small-bool && $c != stack-small-int ]]; then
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
        "code": "unsupported", "path": "main.go", "line": 5, "column": 5,
        "detail": "mutable bool commands require a proved in-bounds index",
    }
PY
        ;;
      bounds-*)
        [[ ! -s "$w/$c.translate.out" && ! -L $w/$c.rust ]]
        python3 -IB - "$w/$c.translate.err" "$w/$c/main.go" "$c" <<'PY'
import json
import sys
from pathlib import Path
needle, reason = {
    "bounds-array": ("x[i]", "a proved in-bounds index"),
    "bounds-slice": ("x[:i]", "proved slice bounds"),
    "bounds-string": ("s[i]", "a proved in-bounds index"),
    "bounds-rebound": ("a[0]", "a proved in-bounds index"),
}[sys.argv[3]]
source = Path(sys.argv[2]).read_text()
assert source.count(needle) == 1
pos = source.index(needle)
with open(sys.argv[1], encoding="utf-8") as data:
    assert json.load(data) == {
        "code": "unsupported", "path": "main.go",
        "line": source.count("\n", 0, pos) + 1, "column": pos - source.rfind("\n", 0, pos),
        "detail": "mutable bool commands require " + reason,
    }
PY
        ;;
      bool-live-for-init|bool-switch-init|bool-switch-label)
        grep -Fq 'mutable bool commands require a proved nonzero integer divisor' "$w/$c.translate.err"
        ;;
      stack-wide-bool)
        grep -Fq 'mutable bool commands require bounded fixed scalar array storage' "$w/$c.translate.err"
        ;;
      stack-wide-int)
        grep -Fq 'plain int package slots require bounded fixed scalar array storage' "$w/$c.translate.err"
        ;;
      bool-dynamic-panic|range-evaluated|range-body)
        [[ ! -s "$w/$c.translate.out" && ! -L $w/$c.rust ]]
        python3 -IB - "$w/$c.translate.err" "$w/$c/main.go" "$c" <<'PYREG'
import json
import sys
from pathlib import Path
needle, reason = {
    "bool-dynamic-panic": ("panic(msg)", "a proved terminal panic lowering"),
    "range-evaluated": ("i}", "a proved nonzero integer divisor"),
    "range-body": ("j,", "a proved nonzero integer divisor"),
}[sys.argv[3]]
source = Path(sys.argv[2]).read_text()
assert source.count(needle) == 1
pos = source.index(needle)
with open(sys.argv[1], encoding="utf-8") as data:
    assert json.load(data) == {
        "code": "unsupported", "path": "main.go",
        "line": source.count("\n", 0, pos) + 1, "column": pos - source.rfind("\n", 0, pos),
        "detail": "mutable bool commands require " + reason,
    }
PYREG
        ;;
      arith-*)
        [[ ! -s "$w/$c.translate.out" && ! -L $w/$c.rust ]]
        python3 -IB - "$w/$c.translate.err" "$w/$c/main.go" "$c" <<'PY'
import json
import re
import sys
from pathlib import Path
source = Path(sys.argv[2]).read_text()
case = sys.argv[3]
identifier = "j" if case == "arith-evaluated-sibling" else "i"
_, operand = list(re.finditer(rf"\b{identifier}\b", source))
pos = operand.start()
reason = ("a proved nonzero integer divisor"
          if case.endswith(("-div", "-rem", "-sibling", "-short", "-initializer"))
          else "a proved nonnegative shift count")
with open(sys.argv[1], encoding="utf-8") as data:
    assert json.load(data) == {
        "code": "unsupported", "path": "main.go",
        "line": source.count("\n", 0, pos) + 1, "column": pos - source.rfind("\n", 0, pos),
        "detail": "mutable bool commands require " + reason,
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
      native_status=0
      "${rust[@]}" "$exe" >"$w/$c.$profile.stdout" 2>"$w/$c.$profile.stderr" || native_status=$?
      test "$native_status" = "$go_status"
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
test ! -s "$w/arith-safe.go.stdout"
printf '%s\n' '-9223372036854775808 0 0 -1' | cmp - "$w/arith-safe.go.stderr"
test ! -s "$w/arith-ordinary.go.stdout"
printf '%b\n' '4' | cmp - "$w/arith-ordinary.go.stderr"
printf '%s\n' '9 4 107' | cmp - "$w/bounds-fixed.go.stderr"
test ! -s "$w/bounds-fixed.go.stdout"
test ! -s "$w/arith-constant-len.go.stdout"
printf '%s\n' '1 true' | cmp - "$w/arith-constant-len.go.stderr"
test ! -s "$w/arith-constant-short.go.stdout"
printf '%s\n' 'false true true' | cmp - "$w/arith-constant-short.go.stderr"
test ! -s "$w/bool-dead-panic.go.stdout"
printf 'true\n' | cmp - "$w/bool-dead-panic.go.stderr"
test ! -s "$w/range-index-only.go.stdout"
printf '0 true\n' | cmp - "$w/range-index-only.go.stderr"
test ! -s "$w/arith-dead-if.go.stdout"
printf 'true\n' | cmp - "$w/arith-dead-if.go.stderr"
test ! -s "$w/bool-dead-for.go.stdout"
printf '9 true\n' | cmp - "$w/bool-dead-for.go.stderr"
for c in stack-small-bool stack-small-int stack-wide-bool stack-wide-int; do
  test ! -s "$w/$c.go.stdout"
  printf '0\n' | cmp - "$w/$c.go.stderr"
done
test ! -s "$w/bool-dead-switch.go.stdout"
printf 'true\n' | cmp - "$w/bool-dead-switch.go.stderr"
test ! -s "$w/bool-dead-rebind.go.stdout"
printf '0 true\n' | cmp - "$w/bool-dead-rebind.go.stderr"
test ! -s "$w/bool-var-extent.go.stdout"
printf '0 true\n' | cmp - "$w/bool-var-extent.go.stderr"
test ! -s "$w/bool-dead-extent-address.go.stdout"
printf '1 0\n' | cmp - "$w/bool-dead-extent-address.go.stderr"
