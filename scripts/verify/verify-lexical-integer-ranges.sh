#!/usr/bin/env bash
# Verify the unchanged Go1.26.3 original and independent actual lexical uses.
set -euo pipefail
compiler="$(realpath "${1:?pass the exact go2rust compiler}")"
[[ "$(go env GOVERSION)" == go1.26.3 && "$(rustc --version | cut -d' ' -f2)" == 1.93.1 ]]
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v1
unset GOCOMPILEDEBUG
d="$(mktemp -d)"
trap 'rm -rf -- "$d"' EXIT
mkdir -p "$d"/{bin,home}
for t in cargo rustc rustdoc; do ln -s "$(rustc --print sysroot)/bin/$t" "$d/bin/$t"; done
for t in cc gcc as ar ld; do ln -s "$(command -v "$t")" "$d/bin/$t"; done
! PATH="$d/bin" command -v go
for id in exact live box comparison pointer aggregate escaping-range index-effect mixed-order; do
  mkdir -p "$d/$id/source"
  printf 'module range.test\n\ngo 1.26.3\n' >"$d/$id/source/go.mod"
done
cp "$(go env GOROOT)/test/range3.go" "$d/exact/source/range3.go"
printf '50d9d5df8e63fa83b0e6273b41d6e623cfb81a8a28225d90ec9baaa1073fa00b  %s\n' "$d/exact/source/range3.go" | sha256sum --strict --check
cat >"$d/live/source/main.go" <<'GO'
package main
func bound() int { println("bound"); return 4 }
func main(){
    type Counter int8
    n:=Counter(bound())
    var i Counter
    i=99
    for i = range n {
        if i==1 { continue }
        println(i)
    }
    println(i)
    n=Counter(127)
    n++
    println(n)
    for j := range n { println("invalid negative range trip",j) }
    {
        type Counter uint16
        k:=Counter(2)
        for j:=range k { println(j) }
    }
    for r:=range 'a' {
        var _ *rune = &r
        if r==2 { println(r); break }
    }
}
GO
cat >"$d/box/source/main.go" <<'GO'
package main
func main(){ type Number int; var x any=Number(3); println(x!=nil) }
GO
cat >"$d/comparison/source/main.go" <<'GO'
package main
func main(){ type Number int; var x any=int(3); println(x==Number(3)) }
GO
cat >"$d/pointer/source/main.go" <<'GO'
package main
func main(){ type Number int; x:=Number(3); p:=&x; *p=4; println(int(x)) }
GO
cat >"$d/aggregate/source/main.go" <<'GO'
package main
func main(){ type Number int; x:=[1]Number{3}; println(int(x[0])) }
GO
cat >"$d/escaping-range/source/main.go" <<'GO'
package main
func main(){ var q *rune; for r:=range 'a' { q=&r }; println(*q) }
GO
cat >"$d/index-effect/source/main.go" <<'GO'
package main
func index()int{ println("must evaluate index"); return 1 }
func main(){ var a [2]int; var _ *int = &a[index()]; println(9) }
GO
accept(){
  local dir="$d/$1" layout="$2" p ex
  (cd "$dir/source"; go build -p 1 -o "$dir/native" .)
  "$dir/native" >"$dir/go.stdout" 2>"$dir/go.stderr"
  rm "$dir/native"
  "$compiler" translate --source "$dir/source" --package . --tests omit --postprocess none --rust-layout "$layout" --out "$dir/rust"
  mv "$dir/source" "$dir/saved"
  for p in debug release; do
    opts=(); [[ $p == debug ]] || opts=(--release)
    (cd "$dir/rust"; env -i PATH="$d/bin" HOME="$d/home" CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings \
      "$d/bin/cargo" build --offline --locked "${opts[@]}" --message-format=json >"$dir/$p.json")
    ex="$(python3 -c 'import json,sys;print(next(x["executable"] for x in map(json.loads,sys.stdin) if x.get("executable")))' <"$dir/$p.json")"
    env -i PATH="$d/bin" "$ex" >"$dir/rust.stdout" 2>"$dir/rust.stderr"
    cmp "$dir/go.stdout" "$dir/rust.stdout"
    cmp "$dir/go.stderr" "$dir/rust.stderr"
    printf 'matched %s %s %s exit 0 split streams\n' "$1" "$layout" "$p"
  done
  rm -r "$dir/rust"
  mv "$dir/saved" "$dir/source"
}
reject(){
  local dir="$d/$1" status
  (cd "$dir/source"; go build -p 1 -o "$dir/native" .)
  "$dir/native" >"$dir/go.stdout" 2>"$dir/go.stderr"
  rm "$dir/native"
  set +e
  "$compiler" translate --source "$dir/source" --package . --tests omit --postprocess none --out "$dir/rust" >"$dir/out" 2>"$dir/err"
  status=$?
  set -e
  test "$status" = 2; test ! -e "$dir/rust"; grep -Fq '"code":"unsupported"' "$dir/err"
  printf '%s: native accepted; translate atomically refused: %s\n' "$1" "$(cat "$dir/err")"
}
cat >"$d/mixed-order/source/main.go" <<'GO'
package main
import "fmt"
func effect() int { fmt.Println("effect"); return 1 }
func inner(){ var d int; _ = 1/d + effect() }
func main(){ type Bound int; for i:=range Bound(1){ if i==0 { inner() } } }
GO
accept exact legacy
accept live legacy
printf 'bound\n0\n2\n3\n3\n-128\n0\n1\n2\n' | cmp - "$d/live/go.stderr"
for id in box comparison pointer aggregate escaping-range; do reject "$id"; done
reject index-effect
printf 'must evaluate index\n9\n' | cmp - "$d/index-effect/go.stderr"
(cd "$d/mixed-order/source"; go build -p 1 -o "$d/mixed-order/native" .)
set +e
GOTRACEBACK=none "$d/mixed-order/native" >"$d/mixed-order/go.stdout" 2>"$d/mixed-order/go.stderr"; gs=$?
"$compiler" translate --source "$d/mixed-order/source" --package . --tests omit --postprocess none --out "$d/mixed-order/rust" >"$d/mixed-order/out" 2>"$d/mixed-order/err"; rs=$?
set -e
test "$gs" = 2; test "$rs" = 2; test ! -e "$d/mixed-order/rust"
printf 'effect\n' | cmp - "$d/mixed-order/go.stdout"
printf 'panic: runtime error: integer divide by zero\n' | cmp - "$d/mixed-order/go.stderr"
grep -Fq 'lexical integer graph mixes calls with potentially trapping operands' "$d/mixed-order/err"
echo 'mixed-order: native side effect before trap; translator refused atomically'
