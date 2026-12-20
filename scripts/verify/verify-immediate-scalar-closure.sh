#!/usr/bin/env bash
set -euo pipefail
cli=$(realpath -e -- "$1")
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v1
unset GOCOMPILEDEBUG RUSTFLAGS CARGO_ENCODED_RUSTFLAGS
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
[[ $(rustc --version) == 'rustc 1.93.1 '* ]]
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
original=$(go env GOROOT)/test/closure1.go
printf '%s  %s\n' '708393f8219fe46d577a9dee9bfe48f323205c03fad7e4405f0bd27dffc419cb' "$original" | sha256sum -c -
mkdir -- "$w/tools" "$w/home"
sys=$(rustc --print sysroot)/bin
for tool in cargo rustc rustdoc; do ln -s -- "$sys/$tool" "$w/tools/$tool"; done
for tool in cc gcc as ar ld; do ln -s -- "$(command -v "$tool")" "$w/tools/$tool"; done
arithmetic=(arith-binary-div arith-binary-rem arith-assign-div arith-assign-rem arith-binary-left arith-binary-right arith-assign-left arith-assign-right arith-safe arith-ordinary)
continuation=(continue-div continue-index continue-shift continue-helper continue-range continue-switch continue-return continue-return-independent continue-search-div continue-guard-trap continue-guard-break continue-guard-continue continue-guard-helper continue-affected-copy continue-guard-and continue-guard-or continue-later-search continue-paren-search continue-alias-store continue-array-backing continue-addressed-store continue-unrelated-address closure-dead-if closure-live-if-init continue-dead-seed closure-dead-rebind bounds-var bounds-var-rebound continue-safe continue-before bounds-stack)
for c in original live early-return addressed aggregate nested deferred trap-helper terminal-panic shadow-panic sequenced dynamic-panic trap-predicate sequenced-predicate mixed-panic capacity-slice capacity-explicit capacity-hidden len-parens len-plain len-shadow search-captured-write search-captured-direct search-predicate-param search-predicate-local search-nested-literal search-stored-literal bounds-array bounds-helper-div bounds-helper-transitive bounds-helper-safe bounds-ordinary bounds-indirect bounds-fixed bounds-rebound "${arithmetic[@]}" "${continuation[@]}"; do
  mkdir -- "$w/$c"
  printf 'module example.invalid/immediate-closure\n\ngo 1.26.3\n' >"$w/$c/go.mod"
done
cp -- "$original" "$w/original/closure1.go"
cat >"$w/live/main.go" <<'EOF'
package main
func main() {
 x,y := 1,7
 func() { x,y = y,x; println(x,y) }()
 func() { x := 44; x++; println(x) }()
 y = 9
 (func() { if y > x { x += y }; println(x,y) })()
 println(x,y)
}
EOF
cat >"$w/early-return/main.go" <<'EOF'
package main
func main() { func(){ return }(); println(7) }
EOF
cat >"$w/addressed/main.go" <<'EOF'
package main
func main() { x := 1; p := &x; func(){ x++; println(x) }(); println(*p) }
EOF
cat >"$w/aggregate/main.go" <<'EOF'
package main
func main() { x := []int{1}; func(){ println(x[0]) }() }
EOF
cat >"$w/nested/main.go" <<'EOF'
package main
func main() { func(){ func(){ println(1) }() }() }
EOF
cat >"$w/deferred/main.go" <<'EOF'
package main
func main() { func(){ defer func(){ println(1) }() }() }
EOF
cat >"$w/trap-helper/main.go" <<'EOF'
package main
import "fmt"
func f() int { x := 123; func(){ fmt.Println(x) }(); return 1 }
func main(){ i := 2; s := "a"; _ = int(s[i]) + f() }
EOF
cat >"$w/terminal-panic/main.go" <<'EOF'
package main
func main(){ func(){ panic("oops") }() }
EOF
cat >"$w/dynamic-panic/main.go" <<'EOF'
package main
func main(){ msg := "oops"; func(){ panic(msg) }() }
EOF
cat >"$w/shadow-panic/main.go" <<'EOF'
package main
import "fmt"
func panic(){ fmt.Println("not builtin") }
func main(){ func(){ panic() }() }
EOF
cat >"$w/sequenced/main.go" <<'EOF'
package main
import "fmt"
func f() int { x := 123; func(){ fmt.Println(x) }(); return 1 }
func main(){ n:=f(); i := 0; s := "a"; fmt.Println(int(s[i]) + n) }
EOF
for c in trap-predicate sequenced-predicate; do
  cat >"$w/$c/main.go" <<'EOF'
