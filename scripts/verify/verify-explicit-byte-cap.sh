#!/usr/bin/env bash
# Compare an already qualified compiler with the explicit cap repair.
set -euo pipefail
(( $# <= 2 )) || { echo "usage: $0 [candidate] [baseline]" >&2; exit 2; }
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
sys="$(rustc --print sysroot)/bin"
[[ $("$sys/rustc" --version | awk '{print $2}') == 1.93.1 ]]
mkdir -p "$w"/{home,tools,tmp}
export HOME="$w/home" TMPDIR="$w/tmp" GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1
unset GOCOMPILEDEBUG GODEBUG CARGO_TARGET_DIR
[[ $(go version | awk '{print $3,$4}') == 'go1.26.3 linux/amd64' ]]
c=${1:-"$w/compiler"}; before=${2:-}
if (( $# == 0 )); then (cd "$d"; go build -p 1 -buildvcs=false -o "$c" .); fi
c=$(realpath -e "$c")
if [[ -n "$before" ]]; then before=$(realpath -e "$before"); fi
translate() {
 "$1" translate --source "$w/$2" --package . --tests omit --postprocess none \
  --append-profile go1.26.3-linux-amd64-v1-heap --out "$w/$3"
}
for n in local forwarded tuple field view shared closure field-calls pointer-field-calls call-tuple nested range alias-index nested-copy variadic-fixed variadic-spread closure-capture closure-sibling closure-chain closure-cross nested-only capture-positive sibling-positive variadic-positive shadow positive; do
 mkdir "$w/$n"
 printf 'module example.org/explicit-cap\n\ngo 1.26.3\n' >"$w/$n/go.mod"
 cat >"$w/$n/main.go" <<'GO'
package main
import "fmt"
func main(){fmt.Println(run("xyz"))}
GO
done
cat >>"$w/local/main.go" <<'GO'
//go:noinline
func run(s string) int { b:=[]byte(s); b[0]='R'; alias:=b;return cap(alias) }
GO
cat >>"$w/forwarded/main.go" <<'GO'
//go:noinline
func observe(b []byte) int { b[0]='R';return cap(b) }
//go:noinline
func relay(b []byte) int { return observe(b) }
//go:noinline
func run(s string) int { return relay([]byte(s)) }
GO
cat >>"$w/tuple/main.go" <<'GO'
//go:noinline
func makeTuple(s string)(int,[]byte){return 3,[]byte(s)}
func run(s string) int { _,b:=makeTuple(s);return cap(b) }
GO
cat >>"$w/field/main.go" <<'GO'
type Row struct{ b []byte }
//go:noinline
func run(s string) int { r:=Row{b:[]byte(s)};r.b[0]='R';return cap(r.b) }
GO
cat >>"$w/view/main.go" <<'GO'
//go:noinline
func run(s string) int { b:=[]byte(s); b[0]='R'; return cap(b[1:]) }
GO
cat >>"$w/shared/main.go" <<'GO'
//go:noinline
func run(s string) int { b:=[]byte(s);b[0]='R'; other:=append(b,42);return cap(other) }
GO
cat >>"$w/closure/main.go" <<'GO'
//go:noinline
func run(s string) int {
 fn:=func(b []byte)int{b[0]='R';return cap(b)};return fn([]byte(s))
}
GO
cat >>"$w/field-calls/main.go" <<'GO'
type box struct{ b []byte }
//go:noinline
func stash(b []byte)box{return box{b:b}}
//go:noinline
func back(r box)[]byte{return r.b}
//go:noinline
func run(s string)int{b:=[]byte(s);b[0]='R';return cap(back(stash(b)))}
GO
cat >>"$w/pointer-field-calls/main.go" <<'GO'
type box struct{ b []byte }
//go:noinline
func stash(b []byte)*box{return &box{b:b}}
//go:noinline
func back(r *box)[]byte{return r.b}
//go:noinline
func run(s string)int{b:=[]byte(s);b[0]='R';return cap(back(stash(b)))}
GO
cat >>"$w/call-tuple/main.go" <<'GO'
//go:noinline
func pack(s string)(int,[]byte){return 3,[]byte(s)}
//go:noinline
func capAt(i int,b []byte)int{b[0]='R';return cap(b)}
func run(s string)int{return capAt(pack(s))}
GO
cat >>"$w/nested/main.go" <<'GO'
//go:noinline
func run(s string)int{b:=[]byte(s);b[0]='R';m:=[][]byte{b};return cap(m[0])}
GO
cat >>"$w/range/main.go" <<'GO'
//go:noinline
func run(s string)int{
 b:=[]byte(s);b[0]='R';m:=[][]byte{b};for _,v:=range m{return cap(v)};return 0
}
GO
cat >>"$w/alias-index/main.go" <<'GO'
//go:noinline
func run(s string)int{
 b:=[]byte(s);b[0]='R';m:=make([][]byte,1);alias:=m;alias[0]=b;return cap(m[0])
}
GO
cat >>"$w/nested-copy/main.go" <<'GO'
//go:noinline
func run(s string)int{
 b:=[]byte(s);b[0]='R';xs:=make([][]byte,1);copy(xs,[][]byte{b});return cap(xs[0])
}
GO
cat >>"$w/variadic-fixed/main.go" <<'GO'
//go:noinline
func observe(b []byte,rest ...int)int{b[0]='R';return cap(b)+len(rest)}
func run(s string)int{return observe([]byte(s),1)}
GO
cat >>"$w/variadic-spread/main.go" <<'GO'
//go:noinline
func observe(prefix int,rest ...byte)int{rest[0]='R';return cap(rest)+prefix}
func run(s string)int{return observe(1,[]byte(s)...)}
GO
cat >>"$w/closure-capture/main.go" <<'GO'
func mutate(b []byte){b[0]='R'}
//go:noinline
func observe(b []byte)int{mutate(b);f:=func()[]byte{return b};return cap(f())}
func run(s string)int{return observe([]byte(s))}
GO
cat >>"$w/capture-positive/main.go" <<'GO'
//go:noinline
func front(b []byte)[]byte{f:=func()[]byte{return b};return f()}
func run(s string)int{return cap(front(make([]byte,3,17)))+len(front([]byte(s)))}
GO
cat >>"$w/variadic-positive/main.go" <<'GO'
//go:noinline
func length(b []byte, rest ...int)int{return len(b)+len(rest)}
func run(s string)int{return cap(make([]byte,3,17))+length([]byte(s),1)}
GO
cat >>"$w/closure-sibling/main.go" <<'GO'
func mutate(b []byte){b[0]=82}
//go:noinline
func observe(b []byte)int{
 mutate(b)
 f:=func()[]byte{return b}
 g:=func()[]byte{return f()}
 return cap(g())
}
func run(s string)int{return observe([]byte(s))}
GO
cat >>"$w/closure-chain/main.go" <<'GO'
func mutate(b []byte){b[0]=82}
//go:noinline
func observe(b []byte)int{
 mutate(b)
 f:=func()[]byte{return b}
 g:=func()[]byte{return f()}
 h:=func()[]byte{return g()}
 i:=func()[]byte{return h()}
 return cap(i())
}
func run(s string)int{return observe([]byte(s))}
GO
cat >>"$w/closure-cross/main.go" <<'GO'
func mutate(b []byte){b[0]=82}
func relay(x []byte)[]byte{return x}
//go:noinline
func observe(b []byte)int{
 mutate(b)
 f:=func()[]byte{return b}
 g:=func(x []byte)[]byte {if len(x)==0{return x};return relay(f())}
 h:=func()[]byte{return relay(g(make([]byte,1,17)))}
 return cap(h())
}
func run(s string)int{return observe([]byte(s))}
GO
cat >>"$w/sibling-positive/main.go" <<'GO'
func mutate(b []byte){b[0]=82}
func relay(x []byte)[]byte{return x}
//go:noinline
func front(b []byte)[]byte{
 f:=func()[]byte{return b}
 g:=func()[]byte{return relay(f())}
 h:=func()[]byte{return relay(g())}
 return h()
}
func run(s string)int{return cap(front(make([]byte,3,17)))+len(front([]byte(s)))}
GO
cat >>"$w/nested-only/main.go" <<'GO'
func run(s string)int{
 b:=make([]byte,len(s),17)
 f:=func()[]byte{g:=func()[]byte{return b};return g()}
 return cap(f())
}
GO
cat >>"$w/shadow/main.go" <<'GO'
func cap(a []byte)int{return len(a)}
func run(s string)int{return cap([]byte(s))}
GO
cat >>"$w/positive/main.go" <<'GO'
func size(b []byte)int{return len(b)}
func readOnlyForward(b []byte)int{return size(b)}
func identity(b []byte)[]byte{return b}
//go:noinline
func run(s string)int{
 b:=[]byte(s);b[0]='R'
 a:=make([]byte,len(s),17);copy(a,[]byte(s))
 return cap(identity(a))+len(b)+readOnlyForward([]byte(s))+len(identity([]byte(s)))
}
GO
check_go() {
 (cd "$w/$1"; go run -p 1 -gcflags=all=-d=variablemakethreshold=0 .) >"$w/go-$1"
 grep -Fxq "$2" "$w/go-$1"
}
for n in local forwarded tuple field view shared closure field-calls pointer-field-calls call-tuple nested range alias-index nested-copy variadic-fixed variadic-spread closure-capture closure-sibling closure-chain closure-cross; do
 case "$n" in
  tuple|pointer-field-calls|call-tuple) expected=8;;
  alias-index|nested-copy) expected=8;;
  variadic-fixed|variadic-spread) expected=33;;
  view) expected=31;;
  *) expected=32;;
 esac
 check_go "$n" "$expected"
 rc=0; translate "$c" "$n" "reject-$n" >"$w/$n.log" 2>&1 || rc=$?
 if [[ "$rc" != 2 || -e "$w/reject-$n" || -L "$w/reject-$n" ]] ||
   ! grep -Fq 'explicit cap with unmodeled slice capacity' "$w/$n.log"; then
   cat "$w/$n.log" >&2; exit 1
 fi
