#!/usr/bin/env bash
set -euo pipefail
cli=$(realpath -e -- "$1")
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v1
unset GOCOMPILEDEBUG RUSTFLAGS CARGO_ENCODED_RUSTFLAGS
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
[[ $(rustc --version) == 'rustc 1.93.1 '* ]]
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
d="$w/fixtures"
q="$w/replay"
mkdir -p "$d/float/probe" "$q"
mkdir -p "$d/panic/defer"
printf 'module example.invalid/control\n\ngo 1.26.3\n' >"$d/panic/defer/go.mod"
cat >"$d/panic/defer/main.go" <<'GO'
package main
func main(){defer println("cleanup");panic(1)}
GO
mkdir -p "$d/panic/dynamic"
printf 'module example.invalid/control\n\ngo 1.26.3\n' >"$d/panic/dynamic/go.mod"
cat >"$d/panic/dynamic/main.go" <<'GO'
package main
func main(){n:=7;panic(n)}
GO
mkdir -p "$d/panic/imported"
printf 'module example.invalid/control\n\ngo 1.26.3\n' >"$d/panic/imported/go.mod"
cat >"$d/panic/imported/main.go" <<'GO'
package main
import "fmt"
func main(){fmt.Println("before");panic(1)}
GO
mkdir -p "$d/panic/live"
printf 'module example.invalid/control\n\ngo 1.26.3\n' >"$d/panic/live/go.mod"
cat >"$d/panic/live/main.go" <<'GO'
package main
func fail(active bool) {
 if active { print("before\x00"); panic(-7); }
 print("no")
}
func main(){print("outer");fail(true);print("after")}
GO
mkdir -p "$d/panic/recover"
printf 'module example.invalid/control\n\ngo 1.26.3\n' >"$d/panic/recover/go.mod"
cat >"$d/panic/recover/main.go" <<'GO'
package main
func main(){defer func(){println(recover()!=nil)}();panic(1)}
GO
mkdir -p "$d/panic/shadow"
printf 'module example.invalid/control\n\ngo 1.26.3\n' >"$d/panic/shadow/go.mod"
cat >"$d/panic/shadow/main.go" <<'GO'
package main
func panic(n int){print(n)}
func main(){panic(7)}
GO
mkdir -p "$d/panic/unsigned"
printf 'module example.invalid/control\n\ngo 1.26.3\n' >"$d/panic/unsigned/go.mod"
cat >"$d/panic/unsigned/main.go" <<'GO'
package main
func main(){panic(uint(7))}
GO
mkdir -p "$d/array/bounds"
printf 'module example.invalid/control\n\ngo 1.26.3\n' >"$d/array/bounds/go.mod"
cat >"$d/array/bounds/main.go" <<'GO'
package main
func main(){ var a [4]struct{}; i := len("1234"); a[i] = struct{}{}; println("ran") }
GO
mkdir -p "$d/array/cross"
printf 'module example.invalid/control\n\ngo 1.26.3\n' >"$d/array/cross/go.mod"
cat >"$d/array/cross/main.go" <<'GO'
package main
func main(){ var a [4]struct{}; var b [2]struct{}; for i := range a { b[i] = struct{}{} } }
GO
mkdir -p "$d/array/pointer"
printf 'module example.invalid/control\n\ngo 1.26.3\n' >"$d/array/pointer/go.mod"
cat >"$d/array/pointer/main.go" <<'GO'
package main
func main(){ var a [4]struct{}; for i := range a { a[i] = struct{}{} }; _ = &a }
GO
mkdir -p "$d/array/reassign"
printf 'module example.invalid/control\n\ngo 1.26.3\n' >"$d/array/reassign/go.mod"
cat >"$d/array/reassign/main.go" <<'GO'
package main
func main(){ var a [4]struct{}; for i := range a { i = 4; a[i] = struct{}{} } }
GO
mkdir -p "$d/array/slice"
printf 'module example.invalid/control\n\ngo 1.26.3\n' >"$d/array/slice/go.mod"
cat >"$d/array/slice/main.go" <<'GO'
package main
func main(){ var a [4]struct{}; for i := range a { a[i] = struct{}{} }; _ = a[:] }
GO
mkdir -p "$d/array/success"
printf 'module example.invalid/control\n\ngo 1.26.3\n' >"$d/array/success/go.mod"
cat >"$d/array/success/main.go" <<'GO'
package main
func main() {
 var a [4]struct{}
 i := 7
 for i = range a { a[i] = struct{}{} }
 println(i)
 i = 7
 for i = range [0]struct{}{} {}
 println(i)
}
GO
mkdir -p "$d/array/value"
printf 'module example.invalid/control\n\ngo 1.26.3\n' >"$d/array/value/go.mod"
cat >"$d/array/value/main.go" <<'GO'
package main
func main(){ var a [4]struct{}; for i, v := range a { a[i] = struct{}{}; _ = v } }
GO
cd "$d/float"
printf 'module example.invalid/control\n\ngo 1.26.3\n' >probe/go.mod
python3 - <<'PY'
import random,struct
from pathlib import Path
rng=random.Random(892034)
bits=[0,0x80000000,1,0x80000001,0x3f7fffff,0xbf7fffff,0x3f800001,0xbf800001,0x3fe00000,0xbfe00000,0x4affffff,0x4b000000,0x4b000001,0x5efffffe,0x5effffff,0x5f000000,0x5f000001,0xdefffffe,0xdeffffff,0xdf000000,0xdf000001,0x7f7fffff,0xff7fffff]
while len(bits)<279:
 n=rng.getrandbits(32)
 if n&0x7f800000 != 0x7f800000: bits.append(n)