package main
import ("fmt"; "sort")
func f() int { return sort.Search(3, func(i int) bool { func(){ fmt.Println(i) }(); return i >= 2 }) }
EOF
  if [[ $c == trap-predicate ]]; then
    printf 'func main(){ i:=2; s:="a"; _ = int(s[i]) + f() }\n'
  else
    printf 'func main(){ n:=f(); i:=0; s:="a"; fmt.Println(int(s[i]) + n) }\n'
  fi >>"$w/$c/main.go"
done
cat >"$w/mixed-panic/main.go" <<'EOF'
package main
func fail() { panic("bad") }
func main(){ fail(); func(){ panic("ok") }() }
EOF
cat >"$w/capacity-slice/main.go" <<'EOF'
package main
import "fmt"
func sample(s string, n int) {
    func() {
        a := []byte(s)
        a[0] = 42
        fmt.Println(len(a[:n]))
    }()
}
func main() { sample("abc", 4) }
EOF
cat >"$w/capacity-explicit/main.go" <<'EOF'
package main
import "fmt"
func sample(s string, n int) {
    func() {
        a := make([]byte, 3, 8)
        copy(a, []byte(s))
        a[0] = 42
        fmt.Println(len(a[:4]))
    }()
}
func main() { sample("abc", 4) }
EOF
cat >"$w/capacity-hidden/main.go" <<'EOF'
package main
import "fmt"
func sample(s string) {
    func() {
        n := len([]byte(s))
        text := string([]byte(s))
        fmt.Println(n, text)
    }()
}
func main() { sample("abc") }
EOF
cat >"$w/len-parens/main.go" <<'EOF'
package main
func main() {
    x := "abc"
    func() {
        println((len)(x))
    }()
}
EOF
cat >"$w/len-plain/main.go" <<'EOF'
package main
func main() {
    x := "abc"
    func() {
        println(len(x))
    }()
}
EOF
cat >"$w/len-shadow/main.go" <<'EOF'
package main
func len(x string) int { return 9 }
func main() {
    x := "abc"
    func() {
        println((len)(x))
    }()
}
EOF
cat >"$w/search-captured-write/main.go" <<'EOF'
package main
import ("fmt"; "sort")
func main() {
    x := 0
    y := x + sort.Search(1, func(i int) bool {
        func() { x++ }()
        return true
    })
    fmt.Println(x, y)
}
EOF
cat >"$w/search-captured-direct/main.go" <<'EOF'
package main
import ("fmt"; "sort")
func main() {
    x := 0
    y := x + sort.Search(1, func(i int) bool {
        x++
        return true
    })
    fmt.Println(x, y)
}
EOF
cat >"$w/search-predicate-param/main.go" <<'EOF'
package main
import ("fmt"; "sort")
func main() {
    threshold := 3
    found := sort.Search(4, func(i int) bool {
        (func() { i += threshold - 2 })()
        return i >= threshold
    })
    fmt.Println(threshold, found)
}
EOF
cat >"$w/search-predicate-local/main.go" <<'EOF'
package main
import ("fmt"; "sort")
func main() {
    found := sort.Search(4, func(i int) bool {
        local := i
        func() { local += 1 }()
        return local >= 3
    })
    fmt.Println(found)
}
EOF
cat >"$w/search-nested-literal/main.go" <<'EOF'
package main
import ("fmt"; "sort")
func main() {
    found := sort.Search(4, func(i int) bool {
        func() { func() { i++ }() }()
        return i >= 3
    })
    fmt.Println(found)
}
EOF
cat >"$w/search-stored-literal/main.go" <<'EOF'
package main
import ("fmt"; "sort")
func main() {
    found := sort.Search(4, func(i int) bool {
        inc := func() { i++ }
        inc()
        return i >= 3
    })
    fmt.Println(found)
}
EOF
for c in "${arithmetic[@]}"; do
  if [[ $c == arith-ordinary ]]; then printf 'package main\nfunc main() { i := 2; println(8 / i); func() { println(7) }() }\n' >"$w/$c/main.go"; continue; fi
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
  printf 'package main\nfunc main() { func() { %s }() }\n' "$body" >"$w/$c/main.go"