done
check_go nested-only 17
rc=0; translate "$c" nested-only nested-unsupported >"$w/nested-unsupported.log" 2>&1 || rc=$?
if [[ $rc != 2 || -e "$w/nested-unsupported" ]] ||
   ! grep -Fq 'nested local inline closures not lowered' "$w/nested-unsupported.log"; then
 cat "$w/nested-unsupported.log" >&2; exit 1
fi
for name in cargo rustc rustdoc; do ln -s "$sys/$name" "$w/tools/$name"; done
for name in cc gcc as ar ld; do ln -s "$(realpath -- "$(command -v "$name")")" "$w/tools/$name"; done
! PATH="$w/tools" command -v go
native() {
 local root=$1; shift
 (cd "$root"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/tmp" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" run --locked --offline --quiet "$@")
}
for n in shadow positive capture-positive sibling-positive variadic-positive; do
 case "$n" in
  shadow) expected=3;;
  positive) expected=26;;
  capture-positive|sibling-positive) expected=20;;
  variadic-positive) expected=21;;
 esac
 check_go "$n" "$expected"
 translate "$c" "$n" "rust-$n"
 if [[ -n "$before" ]]; then
  translate "$before" "$n" "before-$n"
  diff -rq "$w/rust-$n" "$w/before-$n"
 fi
 for mode in debug release; do
  flags=(); if [[ $mode == release ]]; then flags+=(--release); fi
  native "$w/rust-$n" "${flags[@]}" >"$w/rust-$n-$mode.txt"
  cmp "$w/go-$n" "$w/rust-$n-$mode.txt"
 done
done
if [[ -n "$before" ]]; then
 for n in forwarded variadic-fixed variadic-spread closure-capture closure-sibling closure-chain closure-cross; do
  rc=0; translate "$before" "$n" "old-$n" >"$w/old-$n.log" 2>&1 || rc=$?
  if [[ $rc == 0 ]]; then
   case "$n" in
    forwarded|closure-capture|closure-sibling|closure-chain|closure-cross) wrong=3;;
    *) wrong=4;;
   esac
   native "$w/old-$n" --release >"$w/old-$n.txt"
   grep -Fxq "$wrong" "$w/old-$n.txt"
   ! cmp -s "$w/go-$n" "$w/old-$n.txt"
  elif [[ $rc != 2 || -e "$w/old-$n" ]] ||
       ! grep -Fq 'explicit cap with unmodeled slice capacity' "$w/old-$n.log"; then
   cat "$w/old-$n.log" >&2; exit 1
  fi
 done
fi
echo 'PASS: twenty Go-observed cap exposures refused atomically; unrelated and shadowed cap preserve Go/Rust and previous Rust output.'
