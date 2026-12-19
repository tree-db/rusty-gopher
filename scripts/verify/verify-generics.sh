#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
test "$(go env GOVERSION)" = go1.26.3
stock="$(go env GOROOT)/test/typeparam/issue48424.go"
pinned="$d/upstream/go-issue48424/issue48424.go"
pin=abd0059640afa634b0ee3fa1e646d08b1a521b984cc2944201cedcca160a0823
printf '%s  %s\n' "$pin" "$stock" "$pin" "$pinned" | sha256sum -c
(cd "$d";go build -buildvcs=false -trimpath -o "$w/rusty" .)
mkdir -p "$w/go"
printf 'module example.org/go-generic-check\ngo 1.26.0\n' >"$w/go/go.mod"
cp "$pinned" "$w/go/"
(cd "$w/go";go build -buildvcs=false -o "$w/go-issue" .)
"$w/go-issue"
for dst in rust repeat; do "$w/rusty" translate --source "$w/go" --out "$w/$dst"; done
diff -ru "$w/rust" "$w/repeat"
if [[ -d "$d/generated/go-issue48424" ]];then diff -ru "$d/generated/go-issue48424" "$w/rust";fi
python3 - "$w/rust/go2rust-specializations.json" <<'PY'
import json,sys
r=json.load(open(sys.argv[1]))
assert {(x['function'],tuple(x['go_type_args'])) for x in r}=={('identity',('int',)),('min',('int',)),('min',('string',)),('max',('int',))}
assert len(r)==len({x['rust_symbol'] for x in r})==4
PY
for mode in debug release;do
 flags=();if [[ "$mode" = release ]];then flags=(--release);fi
 cargo build --offline --locked "${flags[@]}" --manifest-path "$w/rust/Cargo.toml"
 env -i PATH=/usr/bin:/bin "$w/rust/target/$mode/go2rust-output"
done

# Change only min[string], leaving shared source and min[int] untouched.
cp -a "$w/repeat" "$w/one-mutant"
python3 - "$w/one-mutant" <<'PYMUT'
import json,pathlib,re,sys
root=pathlib.Path(sys.argv[1])
rows=json.loads((root/"go2rust-specializations.json").read_text())
sym=next(x["rust_symbol"] for x in rows if x["function"]=="min" and x["go_type_args"]==["string"])
target=root/"src/ported/issue48424.rs"
src=target.read_text()
a=src.index("fn "+sym); b=src.index("pub",a+1)
block=src[a:b]
assert block.count(" < ") == 1
target.write_text(src[:a]+block.replace(" < "," > ")+src[b:])
PYMUT
cargo build --offline --locked --manifest-path "$w/one-mutant/Cargo.toml"
if env -i PATH=/usr/bin:/bin "$w/one-mutant/target/debug/go2rust-output" >"$w/one-mutant.out" 2>&1; then exit 1;fi
grep -Fq 'min("foo", "bar") failed' "$w/one-mutant.out"

# Reverse the shared generic comparator in a disposable source copy.
sed -i 's/if x < y {/if x > y {/' "$w/go/issue48424.go"
(cd "$w/go";go build -buildvcs=false -o "$w/go-mutant" .)
if "$w/go-mutant" >"$w/go-mutant.out" 2>&1;then exit 1;fi
grep -Fq 'min(2, 3) failed' "$w/go-mutant.out"
"$w/rusty" translate --source "$w/go" --out "$w/mutant"
cargo build --offline --locked --manifest-path "$w/mutant/Cargo.toml"
if env -i PATH=/usr/bin:/bin "$w/mutant/target/debug/go2rust-output" >"$w/rust-mutant.out" 2>&1; then exit 1;fi
grep -Fq 'min(2, 3) failed' "$w/rust-mutant.out"