done
cat >"$w/continue-div/main.go" <<'EOF'
package main
func main(){ d:=1; func(){d=0}(); println(7/d) }
EOF
cat >"$w/continue-index/main.go" <<'EOF'
package main
func main(){ i:=0; func(){i++}(); a:=[1]int{7}; println(a[i]) }
EOF
cat >"$w/continue-shift/main.go" <<'EOF'
package main
func main(){ n:=0; func(){n=-1}(); j:=n; println(7<<j) }
EOF
cat >"$w/continue-helper/main.go" <<'EOF'
package main
func div(d int) int {return 7/d}
func main(){ d:=1; func(){d--}(); println(div(d)) }
EOF
cat >"$w/continue-range/main.go" <<'EOF'
package main
func main(){ n:=0; d:=1; func(){n=1}(); for range n {d--}; println(7/d) }
EOF
cat >"$w/continue-switch/main.go" <<'EOF'
package main
func main(){ n:=0; d:=1; func(){n=1}(); switch {case n==0: println(3); default: d--}; println(7/d) }
EOF
cat >"$w/continue-return/main.go" <<'EOF'
package main
func zero() int { d:=1; func(){d=0}(); return d }
func main(){ d:=zero(); println(7/d) }
EOF
cat >"$w/continue-return-independent/main.go" <<'EOF'
package main
func independent() int { d:=1; func(){d=0}(); println(d); return 2 }
func main(){ println(7/independent()) }
EOF
cat >"$w/continue-search-div/main.go" <<'EOF'
package main
import "sort"
func main(){ found:=sort.Search(1,func(i int)bool{func(){i++}();return i>0});println(7/found) }
EOF
cat >"$w/continue-guard-trap/main.go" <<'EOF'
package main
func main(){ n:=0; d:=0;func(){n=1}();if n!=0{println(7/d)} }
EOF
cat >"$w/continue-guard-helper/main.go" <<'EOF'
package main
func div(d int){println(9/d)}
func main(){x:=false; func(){x=true}(); if x {div(0)}}
EOF
cat >"$w/continue-guard-and/main.go" <<'EOF'
package main
func main(){x:=false; z:=0; func(){x=true}(); if x && 1/z>0 {println(1)}}
EOF
cat >"$w/continue-guard-or/main.go" <<'EOF'
package main
func main(){x:=true; z:=0; func(){x=false}(); if x || 1/z>0 {println(1)}}
EOF
cat >"$w/continue-later-search/main.go" <<'EOF'
package main
import "sort"
func main(){d:=1; func(){d=0}(); found:=sort.Search(1,func(i int)bool{return 1/d>0}); println(found)}
EOF
cat >"$w/continue-paren-search/main.go" <<'EOF'
package main
import "sort"
func main(){d:=1; func(){d=0}(); found:=sort.Search(1,(func(i int)bool{return 1/d>0})); println(found)}
EOF
cat >"$w/continue-array-backing/main.go" <<'EOF'
package main
func main(){a:=[1]int{1}; s:=a[:]; x:=1; func(){x=0}(); a[0]=x; println(3/s[0])}
EOF
cat >"$w/continue-addressed-store/main.go" <<'EOF'
package main
func main(){y:=1; p:=&y; x:=1; func(){x=0}(); y=x; println(3/ *p)}
EOF
cat >"$w/continue-unrelated-address/main.go" <<'EOF'
package main
func main(){y:=1; p:=&y; x:=1; func(){x=0}(); y=2; println(*p,x)}
EOF
cat >"$w/continue-alias-store/main.go" <<'EOF'
package main
func main(){x:=1; a:=make([]int,1); a[0]=1; b:=a; func(){x=0}(); a[0]=x; println(1/b[0])}
EOF
cat >"$w/continue-dead-seed/main.go" <<'EOF'
package main
func main(){d:=1;func(){if false {d=0}; for false {d=0}}();println(7/d)}
EOF
cat >"$w/closure-dead-rebind/main.go" <<'EOF'
package main
func main(){func(){a:=make([]byte,1);if false {a=nil};println(a[0])}()}
EOF
cat >"$w/closure-dead-if/main.go" <<'EOF'
package main
func main(){i:=0;func(){if false {println(7/i)}; if true {println(1)} else {println(7/i)}}()}
EOF
cat >"$w/closure-live-if-init/main.go" <<'EOF'
package main
func main(){i:=0;func(){if j:=7/i; false {println(j)}; println(1)}()}
EOF
cat >"$w/continue-affected-copy/main.go" <<'EOF'
package main
func main(){s:="a"; b:=make([]byte,1); b[0]=1; c:=b; func(){s="\x00"}(); copy(b,s); println(9/c[0])}
EOF
cat >"$w/continue-guard-break/main.go" <<'EOF'
package main
func main(){ n:=0; d:=0;func(){n=1}();for i:=0;i<1;i++{if n!=0{break};d=1};println(7/d) }
EOF
cat >"$w/continue-guard-continue/main.go" <<'EOF'
package main
func main(){ n:=0; d:=0;func(){n=1}();for i:=0;i<1;i++{if n!=0{continue};d=1};println(7/d) }
EOF
cat >"$w/continue-safe/main.go" <<'EOF'
package main
func main(){ d:=1; func(){d=4}(); q:=2; println(d/2, 8/q) }
EOF
cat >"$w/continue-before/main.go" <<'EOF'
package main
func main(){ d:=2; println(8/d); func(){d=0}(); println(d) }
EOF
cat >"$w/bounds-stack/main.go" <<'EOF'
package main
func main(){func(){var x [2000000]int;println(x[0])}()}
EOF
cat >"$w/bounds-array/main.go" <<'EOF'
package main
func main() { func() { i := 2; x := [1]int{1}; println(x[i]) }() }
EOF
cat >"$w/bounds-helper-div/main.go" <<'EOF'
package main
func div(d int) int { return 7 / d }
func main() { func() { println(div(0)) }() }
EOF
cat >"$w/bounds-helper-transitive/main.go" <<'EOF'
package main
func div(d int) int { return 7 / d }
func call() int { return div(0) }
func main() { func() { println(call()) }() }
EOF
cat >"$w/bounds-helper-safe/main.go" <<'EOF'
package main
func add(d int) int { return d + 1 }
func half(d int) int { return add(d) / 2 }
func main() { func() { println(half(7)) }() }
EOF
cat >"$w/bounds-ordinary/main.go" <<'EOF'
package main
func div(d int) int { return 7 / d }
func main() { println(div(2)); func() { println(9) }() }
EOF
cat >"$w/bounds-indirect/main.go" <<'EOF'
package main
func add(d int) int { return d + 1 }
func main() { func() { f := add; println(f(4)) }() }
EOF
cat >"$w/bounds-fixed/main.go" <<'EOF'
package main
func main() { func() { a := make([]byte, 2, 4); a[1] = 9; b := a[:4]; println(a[1], len(b), "ok"[1]) }() }
EOF
cat >"$w/bounds-var/main.go" <<'EOF'
package main
func main(){func(){var a = make([]byte,1); println(a[0],len(a[:1]))}()}
EOF
cat >"$w/bounds-var-rebound/main.go" <<'EOF'
package main
func main(){func(){var a = make([]byte,1); a=nil; println(a[0])}()}
EOF
cat >"$w/bounds-rebound/main.go" <<'EOF'
package main
func main() { func() { a := make([]byte, 1, 4); a = nil; println(a[0]) }() }
EOF
for c in original live early-return addressed aggregate nested deferred trap-helper terminal-panic shadow-panic sequenced dynamic-panic trap-predicate sequenced-predicate mixed-panic capacity-slice capacity-explicit capacity-hidden len-parens len-plain len-shadow search-captured-write search-captured-direct search-predicate-param search-predicate-local search-nested-literal search-stored-literal bounds-array bounds-helper-div bounds-helper-transitive bounds-helper-safe bounds-ordinary bounds-indirect bounds-fixed bounds-rebound "${arithmetic[@]}" "${continuation[@]}"; do
  (cd "$w/$c" && go build -p 1 -o "$w/$c.go-bin" .)
  gs=0
  GOTRACEBACK=none "$w/$c.go-bin" >"$w/$c.go.stdout" 2>"$w/$c.go.stderr" || gs=$?
  case "$c" in
    arith-*-div|arith-*-rem|continue-div|continue-helper|continue-range|continue-switch|continue-return|continue-search-div|continue-guard-trap|continue-guard-break|continue-guard-continue|continue-guard-helper|continue-affected-copy|continue-guard-and|continue-guard-or|continue-later-search|continue-paren-search|continue-alias-store|continue-array-backing|continue-addressed-store|closure-live-if-init)
      test "$gs" = 2; test ! -s "$w/$c.go.stdout"
      printf 'panic: runtime error: integer divide by zero\n' | cmp - "$w/$c.go.stderr"
      ;;
    arith-*-left|arith-*-right|continue-shift)
      test "$gs" = 2; test ! -s "$w/$c.go.stdout"
      printf 'panic: runtime error: negative shift amount\n' | cmp - "$w/$c.go.stderr"
      ;;
    continue-index)
      test "$gs" = 2; test ! -s "$w/$c.go.stdout"
      printf '%s\n' 'panic: runtime error: index out of range [1] with length 1' | cmp - "$w/$c.go.stderr"
      ;;
    bounds-stack)
      test "$gs" = 0; test ! -s "$w/$c.go.stdout"
      printf '0\n' | cmp - "$w/$c.go.stderr"
      ;;
    bounds-array)
      test "$gs" = 2; test ! -s "$w/$c.go.stdout"
      printf '%s\n' 'panic: runtime error: index out of range [2] with length 1' | cmp - "$w/$c.go.stderr"
      ;;
    bounds-helper-div)
      test "$gs" = 2; test ! -s "$w/$c.go.stdout"
      printf '%s\n' 'panic: runtime error: integer divide by zero' | cmp - "$w/$c.go.stderr"
      ;;
    bounds-helper-transitive)
      test "$gs" = 2; test ! -s "$w/$c.go.stdout"
      printf '%s\n' 'panic: runtime error: integer divide by zero' | cmp - "$w/$c.go.stderr"
      ;;
    bounds-rebound|bounds-var-rebound)
      test "$gs" = 2; test ! -s "$w/$c.go.stdout"
      printf '%s\n' 'panic: runtime error: index out of range [0] with length 0' | cmp - "$w/$c.go.stderr"
      ;;
    trap-helper) test "$gs" = 2
                 printf '123\n' | cmp - "$w/$c.go.stdout"
                 printf 'panic: runtime error: index out of range [2] with length 1\n' | cmp - "$w/$c.go.stderr";;
    trap-predicate) test "$gs" = 2
                    printf '1\n2\n' | cmp - "$w/$c.go.stdout"
                    printf 'panic: runtime error: index out of range [2] with length 1\n' | cmp - "$w/$c.go.stderr";;
    mixed-panic) test "$gs" = 2; test ! -s "$w/$c.go.stdout"
                 printf 'panic: bad\n' | cmp - "$w/$c.go.stderr";;
    terminal-panic|dynamic-panic) test "$gs" = 2; test ! -s "$w/$c.go.stdout"
                    printf 'panic: oops\n' | cmp - "$w/$c.go.stderr";;
    *) test "$gs" = 0;;
  esac
  rm -- "$w/$c.go-bin"
  status=0
  "$cli" translate --source "$w/$c" --package . --tests omit --postprocess none --out "$w/$c.rust" >"$w/$c.translate.out" 2>"$w/$c.translate.err" || status=$?
  if [[ $c != original && $c != live && $c != shadow-panic && $c != sequenced && $c != terminal-panic && $c != sequenced-predicate &&
        $c != capacity-explicit && $c != capacity-hidden && $c != len-plain && $c != len-shadow &&
        $c != search-predicate-param && $c != search-predicate-local && $c != arith-safe && $c != arith-ordinary &&
        $c != bounds-fixed && $c != bounds-ordinary && $c != bounds-helper-safe &&
        $c != continue-safe && $c != continue-before && $c != continue-return-independent && $c != closure-dead-if && $c != continue-dead-seed && $c != closure-dead-rebind && $c != bounds-var && $c != continue-unrelated-address ]]; then
    [[ $status == 2 && ! -e $w/$c.rust ]]
    grep -q '"code":"unsupported"' "$w/$c.translate.err"
    case "$c" in
      capacity-slice)
        [[ ! -s "$w/$c.translate.out" && ! -L $w/$c.rust ]]
        python3 -IB - "$w/$c.translate.err" <<'PY'
