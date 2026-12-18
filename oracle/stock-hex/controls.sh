#!/usr/bin/env bash
# Independent Go controls. Call from verify-stock-hex.sh; the parent owns
# isolated temp teardown and the Go-free Rust replay of accepted outputs.
set -euo pipefail
compiler=$1
w=$2
o=$(cd -- "$(dirname "$0")" && pwd -P)
heap=go1.26.3-linux-amd64-v1-heap
flag=-d=variablemakethreshold=0
g="$w/control-source"
mkdir -p "$g/ok"
printf 'module example.invalid/stock-hex-controls\ngo 1.26.0\n' > "$g/go.mod"
cp "$o/control.go.in" "$g/ok/main.go"
cat >"$w/range-base" <<'GO'
package main
import "fmt"
type box struct { tab [32]byte; next int }
func printable(b byte) byte { if b<32 || b>126 {return '.'}; return b }
func active(d []byte) int {
 p := &box{}
 for i:=range d {p.tab[p.next]=printable(d[i]);p.next++}
 return int(p.tab[0])
}
func main(){fmt.Println("control", active([]byte{66}), candidate("XYZ"))}
GO
for mode in write capacity reslice escape indirect address forwarded forwarded_cap cap_round; do
 mkdir "$g/$mode"
 cp "$w/range-base" "$g/$mode/main.go"
done
cat >>"$g/write/main.go" <<'GO'
func observe(b []byte) int { b[0] = 'q'; return int(b[0]) }
func candidate(s string) int { return observe([]byte(s)) }
GO
cat >>"$g/capacity/main.go" <<'GO'
func observe(b []byte) int { return cap(b) }
func candidate(s string) int { return observe([]byte(s)) }
GO
cat >>"$g/reslice/main.go" <<'GO'
func observe(b []byte) int { return len(b[:cap(b)]) }
func candidate(s string) int { return observe([]byte(s)) }
GO
cat >>"$g/escape/main.go" <<'GO'
func observe(b []byte) []byte { other:=b; return other }
func candidate(s string) int { x:=observe([]byte(s)); return cap(x)+int(x[0]) }
GO
cat >>"$g/indirect/main.go" <<'GO'
func observe(b []byte) int { return int(b[0])+len(b) }
func candidate(s string) int { get:=func(b []byte) int { return int(b[0])+len(b) }; return get([]byte(s)) }
GO
cat >>"$g/address/main.go" <<'GO'
func observe(b []byte) int { p:=&b[0]; *p='R'; return int(b[0]) }
func candidate(s string) int { return observe([]byte(s)) }
GO
cat >>"$g/forwarded/main.go" <<'GO'
func observe(b []byte) int { return len(b) }
func wrap(b []byte) int { return observe(b) }
func candidate(s string) int { return wrap([]byte(s)) }
GO
cat >>"$g/forwarded_cap/main.go" <<'GO'
//go:noinline
func observe(b []byte) int { b[0]='R'; return cap(b) }
//go:noinline
func wrap(b []byte) int { return observe(b) }
//go:noinline
func candidate(s string) int { return wrap([]byte(s)) }
GO
cat >>"$g/cap_round/main.go" <<'GO'
//go:noinline
func escape(s string) []byte { return []byte(s) }
func candidate(s string) int { b:=escape(s); b[0]='z'; return cap(b) }
GO
for mode in unsafe_key unsafe_header effect direct_order grow_negative grow_nil builder_copy builder_cap width precision named uintptr; do mkdir "$g/$mode"; done
for what in key header; do
 bad='i++'; [[ $what != header ]] || bad='d=d[:0]'
 cat >"$g/unsafe_$what/main.go" <<GO