# Independent specialization identity, cross-file dispatch, rounding, and test scope.
g="$w/probe";mkdir "$g"
printf 'module example.org/scalar-spec\ngo 1.26.0\n' >"$g/go.mod"
cat >"$g/poly.go" <<'GO'
package main
func same[T int|int64|string|uint8](x T) T { return x }
func divide[T int|float64]() T { return T(1)/T(2) }
func huge[T uint64]() T { return T(uint64(18446744073709551615)) }
func zero[T float64]() T { return -T(0) }
func inc[T uint8]() T { return T(255)+1 }
func implicit[T int|int64]() T { var x T = 1.0; return x + 2.0 }
func direct[T int]() T { return 4.0 }
func add[T int|string](x,y T) T {return x+y}
GO
cat >"$g/main.go" <<'GO'
package main
import "fmt"
func main() {
 fmt.Println(same(3),same[int](4),same[int64](5),same[byte](6),same[uint8](7))
 fmt.Println(divide[int](), divide[float64]()>0, huge[uint64](), inc[byte]())
 if 1/zero[float64]()>0 {panic("lost signed zero")}
 fmt.Println(add(8,9),add("left","right"))
 fmt.Println(implicit[int](),implicit[int64](),direct[int]())
}
GO
cat >"$g/poly_test.go" <<'GO'
package main
import "testing"
func TestSpecific(t *testing.T){if same("from test")!="from test"{t.Errorf("bad %s","value")}}
GO
(cd "$g";go build -buildvcs=false -o "$w/probe-go" .;go test -buildvcs=false -count=1 .)
"$w/probe-go" >"$w/probe-go.out"
"$w/rusty" translate --source "$g" --out "$w/probe-rust"
python3 - "$w/probe-rust/go2rust-specializations.json" <<'PY'
import json,sys
r=json.load(open(sys.argv[1]))
sames=[(tuple(x["go_type_args"]),x.get("test_only",False)) for x in r if x["function"]=="same"]
assert sorted(sames)==[(("int",),False),(("int64",),False),(("string",),True),(("uint8",),False)],sames
PY
for mode in debug release;do
 flags=();if [[ "$mode" = release ]];then flags=(--release);fi
 cargo test --offline --locked "${flags[@]}" --manifest-path "$w/probe-rust/Cargo.toml"
 cargo run --quiet --offline --locked "${flags[@]}" --manifest-path "$w/probe-rust/Cargo.toml" >"$w/probe-rust.out"
 cmp "$w/probe-go.out" "$w/probe-rust.out"
done
"$w/rusty" translate --source "$g" --package . --tests omit --out "$w/no-test"
test ! -e "$w/no-test/src/ported/poly_test.rs"
if grep -q '"test_only"' "$w/no-test/go2rust-specializations.json";then exit 1;fi
cat >"$g/dropped_test.go" <<'GO'
package main
import "testing"
func TestOmitted(t *testing.T){if drop(false){t.Errorf("should not run %s","omitted")}}
func drop[T bool](x T) T {return x}
GO
(cd "$g";go test -buildvcs=false -count=1 .)
"$w/rusty" translate --source "$g" --package . --tests unit --test-file poly_test.go --out "$w/one-test"
python3 - "$w/one-test/go2rust-specializations.json" <<'PYSEL'
import json,sys
rows=json.load(open(sys.argv[1]))
assert any(x["function"]=="same" and x.get("test_only") for x in rows)
assert not any(x["function"]=="drop" for x in rows)
PYSEL
test ! -e "$w/one-test/src/ported/dropped_test.rs"
cargo test --offline --locked --manifest-path "$w/one-test/Cargo.toml"


mkdir "$w/bad"
printf 'module example.org/refuse\ngo 1.26.0\n' >"$w/bad/go.mod"
for mode in higher-order reverse-inferred nested variadic tuple exported composite;do
 case "$mode" in
 higher-order) src='func f[T int](x T) T{return x};func main(){p:=f[int];_=p(1)}' ;;
 reverse-inferred) src='func f[T int](x T) T{return x};func main(){var p func(int)int=f;_=p(1)}' ;;
 nested) src='func f[T int](x T) T{return x};func g[T int](x T)T{return f(x)};func main(){_=g(1)}' ;;
 variadic) src='func f[T int](x ...T) T{return x[0]};func main(){_=f(1)}' ;;
 tuple) src='func f[T int](a,b T)T{return a};func p()(int,int){return 1,2};func main(){_=f(p())}' ;;
 exported) src='func F[T int](x T) T{return x};func main(){_=F(1)}' ;;
 composite) src='func f[T comparable](x T) bool{return x==x};func main(){_=f([1]int{1})}' ;;
 esac
 printf 'package main\n%s\n' "$src" >"$w/bad/main.go"
 (cd "$w/bad";go build -buildvcs=false -o "$w/go-bad" .)
 if "$w/rusty" translate --source "$w/bad" --out "$w/bad-$mode" >"$w/$mode.log" 2>&1;then exit 1;fi
 grep -q '"code":"unsupported"' "$w/$mode.log"
 test ! -e "$w/bad-$mode"
done

echo 'PASS: unchanged Go compiler regression #48424, 4 inferred specializations, Go/Rust mutant traps, scalar test scope and fail-closed controls'