import json
import sys
with open(sys.argv[1], encoding="utf-8") as data:
    assert json.load(data) == {
        "code": "unsupported", "path": "main.go", "line": 6, "column": 9,
        "detail": "immediate scalar closures require a proved in-bounds index",
    }
PY
        ;;
      len-parens)
        [[ ! -s "$w/$c.translate.out" && ! -L $w/$c.rust ]]
        python3 -IB - "$w/$c.translate.err" <<'PY'
import json
import sys
with open(sys.argv[1], encoding="utf-8") as data:
    assert json.load(data) == {
        "code": "unsupported", "path": "main.go", "line": 5, "column": 17,
        "detail": "parenthesized builtin is not lowered with immediate scalar closure: len",
    }
PY
        ;;
      search-captured-write|search-captured-direct|search-nested-literal|search-stored-literal)
        [[ ! -s "$w/$c.translate.out" && ! -L $w/$c.rust ]]
        python3 -IB - "$w/$c.translate.err" "$c" <<'PY'
import json
import sys
captured = "inline Search cannot rebind a captured variable"
line, column, detail = {
    "search-captured-write": (6, 18, captured),
    "search-captured-direct": (6, 9, captured),
    "search-nested-literal": (5, 18, "immediate scalar closure requires a simple local body"),
    "search-stored-literal": (5, 25, captured),
}[sys.argv[2]]
with open(sys.argv[1], encoding="utf-8") as data:
    assert json.load(data) == {
        "code": "unsupported", "path": "main.go", "line": line, "column": column, "detail": detail,
    }