package main
type box struct{ tab [2]byte; next int }
func printable(b byte) byte { if b < 32 { return '.' }; return b }
func run(d []byte) {
 p := &box{}
 for i:=range d { $bad; p.tab[p.next]=printable(d[i]) }
}
func main(){run([]byte{66})}
GO
done
cat >"$g/effect/main.go" <<'GO'
package main
import "fmt"
type box struct{ tab [2]byte; next int }
func noisy(b byte) byte { if b != 0 { fmt.Println("callee evaluated"); return b }; return 0 }
func run(d []byte) {
 p := &box{}
 for i:=range d { p.tab[p.next]=noisy(d[i]) }
}
func main(){run([]byte{66})}
GO
cat >"$g/direct_order/main.go" <<'GO'
package main
import "fmt"
type box struct{ tab [2]byte; next int }
func printable(b byte) byte { if b < 32 { return '.' }; return b }
func run(d []byte) {
 p := &box{}
 var i int
 fmt.Println("before")
 p.tab[p.next]=printable(d[i])
}
func main(){run(nil)}
GO
cat >"$g/grow_negative/main.go" <<'GO'
package main
import ("fmt";"strings")
func amount() int { fmt.Println("Grow argument evaluated"); return -1 }
func main(){ var b strings.Builder; b.Grow(amount()) }
GO
cat >"$g/grow_nil/main.go" <<'GO'
package main
import ("fmt";"strings")
func amount() int { fmt.Println("Grow nil argument evaluated"); return -1 }
func main(){ var b *strings.Builder; b.Grow(amount()) }
GO
cat >"$g/builder_copy/main.go" <<'GO'
package main
import ("fmt";"strings")
func main(){ var b strings.Builder; a:=b; fmt.Println(a.String()) }
GO
cat >"$g/builder_cap/main.go" <<'GO'
package main
import ("fmt";"strings")
func main(){ var b strings.Builder; b.Grow(7); fmt.Println(b.Cap()) }
GO
for unit in width precision named uintptr; do
 directive='%#8U'; arg='65'; decl=''
 case "$unit" in
  precision) directive='%#.6U';;
  named) directive='%#U'; arg='custom(65)'; decl='type custom int; func (c custom) Format(s fmt.State, verb rune) { _,_ = s.Write([]byte("own-formatter")) }';;
  uintptr) directive='%#U'; arg='uintptr(65)';;
 esac
 cat >"$g/$unit/main.go" <<GO
package main
import "fmt"
$decl
func main(){fmt.Println(fmt.Sprintf("$directive",$arg))}
GO
done

# A conversion to a supported named byte error can occur without explicit
# syntax in a call. Also exercise an ordinary helper with a scalar result
# and a method receiver so the order proof is independent of source order.
for unit in tag_order tag_hidden_order tag_method_order; do
 mkdir "$g/$unit"
 cat >"$g/$unit/zz_tag.go" <<'GO'
package main
import "fmt"
type Code byte
func (c Code) Error() string { return fmt.Sprintf("%#U", int(c)) }
func mark() Code { fmt.Println("mark evaluated"); return Code(7) }
GO
done
cat >"$g/tag_order/main.go" <<'GO'
package main
import "fmt"
func sink(v int, e error) { fmt.Println(v, e.Error()) }
func run(k int) { sink(1/k, mark()) }
func main() { run(0) }
GO
cat >"$g/tag_hidden_order/main.go" <<'GO'
package main
import "fmt"
func sink(v, n int) { fmt.Println(v,n) }
func run(k int) { sink(1/k, hidden()) }
func main() { run(0) }
GO
cat >>"$g/tag_hidden_order/zz_tag.go" <<'GO'
func hidden() int { var e error = mark(); fmt.Println(e.Error()); return 7 }
GO
cat >"$g/tag_method_order/main.go" <<'GO'
package main
import "fmt"
type Report int
func (r Report) sink(v int, e error) { fmt.Println(int(r), v, e.Error()) }
func run(k int) { var r Report; r.sink(1/k, mark()) }
func main() { run(0) }
GO

# The capacity proof does not make the reader call pure, even when its
# formal only exposes byte values and the callee returns a plain integer.
mkdir "$g/direct_byte_read_order"
cat >"$g/direct_byte_read_order/main.go" <<'GO'
package main
import "fmt"
func printable(b byte)byte { if b==0 {return 46}; return b }
func consume(b []byte) int {
    for i:=range b { fmt.Println(b[i],printable(b[i])) }
    return len(b)
}
func run(k int, s string) { fmt.Println(1/k, consume([]byte(s))) }
func main() { run(0,"A") }
GO

