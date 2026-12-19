#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd);w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
(cd "$d"; go build -buildvcs=false -trimpath -o "$w/rusty" .)
mkdir "$w/go"
printf 'module example.org/layout-width\ngo 1.26.0\n' >"$w/go/go.mod"
cat >"$w/go/layout.go" <<'GO'
package layout
import u "unsafe"
type Padded struct { Start byte; View []byte; Label string }
type Tail struct { Count uint64; Empty struct{} }
func add(n, size uint64) uint64 {return n+size}
func Width[E any](n uint64) uint64 {
 var witness E
 size := uint64(u.Sizeof(witness))
 return add(n,size)
}
func Production() uint64 {return Width[byte](2)}
GO
cat >"$w/go/layout_test.go" <<'GO'
package layout
import "testing"
func TestLayout(t *testing.T) {
 if Production()!=3 || Width[string](2)!=18 || Width[Padded](2)!=50 || Width[Tail](2)!=18 || Width[[0]uint64](2)!=2 || Width[[2]string](2)!=34 || Width[[]byte](2)!=26 || Width[*Padded](2)!=10 || Width[struct{}](2)!=2 || Width[uint8](2)!=3 {
  t.Fatalf("incorrect Go layout")
 }
}
GO
(cd "$w/go";go test -buildvcs=false -count=1 -v .)
for dest in rust repeat;do
 "$w/rusty" translate --source "$w/go" --package . --out "$w/$dest"
done
diff -ru "$w/rust" "$w/repeat"
"$w/rusty" translate --source "$w/go" --package . --tests omit --out "$w/omit"
python3 - "$w/rust" "$w/omit" <<'PY'
import json,pathlib,sys
p,o = map(pathlib.Path,sys.argv[1:])
def decl(d):
 x=json.loads((d/'go2rust-abi-size.json').read_text());assert x['layout']=='Go gc/amd64' and x['rust_external_generic_abi'] is False
 x,=x['declarations'];assert x['go']=='layout.go' and x['function']=='Width' and x['go_exported']
 return x['instances']
spec=decl(p)
assert {tuple(x['go_type_args']): x['go_abi_sizes_bytes'][0] for x in spec}=={
 ('string',):16,('example.org/layout-width.Padded',):48,('example.org/layout-width.Tail',):16,
 ('[0]uint64',):0,('[2]string',):32,('[]uint8',):24,('*example.org/layout-width.Padded',):8,('struct{}',):0,('uint8',):1}
only,=decl(o)
assert only['go_type_args']==['uint8'] and not only.get('test_only')
assert all(x.get('test_only',False)==(x['go_type_args']!=['uint8']) for x in spec)
r=(p/'src/ported/layout.rs').read_text()
assert 'g_witness' not in r and 'pub fn g_Width' not in r
PY
for profile in debug release;do
 flags=();if [[ "$profile" == release ]];then flags=(--release);fi
 cargo test --offline --locked "${flags[@]}" --manifest-path "$w/rust/Cargo.toml"
 cargo build --offline --locked "${flags[@]}" --manifest-path "$w/omit/Cargo.toml"
done
# Mutate just the native ABI constant in one specialization; a passing
# shared-source test mutation would not verify the generated check.
python3 - "$w/rust" <<'PY'
import json,pathlib,re,sys
p=pathlib.Path(sys.argv[1]); rs=p/'src/ported/layout.rs'
spec=json.loads((p/'go2rust-abi-size.json').read_text())['declarations'][0]['instances']
name=next(x['rust_symbol'] for x in spec if x['go_type_args']==['example.org/layout-width.Padded'])
s=rs.read_text(); s,n=re.subn('(fn '+name+r'\([^}]*?)(48u64)',r'\g<1>8u64',s)
assert n==1
rs.write_text(s)
PY
if cargo test --offline --locked --manifest-path "$w/rust/Cargo.toml" >"$w/mutant" 2>&1;then exit 1;fi
grep -q 'incorrect Go layout' "$w/mutant"
# Real Go accepts these programs. Reject instead of dropping an expression,
# treating a map layout as an exposed ABI or permitting general unsafe.
rm "$w/go/layout_test.go"
cp "$w/go/layout.go" "$w/original"
for c in escape unsupported unsafe;do
 cp "$w/original" "$w/go/layout.go"
 case "$c" in
 escape)
  sed -i '/size := uint64/a\ _ = witness' "$w/go/layout.go"
  expected='layout witness is only usable by the unevaluated Sizeof operand';;
 unsupported)
  sed -i 's/Width\[byte\](2)/Width[map[int]int](2)/' "$w/go/layout.go"
  expected='type argument lacks a supported concrete identity';;
 unsafe)
  echo 'func Alignment() uint64 {return uint64(u.Alignof(uint64(0)))}' >>"$w/go/layout.go"
  expected='unsafe is only admitted for certified Go ABI Sizeof operands';;
 esac
 (cd "$w/go";go test -buildvcs=false -count=1 .)
 if "$w/rusty" translate --source "$w/go" --package . --out "$w/bad-$c" >"$w/$c" 2>&1;then exit 1;fi
 grep -Fq "$expected" "$w/$c"
 test ! -e "$w/bad-$c"
done
echo 'PASS: Go ABI layout specializations, production/test scope, native mutation and fail-closed unsupported cases'