PY
        ;;
      closure-live-if-init)
        grep -Fq 'immediate scalar closures require a proved nonzero integer divisor' "$w/$c.translate.err"
        ;;
      continue-*)
        [[ ! -s "$w/$c.translate.out" && ! -L $w/$c.rust ]]
        python3 -IB - "$w/$c.translate.err" "$w/$c/main.go" "$c" <<'PYREG'
import json
import sys
from pathlib import Path
needle, reason = {
    "continue-div": ("d)", "a proved nonzero integer divisor"),
    "continue-index": ("a[i]", "a proved in-bounds index"),
    "continue-shift": ("j)", "a proved nonnegative shift count"),
    "continue-helper": ("d}", "a proved nonzero integer divisor"),
    "continue-range": ("d)", "a proved nonzero integer divisor"),
    "continue-switch": ("d)", "a proved nonzero integer divisor"),
    "continue-return": ("return d", "results independent of the captured write"),
    "continue-search-div": ("return i", "results independent of the captured write"),
    "continue-guard-trap": ("d)", "a proved nonzero integer divisor"),
    "continue-guard-helper": ("d)", "a proved nonzero integer divisor"),
    "continue-affected-copy": ("copy(b,s)", "copy independent of the captured write"),
    "continue-guard-and": ("z>", "a proved nonzero integer divisor"),
    "continue-guard-or": ("z>", "a proved nonzero integer divisor"),
    "continue-later-search": ("func(i", "Search predicates independent of the captured write"),
    "continue-paren-search": ("func(i", "Search predicates independent of the captured write"),
    "continue-alias-store": ("a[0]=x", "slice stores independent of the captured write"),
    "continue-array-backing": ("a[0]=x", "addressed or array-backed stores independent of the captured write"),
    "continue-addressed-store": ("y=x", "addressed or array-backed stores independent of the captured write"),
    "continue-guard-break": ("break", "control flow independent of the captured write"),
    "continue-guard-continue": ("continue", "control flow independent of the captured write"),
}[sys.argv[3]]
source = Path(sys.argv[2]).read_text()
assert source.count(needle) == 1
pos = source.index(needle)
with open(sys.argv[1], encoding="utf-8") as data:
    assert json.load(data) == {
        "code": "unsupported", "path": "main.go",
        "line": source.count("\n", 0, pos) + 1, "column": pos - source.rfind("\n", 0, pos),
        "detail": "immediate scalar closure continuation requires " + reason,
    }