for unit in ok write capacity reslice escape indirect address forwarded forwarded_cap cap_round unsafe_key unsafe_header effect direct_order grow_negative grow_nil builder_copy builder_cap width precision named uintptr tag_order tag_hidden_order tag_method_order direct_byte_read_order; do
 (cd "$g"; go build -p 1 -buildvcs=false "-gcflags=all=$flag" -o "$w/go-control-$unit" "./$unit")
done
for unit in unsafe_key unsafe_header direct_order grow_negative grow_nil tag_order tag_hidden_order tag_method_order direct_byte_read_order; do
 if "$w/go-control-$unit" >"$w/go-control-$unit.out" 2>&1; then exit 1; fi
done
for unit in ok write capacity reslice escape indirect address forwarded forwarded_cap cap_round effect builder_copy builder_cap width precision named uintptr; do
 "$w/go-control-$unit" >"$w/go-control-$unit.out"
done
python3 -E - "$w" <<'PY'
from pathlib import Path
import sys
w=Path(sys.argv[1])
def out(mode):
    return (w/f'go-control-{mode}.out').read_bytes()
positive=out('ok')
assert positive.startswith(b'range 5125 65 11 255\ndirect byte use 323 0\n'), positive
assert b"builder 3 true 1 true AB\x00 AB\x00\xff\n" in positive, positive
assert b"tag slot % U+0027 ''' true 0 false false true\n" in positive, positive
assert b'i64=U+8000000000000000' in positive and b'u64=U+FFFFFFFFFFFFFFFF' in positive, positive
assert positive.endswith(b"ordered divisor 4\nordered mark\nordered tag 4 U+0041 'A'\n"), positive
for mode in ('tag_order','tag_hidden_order','tag_method_order'):
    assert out(mode).startswith(b'mark evaluated\n') and b'divide by zero' in out(mode), (mode,out(mode))
assert out('direct_byte_read_order').startswith(b'65 65\n') and b'divide by zero' in out('direct_byte_read_order')
assert out('named')==b'own-formatter\n'
assert out('effect') == b'callee evaluated\n'
assert out('cap_round') == b'control 66 8\n'
assert out('forwarded') == b'control 66 3\n'
assert out('forwarded_cap') == b'control 66 32\n'
assert out('grow_negative').startswith(b'Grow argument evaluated\n') and b'strings.Builder.Grow: negative count' in out('grow_negative')
assert out('grow_nil').startswith(b'Grow nil argument evaluated\n') and b'nil pointer' in out('grow_nil')
for mode in ('unsafe_key','unsafe_header','direct_order'):
    assert b'index out of range' in out(mode), (mode,out(mode))
PY

translate(){
 "$compiler" translate --source "$g" --package "./$1" --tests omit \
  --append-profile "$heap" --postprocess none --out "$w/rust-control-$1"
}
for unit in ok forwarded grow_negative grow_nil; do translate "$unit"; done
for unit in write capacity reslice escape indirect address forwarded_cap cap_round unsafe_key unsafe_header effect direct_order builder_copy builder_cap width precision named uintptr tag_order tag_hidden_order tag_method_order direct_byte_read_order; do
 if translate "$unit" >"$w/refused-control-$unit.log" 2>&1; then
  echo "unexpected control admission: $unit" >&2
  exit 1
 else
  test "$?" = 2
 fi
 test ! -e "$w/rust-control-$unit"
done
for unit in write capacity reslice escape indirect forwarded_cap cap_round; do
 grep -Fq 'dynamic string-to-byte conversion' "$w/refused-control-$unit.log"
done
grep -Eq 'scalar address requires|dynamic string-to-byte conversion' "$w/refused-control-address.log"
for unit in unsafe_key unsafe_header effect direct_order; do
 grep -Fq 'separate a map, pointer or slice read' "$w/refused-control-$unit.log"
done
for unit in builder_copy builder_cap; do
 grep -Fiq 'builder' "$w/refused-control-$unit.log"
done
for unit in width precision named uintptr; do
 grep -Eq 'format|fmt.State|uintptr' "$w/refused-control-$unit.log"
done
for unit in tag_order tag_hidden_order tag_method_order; do
 grep -Fq 'named byte error graph mixes calls with potentially trapping operands' "$w/refused-control-$unit.log"
done
grep -Fq 'direct byte read graph mixes calls with potentially trapping operands' "$w/refused-control-direct_byte_read_order.log"
