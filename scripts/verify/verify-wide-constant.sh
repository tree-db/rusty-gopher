#!/usr/bin/env bash
set -euo pipefail
d=$(cd -- "$(dirname "$0")/../.." && pwd -P)
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
export GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOWORK=off GOTOOLCHAIN=local GOENV=off GOFLAGS= GOEXPERIMENT= GOPROXY=off GOMAXPROCS=1
export CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR GOCOMPILEDEBUG GODEBUG
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
test "$(rustc --version | awk '{print $2}')" = 1.93.1
compiler=${1:-"$w/gopher"}
if [[ $# == 0 ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -trimpath -gcflags=example.invalid/go2rust/...=-l -o "$compiler" .)
fi
s="$w/go"
valid=(ok export_int export_rune)
invalid=(default_int default_rune signed_low unsigned_negative unsigned_high typed_declaration)
for unit in values "${valid[@]}" "${invalid[@]}"; do mkdir -p "$s/$unit"; done
printf 'module example.org/wide\ngo 1.26.0\n' >"$s/go.mod"
cat >"$s/values/decl.go" <<'GO'
package values
const (
 mask = 0x8080808080808080
 high = 1 << 63
 low = -high-1
 enormous = 1 << 180
 enorminus = -enormous
 unusedHigh = 1 << 255
 unusedLow = -unusedHigh
 wideRune = 'A' << 32
 minusRune = -wideRune
 unusedRune = 'Z' << 196
 TypedMax uint64 = (1<<64)-1
 TypedRune int64 = wideRune
 DefaultMax = (1<<63)-1
 DefaultMin = -1<<63
 DefaultRune = '\U0001f980'
 RuneEdge = 'A' + (1<<31)-66
 RuneFloor = 'A' - (1<<31)-65
)
func Shadow(mask uint64) uint64 { return mask | 6 }
GO
cat >"$s/values/use.go" <<'GO'
package values
func Word(v uintptr) uintptr { return v & mask }
func Typed() (uint64, uint64, int64) {
 var a uint64 = mask
 return a, high, low+1
}
func Folded() (int, int64, bool, bool, int) {
 a := [enormous>>178]int{enormous>>179: 7}
 return len(a), enorminus>>117, float64(enormous)==0x1p180, float64(enorminus)== -0x1p180, a[2]
}
func Runes() (int64,int64,rune,rune) { return wideRune,minusRune,wideRune>>32,minusRune>>32 }
GO
cat >"$s/ok/main.go" <<'GO'
package main
import ("fmt"; w "example.org/wide/values")
func main() {
 word := w.Word(^uintptr(0))
 a,b,c := w.Typed()
 fmt.Println(word,a,b,c)
 d,e,f,g,h := w.Folded()
 fmt.Println(d,e,f,g,h)
 j,k,l,m := w.Runes()
 fmt.Println(j,k,l,m)
 shadow := w.Shadow(1)
 fmt.Println(shadow, w.TypedMax,w.TypedRune,w.DefaultMax,w.DefaultMin,w.DefaultRune,w.RuneEdge,w.RuneFloor)
}
GO
cat >"$w/expected" <<'LINES'
9259542123273814144 9259542123273814144 9223372036854775808 -9223372036854775808
4 -9223372036854775808 true true 7
279172874240 -279172874240 65 -65
7 18446744073709551615 279172874240 9223372036854775807 -9223372036854775808 129408 2147483647 -2147483648
LINES
for p in export_int export_rune; do
 val='1 << 180'; [[ $p == export_int ]] || val="-('A' << 32)"
 printf 'package main\nimport "fmt"\nconst Wide = %s\nfunc main(){fmt.Println(Wide >> 32 >> 148)}\n' "$val" >"$s/$p/main.go"
done
for p in "${invalid[@]}"; do
 case "$p" in
  default_int) expr='const wide=1<<63; var value = wide';;
  default_rune) expr="const wide='A'<<32; var value = wide";;
  signed_low) expr='const wide=-(1<<63)-1; var value = int64(wide)';;
  unsigned_negative) expr='const wide=-(1<<180); var value = uint64(wide)';;
  unsigned_high) expr='const wide=1<<64; var value uint64 = wide';;
  typed_declaration) expr='const wide int64=1<<63; var value = wide';;
 esac
 printf 'package main\n%s\nfunc main(){_ = value}\n' "$expr" >"$s/$p/main.go"
done
for p in "${valid[@]}"; do
 (cd "$s"; go build -p 1 -buildvcs=false -o "$w/go-$p" "./$p")
 "$w/go-$p" >"$w/go-$p.out"
done
cmp "$w/expected" "$w/go-ok.out"
printf '1\n' | cmp - "$w/go-export_int.out"
printf '%s\n' '-1' | cmp - "$w/go-export_rune.out"
for p in "${invalid[@]}"; do
 if (cd "$s"; go build -p 1 -buildvcs=false -o "$w/go-$p" "./$p") >"$w/go-$p.log" 2>&1; then exit 1; fi
 grep -Fq 'overflows' "$w/go-$p.log"