PYREG
        ;;
      bounds-*)
        [[ ! -s "$w/$c.translate.out" && ! -L $w/$c.rust ]]
        python3 -IB - "$w/$c.translate.err" "$w/$c/main.go" "$c" <<'PY'
import json
import sys
from pathlib import Path
needle, reason = {
    "bounds-array": ("x[i]", "a proved in-bounds index"),
    "bounds-helper-div": ("d }", "a proved nonzero integer divisor"),
    "bounds-helper-transitive": ("d }", "a proved nonzero integer divisor"),
    "bounds-indirect": ("f(4)", "an audited direct call"),
    "bounds-rebound": ("a[0]", "a proved in-bounds index"),
    "bounds-var-rebound": ("a[0]", "a proved in-bounds index"),
    "bounds-stack": ("x [2000000]", "bounded fixed scalar array storage"),
}[sys.argv[3]]
source = Path(sys.argv[2]).read_text()
assert source.count(needle) == 1
pos = source.index(needle)
with open(sys.argv[1], encoding="utf-8") as data:
    assert json.load(data) == {
        "code": "unsupported", "path": "main.go",
        "line": source.count("\n", 0, pos) + 1, "column": pos - source.rfind("\n", 0, pos),
        "detail": "immediate scalar closures require " + reason,
    }
