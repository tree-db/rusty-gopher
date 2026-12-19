#!/usr/bin/env bash
# Usage: ./verify-empty-map-values.sh /path/to/go2rust [baseline-go2rust]
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd -P)
compiler=$(realpath -e -- "$1")
baseline=${2:-}
if [[ -n "$baseline" ]]; then baseline=$(realpath -e -- "$baseline"); fi
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
mkdir "$w"/{home,tmp,tools,rust-home,rust-cargo}
export HOME="$w/home" XDG_CONFIG_HOME="$w/home/config" TMPDIR="$w/tmp"
export GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1
export CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
test "$(go env GOVERSION)" = go1.26.3
test "$(rustc --version | awk '{print $2}')" = 1.93.1
go telemetry off

sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
if PATH="$w/tools" command -v go >/dev/null; then
 echo 'Go unexpectedly on Rust tool PATH' >&2
 exit 1
fi
native() {
 local crate="$1"; shift
 (cd "$crate"; env -i PATH="$w/tools" HOME="$w/rust-home" TMPDIR="$w/tmp" CARGO_HOME="$w/rust-cargo" \
   CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@")
}
translate() {
 local binary="$1" src="$2" out="$3"
 "$binary" translate --source "$src" --package . --tests omit --postprocess none --out "$out"
}
refuse() {
 local binary="$1" src="$2" out="$3" diag="$4" status=0
 translate "$binary" "$src" "$out" >"$w/refused.log" 2>&1 || status=$?
 test "$status" = 2
 test ! -e "$out"
 test ! -L "$out"
 grep -Fq "$diag" "$w/refused.log"
}
cp -R -- "$d/fixtures/empty-map-values" "$w/source"
src="$w/source"
(cd "$src"; sha256sum go.mod main.go) >"$w/source.before"
(cd "$src"; go run -p 1 -buildvcs=false .) >"$w/go.out"
python3 -E - "$w/go.out" <<'PY'
from pathlib import Path
import sys
actual=Path(sys.argv[1]).read_text().splitlines()
expected=[
 'nil true true false false false false true 0 1',
 'independence 123 1 true false false true 2 1',
 'alias key true true false',
 'clear false 0 1',
 'keys true true true false true true true 2',
 'record false true true false false 2 1',
]
high=(1<<64)-1
for i in range(257):
 k=high if i==256 else (i*0x9e3779b97f4a7c15)&high
 s={0,high}
 before='true' if k in s else 'false'
 s.add(k)
 expected.append(f'{i} {k} {len(s)} {len(s)-1} {before} true false')
assert actual==expected
PY
if [[ -n "$baseline" ]]; then
 refuse "$baseline" "$src" "$w/old" 'non-scalar or named type: struct{}'
 echo 'Pre-fix compiler refuses the Go-valid set shape atomically.'
fi
translate "$compiler" "$src" "$w/rust"
translate "$compiler" "$src" "$w/repeat"
diff -rq "$w/rust" "$w/repeat"
python3 -E - "$src" "$w/rust" <<'PY'
import hashlib,json,pathlib,sys
g,r=map(pathlib.Path,sys.argv[1:])
m=json.loads((r/'go2rust-manifest.json').read_text())
assert m['files']==[{'go':'main.go','rust':'src/ported/main.rs','package':'example.invalid/empty-map-values','role':'production','sha256':hashlib.sha256((g/'main.go').read_bytes()).hexdigest()}]
assert (r/'src/ported/main.rs').is_file()
assert '.clone_shallow()' in (r/'src/ported/main.rs').read_text()
assert 'pub struct Anon_' in (r/'src/go_records.rs').read_text()
PY
(cd "$src"; sha256sum go.mod main.go) >"$w/source.after"
cmp "$w/source.before" "$w/source.after"
rm -rf -- "$src"
for profile in debug release; do
 flags=(); [[ "$profile" == debug ]] || flags+=(--release)
 native "$w/rust" build --offline --locked --quiet "${flags[@]}"
 env -i PATH=/nonexistent "$w/rust/target/$profile/go2rust-output" >"$w/$profile.out"
 cmp "$w/go.out" "$w/$profile.out"
done

# The observed independence must fail if Clone merely aliases the map.
cp -- "$w/rust/src/go_map.rs" "$w/map-clean.rs"
python3 -E - "$w/rust/src/go_map.rs" <<'MUTANT'
from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()
old='Self(self.0.as_ref().map(|m| Rc::new(RefCell::new(m.borrow().clone()))))'
assert s.count(old)==1
p.write_text(s.replace(old,'self.clone()'))
MUTANT
native "$w/rust" build --offline --locked --quiet
env -i PATH=/nonexistent "$w/rust/target/debug/go2rust-output" >"$w/clone-mutant.out"
if cmp -s "$w/go.out" "$w/clone-mutant.out"; then
 echo 'Aliasing Clone mutant survived the independent observation' >&2
 exit 1
fi
grep -Fxq 'record true true false false true 2 2' "$w/clone-mutant.out"
mv -- "$w/map-clean.rs" "$w/rust/src/go_map.rs"

new_case() {
 mkdir "$w/$1"
 cp -- "$d/fixtures/empty-map-values/go.mod" "$w/$1/go.mod"
 cat >"$w/$1/main.go"
}
new_case nil-store <<'GO'
package main
import "fmt"
func host() map[uint64]struct{} { fmt.Println("host"); return nil }
func key() uint64 { fmt.Println("key"); return 1 }
func value() struct{} { fmt.Println("value"); return struct{}{} }
func main() { host()[key()] = value() }
GO
if (cd "$w/nil-store"; go run -p 1 -buildvcs=false .) >"$w/go-nil.out" 2>"$w/go-nil.err"; then exit 1; fi
printf 'host\nkey\nvalue\n' | cmp - "$w/go-nil.out"
grep -Fq 'assignment to entry in nil map' "$w/go-nil.err"
translate "$compiler" "$w/nil-store" "$w/nil-rust"
for profile in debug release; do
 flags=(); [[ "$profile" == debug ]] || flags+=(--release)
 native "$w/nil-rust" build --offline --locked --quiet "${flags[@]}"
 if env -i PATH=/nonexistent "$w/nil-rust/target/$profile/go2rust-output" >"$w/$profile-nil.out" 2>"$w/$profile-nil.err"; then exit 1; fi
 cmp "$w/go-nil.out" "$w/$profile-nil.out"
 grep -Fq 'assignment to entry in nil map' "$w/$profile-nil.err"
done

new_case store-order <<'GO'
package main
import "fmt"
func value() struct{} { fmt.Println("before divide"); return struct{}{} }
func store(d uint64, s map[uint64]struct{}) { s[10/d] = value() }
func main() { var d uint64; store(d,make(map[uint64]struct{})) }
GO
new_case helper-order <<'GO'
package main
import "fmt"
func touch(s map[uint64]struct{}) uint64 { fmt.Println("before divide"); s[1]=struct{}{}; return 2 }
func result(d uint64,s map[uint64]struct{}) uint64 { return 10/d+touch(s) }
func main() { var d uint64; result(d,make(map[uint64]struct{})) }
GO
for label in store-order helper-order; do
 if (cd "$w/$label"; go run -p 1 -buildvcs=false .) >"$w/$label.go.out" 2>"$w/$label.go.err"; then exit 1; fi
 printf 'before divide\n' | cmp - "$w/$label.go.out"
 grep -Fq 'integer divide by zero' "$w/$label.go.err"
 refuse "$compiler" "$w/$label" "$w/$label-rs" 'empty-struct map graph mixes calls with potentially trapping operands'
done
reject_valid() {
 local label="$1" diag="$2"
 new_case "$label"
 (cd "$w/$label"; go test -p 1 -buildvcs=false .) >/dev/null
 refuse "$compiler" "$w/$label" "$w/$label-rs" "$diag"
}
reject_valid nonempty 'non-scalar or named type' <<'GO'
package p
func use(m map[uint64]struct{ n uint64 }) int { return len(m) }
GO
reject_valid named 'non-scalar or named type' <<'GO'
package p
type marker struct{}
func use(m map[uint64]marker) int { return len(m) }
GO
reject_valid named-value 'mixed named and anonymous record types are not lowered' <<'GO'
package p
type marker struct{}
func use(m map[uint64]struct{}) { m[1]=marker{} }
GO
reject_valid record-key 'non-scalar or named type' <<'GO'
package p
func use(m map[struct{}]uint64) int { return len(m) }
GO
reject_valid nested 'non-scalar or named type' <<'GO'
package p
func use(m map[uint64]map[uint64]struct{}) int { return len(m) }
GO
reject_valid dynamic-key 'empty-struct map literals require constant keys and empty struct literals' <<'GO'
package p
func use(k uint64) map[uint64]struct{} { return map[uint64]struct{}{k:{}} }
GO
reject_valid dynamic-value 'empty-struct map literals require constant keys and empty struct literals' <<'GO'
package p
func value() struct{} { return struct{}{} }
func use() map[uint64]struct{} { return map[uint64]struct{}{0:value()} }
GO
reject_valid float-key 'binary64 map keys are not lowered' <<'GO'
package p
func use(m map[float64]struct{}) int { return len(m) }
GO
echo 'PASS: 263 exact Go/independent/Rust rows per Go-free profile; nil write phase, alias and clone independence, a detected aliasing Clone mutant, and exact scope/order refusals.'