done
translate(){
 "$1" translate --source "$s" --package "./$2" --tests omit --postprocess none --out "$3"
}
for p in export_int export_rune "${invalid[@]}"; do
 if translate "$compiler" "$p" "$w/rust-$p" >"$w/rust-$p.log" 2>&1; then exit 1; else test "$?" = 2; fi
 test ! -e "$w/rust-$p"
done
for p in export_int export_rune; do
 grep -Fq 'exported untyped integer constant exceeds its Go default width; no Rust scalar export' "$w/rust-$p.log"
done
for p in "${invalid[@]}"; do grep -Fq 'overflows' "$w/rust-$p.log"; done
translate "$compiler" ok "$w/native"
translate "$compiler" ok "$w/repeat"
diff -rq "$w/native" "$w/repeat"
if [[ -n ${WIDE_CONSTANT_BASELINE:-} ]]; then
 translate "$WIDE_CONSTANT_BASELINE" ok "$w/baseline"
 grep -Eq 'const .*g_mask: i64.*9259542123273814144i64' "$w/baseline/src/ported/values/decl.rs"
 grep -Eq 'const .*g_wideRune: i32.*279172874240i32' "$w/baseline/src/ported/values/decl.rs"
fi
translate "$compiler" values "$w/export-library"
mkdir -p "$w/export-library/examples"
python3 -I - "$w/native" "$w/export-library" <<'PY'
import json,re,sys
from pathlib import Path
root=Path(sys.argv[1]); m=json.loads((root/'go2rust-manifest.json').read_text())
assert set((f['go'],f['rust']) for f in m['files']) == {
    (s+'.go','src/ported/'+s+'.rs') for s in ('ok/main','values/decl','values/use')}
decl=(root/'src/ported/values/decl.rs').read_text()
assert 'g_TypedMax: u64' in decl and 'g_TypedRune: i64' in decl
assert 'g_DefaultMax: i64' in decl and 'g_DefaultRune: i32' in decl
used=(root/'src/ported/values/use.rs').read_text()
assert '9259542123273814144u64' in used and '-9223372036854775808i64' in used
assert '279172874240i64' in used
matches=[]
for f in (root/'src/groups').glob('*/mod.rs'):
    text=f.read_text()
    if 'ported/values/decl.rs' in text: matches.append(f)
assert len(matches)==1
assert not re.search(r'\bconst [^;]*g_(mask|high|low|enormous|enorminus|unusedHigh|unusedLow|wideRune|minusRune|unusedRune):',decl)
assert not re.search(r'\bg_(mask|high|low|enormous|enorminus|unusedHigh|unusedLow|wideRune|minusRune|unusedRune)\b',matches[0].read_text())
pkg=matches[0].parent.name
(Path(sys.argv[2])/'examples/exports.rs').write_text(f'''use go2rust_output::{pkg} as v;
fn main() {{
 let a: u64 = v::g_TypedMax;
 let b: i64 = v::g_TypedRune;
 let c: i32 = v::g_DefaultRune;
 let d: i64 = v::g_DefaultMax;
 let e: i64 = v::g_DefaultMin;
 let f: i32 = v::g_RuneEdge;
 let g: i32 = v::g_RuneFloor;
 println!("{{a}} {{b}} {{c}} {{d}} {{e}} {{f}} {{g}}");
}}
''')
PY
printf '18446744073709551615 279172874240 129408 9223372036854775807 -9223372036854775808 2147483647 -2147483648\n' >"$w/exports.expected"
rm -rf -- "$s"
mkdir -p "$w/tools" "$w/home/tmp"
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
if PATH="$w/tools" command -v go; then exit 1; fi
native(){
 (cd "$1"; shift; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" \
 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings cargo "$@")
}
if [[ -d "$w/baseline" ]]; then
 if native "$w/baseline" check --offline --locked --quiet >"$w/rust-baseline.log" 2>&1; then exit 1; fi
 grep -Eq 'literal out of range for `i64`|integer literal is too large' "$w/rust-baseline.log"
fi
for profile in debug release; do
 flags=(); [[ $profile != release ]] || flags+=(--release)
 native "$w/native" run --offline --locked --quiet "${flags[@]}" >"$w/rust-$profile.out"
 cmp "$w/go-ok.out" "$w/rust-$profile.out"
 native "$w/export-library" run --example exports --offline --locked --quiet "${flags[@]}" >"$w/exports-$profile.out"
 cmp "$w/exports.expected" "$w/exports-$profile.out"
done
if [[ -n ${WIDE_CONSTANT_REPLAY_OUT:-} ]]; then
 mkdir -- "$WIDE_CONSTANT_REPLAY_OUT"
 cp -- "$w"/{go-*.out,go-*.log,rust-*.out,rust-*.log,exports-*.out} "$WIDE_CONSTANT_REPLAY_OUT"
fi
sha256sum "$w/go-ok.out" "$w/exports.expected"
echo 'PASS: wide private Go constants keep their checked use-site values, explicit exports preserve the Rust ABI, and eight overflow/export controls refuse atomically'