PY
        ;;
      arith-*)
        [[ ! -s "$w/$c.translate.out" && ! -L $w/$c.rust ]]
        python3 -IB - "$w/$c.translate.err" "$w/$c/main.go" "$c" <<'PY'
import json
import re
import sys
from pathlib import Path
source = Path(sys.argv[2]).read_text()
_, operand = list(re.finditer(r"\bi\b", source))
pos = operand.start()
reason = ("a proved nonzero integer divisor" if sys.argv[3].endswith(("-div", "-rem"))
          else "a proved nonnegative shift count")
with open(sys.argv[1], encoding="utf-8") as data:
    assert json.load(data) == {
        "code": "unsupported", "path": "main.go",
        "line": source.count("\n", 0, pos) + 1, "column": pos - source.rfind("\n", 0, pos),
        "detail": "immediate scalar closures require " + reason,
    }
PY
        ;;
      trap-helper|trap-predicate) grep -Fq 'immediate scalar closure graph mixes calls with potentially trapping operands' "$w/$c.translate.err";;
      dynamic-panic|mixed-panic) grep -Fq 'immediate scalar closure panic requires a proved terminal lowering' "$w/$c.translate.err";;
    esac
    printf 'refused %s without a crate\n' "$c"
    continue
  fi
  if [[ $status != 0 ]]; then cat "$w/$c.translate.err" >&2; exit "$status"; fi
  [[ $c != original ]] || cmp -- "$original" "$w/$c/closure1.go"
  rm -r -- "$w/$c"
  for profile in debug release; do
    args=()
    [[ $profile == debug ]] || args+=(--release)
    rust=(env -i PATH="$w/tools" HOME="$w/home" CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings)
    (
      cd "$w/$c.rust"
      "${rust[@]}" cargo build --offline --locked "${args[@]}" --message-format=json >"$w/artifacts.json"
      exe=$(python3 -c 'import json,sys; print(next(x["executable"] for x in map(json.loads,sys.stdin) if x.get("executable")))' <"$w/artifacts.json")
      rs=0
      "${rust[@]}" GOTRACEBACK=none "$exe" >"$w/$c.$profile.stdout" 2>"$w/$c.$profile.stderr" || rs=$?
      test "$rs" = "$gs"
    )
    cmp -- "$w/$c.go.stdout" "$w/$c.$profile.stdout"
    cmp -- "$w/$c.go.stderr" "$w/$c.$profile.stderr"
    printf 'unchanged paired %s %s raw stdout and stderr pass\n' "$c" "$profile"
  done