nums=[struct.unpack('>f',n.to_bytes(4,'big'))[0].hex() for n in bits]
Path('bits.txt').write_text('\n'.join(f'{b:08x}' for b in bits)+'\n')
Path('probe/main.go').write_text('''package main
import "math"
func conv(v float32) int { return int(v) }
func checked(v float32) float32 { println("eval-once"); return v }
func main() {
    a := [...]float32{'''+','.join(nums)+'''}
    for i := range a { println(conv(a[i])) }
    println(conv(float32(math.Inf(1))))
    println(conv(float32(math.Inf(-1))))
    println(conv(float32(math.NaN())))
    println(int(checked(-1.75)))
}
''')
PY
for variant in int64 defined int32; do
 mkdir "$variant"; cp probe/go.mod "$variant/go.mod"
 case "$variant" in
 int64) printf 'package main\nfunc cv(x float32) int64 {return int64(x)}; func main(){println(cv(1.5))}\n';;
 int32) printf 'package main\nfunc cv(x float32) int32 {return int32(x)}; func main(){println(cv(1.5))}\n';;
 defined) printf 'package main\ntype F float32; func cv(x F) int {return int(x)}; func main(){println(cv(1.5))}\n';;
 esac >"$variant/main.go"
done
controls="$q/controls"
mkdir -p "$controls"/{tools,home}
sys=$(rustc --print sysroot)/bin
for t in cargo rustc rustdoc; do ln -s "$sys/$t" "$controls/tools/$t"; done
for t in cc gcc as ar ld; do ln -s "$(command -v "$t")" "$controls/tools/$t"; done
export GOTRACEBACK=none
scope(){
  path=$1; name=$2; dstdir="$controls/$name"; mkdir "$dstdir"
  cp -a "$path"/. "$dstdir/source"
  (cd "$dstdir/source"; go build -p 1 -o "$dstdir/go" .)
  src="$dstdir/source"
}
refuse(){
  scope "$1" "$2"
  set +e
  "$cli" translate --source "$src" --package . --tests omit --postprocess none --out "$dstdir/rust" >"$dstdir/translate.stdout" 2>"$dstdir/translate.stderr"
  s=$?
  set -e
  test "$s" = 2; test ! -e "$dstdir/rust"; grep -q '"code":"unsupported"' "$dstdir/translate.stderr"
  printf 'refused %s: %s\n' "$2" "$(cat "$dstdir/translate.stderr")"
}
accept(){
  scope "$1" "$2"
  set +e
  (cd "$src"; "$dstdir/go") >"$dstdir/go.stdout" 2>"$dstdir/go.stderr"; gs=$?
  set -e
  test "$gs" = "$3"
  rm "$dstdir/go"
  "$cli" translate --source "$src" --package . --tests omit --postprocess none --out "$dstdir/rust"
  rm -r "$src"
  for p in debug release; do
   opt=; [ "$p" = debug ] || opt=--release
   (cd "$dstdir/rust"; env -i PATH="$controls/tools" HOME="$controls/home" CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$controls/tools/cargo" build --offline --locked $opt --message-format=json >"$dstdir/$p.json")
   ex=$(python3 -c 'import json,sys;print(next(x["executable"] for x in map(json.loads,sys.stdin) if x.get("executable")))' <"$dstdir/$p.json")
   set +e
   env -i PATH="$controls/tools" GOTRACEBACK=none "$ex" >"$dstdir/$p.stdout" 2>"$dstdir/$p.stderr"; rs=$?
   set -e
   test "$rs" = "$gs"; cmp "$dstdir/go.stdout" "$dstdir/$p.stdout"; cmp "$dstdir/go.stderr" "$dstdir/$p.stderr"
   printf 'matched %s %s exit %s raw stdout/stderr\n' "$2" "$p" "$rs"
  done
}
accept "$d/panic/live" int-live 2
accept "$d/panic/shadow" int-shadow 0
# Both branches of a mixed payload graph are valid native Go, but the
# integer-only terminal lowering must not admit either generated crate.
for kind in int text; do
  mkdir "$d/panic/mixed-$kind"
  cp "$d/panic/live/go.mod" "$d/panic/mixed-$kind/go.mod"
  if [[ $kind == int ]]; then choose=true; else choose=false; fi
  cat >"$d/panic/mixed-$kind/main.go" <<GO
package main
func terminal(integer bool) {
    if integer { panic(7) }
    panic("text")
}
func main() { terminal($choose) }
GO
  refuse "$d/panic/mixed-$kind" "int-mixed-$kind"
  grep -q 'unsupported builtin panic' "$dstdir/translate.stderr"
  set +e
  "$dstdir/go" >"$dstdir/go.stdout" 2>"$dstdir/go.stderr"; gs=$?
  set -e
  test "$gs" = 2
  test ! -s "$dstdir/go.stdout"
  if [[ $kind == int ]]; then msg=7; else msg=text; fi
  printf 'panic: %s\n' "$msg" | cmp - "$dstdir/go.stderr"
  printf 'matched native mixed-%s exit %s; translation atomically refused\n' "$kind" "$gs"
done
for k in defer dynamic imported recover unsigned; do refuse "$d/panic/$k" "int-$k"; done
accept "$d/array/success" array-success 0
for k in bounds reassign cross pointer slice value; do refuse "$d/array/$k" "array-$k"; done
# Native Go runs calls before the unordered sibling division. Test both
# the reviewed in-loop expression and a helper without an array of its own.
for shape in inline helper; do
  mkdir "$d/array/order-$shape"
  cp "$d/array/success/go.mod" "$d/array/order-$shape/go.mod"
  cat >"$d/array/order-$shape/main.go" <<'GO'
package main
import "fmt"
func f() int { fmt.Println("called"); return 1 }
GO
  if [[ $shape == inline ]]; then
    printf 'func main(){ for range [1]struct{}{} { var d int; _ = 1/d + f() } }\n'
  else
    printf 'func inside(){ var d int; _ = 1/d + f() }\nfunc main(){ for range [1]struct{}{} { inside() } }\n'
  fi >>"$d/array/order-$shape/main.go"
  refuse "$d/array/order-$shape" "array-order-$shape"
  grep -Fq 'local empty-record array graph mixes calls with potentially trapping operands' "$dstdir/translate.stderr"
  set +e
  "$dstdir/go" >"$dstdir/go.stdout" 2>"$dstdir/go.stderr"; gs=$?
  set -e
  test "$gs" = 2
  printf 'called\n' | cmp - "$dstdir/go.stdout"
  printf 'panic: runtime error: integer divide by zero\n' | cmp - "$dstdir/go.stderr"
done
mkdir "$d/array/order-separate"
cp "$d/array/success/go.mod" "$d/array/order-separate/go.mod"
cat >"$d/array/order-separate/main.go" <<'GO'
package main
import "fmt"
func f() int { fmt.Println("called"); return 1 }
func inside(d int){ x := f(); println(x); println(1/d) }
func main(){ for range [1]struct{}{} { inside(2) } }
GO
accept "$d/array/order-separate" array-order-separate 0
printf 'called\n' | cmp - "$dstdir/go.stdout"
printf '1\n0\n' | cmp - "$dstdir/go.stderr"
accept "$d/float/probe" float-boundaries 0
for k in defined int32 int64; do refuse "$d/float/$k" "float-$k"; done
for k in badcpu baddebug; do
 case "$k" in badcpu) export GOAMD64=v2;; baddebug) export GOAMD64=v1 GOCOMPILEDEBUG=ssa/check/on;; esac
 set +e
 "$cli" translate --source "$d/float/probe" --package . --tests omit --postprocess none --out "$controls/$k" >"$controls/$k.out" 2>"$controls/$k.err"; s=$?
 set -e
 test "$s" = 2; test ! -e "$controls/$k"; grep -q '"code":"float-profile"' "$controls/$k.err"
 printf 'refused %s: %s\n' "$k" "$(cat "$controls/$k.err")"
done
printf 'outerbefore\0panic: -7\n' | cmp - "$controls/int-live/go.stderr"
printf '3\n7\n' | cmp - "$controls/array-success/go.stderr"
[[ $(wc -l <"$controls/float-boundaries/go.stderr") == 284 ]]