done
printf '7 1\n45\n16 9\n16 9\n' | cmp - "$w/live.go.stderr"
printf 'not builtin\n' | cmp - "$w/shadow-panic.go.stdout"
printf '123\n98\n' | cmp - "$w/sequenced.go.stdout"
printf '1\n2\n99\n' | cmp - "$w/sequenced-predicate.go.stdout"
printf '4\n' | cmp - "$w/capacity-slice.go.stdout"
printf '4\n' | cmp - "$w/capacity-explicit.go.stdout"
printf '3 abc\n' | cmp - "$w/capacity-hidden.go.stdout"
printf '3\n' | cmp - "$w/len-parens.go.stderr"
printf '3\n' | cmp - "$w/len-plain.go.stderr"
printf '9\n' | cmp - "$w/len-shadow.go.stderr"
for c in capacity-slice capacity-explicit capacity-hidden; do test ! -s "$w/$c.go.stderr"; done
for c in len-parens len-plain len-shadow; do test ! -s "$w/$c.go.stdout"; done
printf '1 1\n' | cmp - "$w/search-captured-write.go.stdout"
printf '1 1\n' | cmp - "$w/search-captured-direct.go.stdout"
printf '3 2\n' | cmp - "$w/search-predicate-param.go.stdout"
for c in search-predicate-local search-nested-literal search-stored-literal; do
  printf '2\n' | cmp - "$w/$c.go.stdout"
done
for c in search-captured-write search-captured-direct search-predicate-param search-predicate-local search-nested-literal search-stored-literal; do
  test ! -s "$w/$c.go.stderr"
done
test ! -s "$w/arith-safe.go.stdout"
printf '%s\n' '-9223372036854775808 0 0 -1' | cmp - "$w/arith-safe.go.stderr"
test ! -s "$w/arith-ordinary.go.stdout"
printf '%b\n' '4\n7' | cmp - "$w/arith-ordinary.go.stderr"
printf '%s\n' '9 4 107' | cmp - "$w/bounds-fixed.go.stderr"
test ! -s "$w/bounds-fixed.go.stdout"
printf '4\n' | cmp - "$w/bounds-helper-safe.go.stderr"
printf '3\n9\n' | cmp - "$w/bounds-ordinary.go.stderr"
printf '5\n' | cmp - "$w/bounds-indirect.go.stderr"
test ! -s "$w/continue-safe.go.stdout"
printf '2 4\n' | cmp - "$w/continue-safe.go.stderr"
test ! -s "$w/continue-before.go.stdout"
printf '4\n0\n' | cmp - "$w/continue-before.go.stderr"
test ! -s "$w/continue-return-independent.go.stdout"
printf '0\n3\n' | cmp - "$w/continue-return-independent.go.stderr"
test ! -s "$w/closure-dead-if.go.stdout"
printf '1\n' | cmp - "$w/closure-dead-if.go.stderr"
test ! -s "$w/continue-dead-seed.go.stdout"
printf '7\n' | cmp - "$w/continue-dead-seed.go.stderr"
test ! -s "$w/closure-dead-rebind.go.stdout"
printf '0\n' | cmp - "$w/closure-dead-rebind.go.stderr"
test ! -s "$w/bounds-var.go.stdout"
printf '0 1\n' | cmp - "$w/bounds-var.go.stderr"
test ! -s "$w/continue-unrelated-address.go.stdout"
printf '2 0\n' | cmp - "$w/continue-unrelated-address.go.stderr"
