#!/usr/bin/env bash
set -euo pipefail
d=$(cd -- "$(dirname -- "$0")/../.."; pwd -P)
o="$d/oracle/stock-platform"
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
export GOENV=off GOWORK=off GOFLAGS= GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 CGO_ENABLED=0
unset GOEXPERIMENT GODEBUG
[[ $(go env GOVERSION GOOS GOARCH | paste -sd /) == go1.26.3/linux/amd64 ]]
[[ $(rustc --version | cut -d' ' -f2) == 1.93.1 ]]
g=$(go env GOROOT)
(cd "$g/src/internal/platform"; sha256sum -c "$o/sources.sha256")
(cd "$d/upstream/go-stock-platform/internal/platform"; sha256sum -c "$o/sources.sha256")
selected=$(go list -f '{{join .GoFiles ","}}|{{join .XTestGoFiles ","}}|{{len .TestGoFiles}}' internal/platform)
[[ "$selected" = 'supported.go,zosarch.go|zosarch_test.go|0' ]]
go test -p 1 -buildvcs=false -v -count=1 internal/platform > "$w/platform.go.test"
grep -F -- '--- PASS: TestGenerated ' "$w/platform.go.test"
c=${1:-"$w/go2rust"}
if [[ -z ${1:-} ]]; then (cd "$d"; go build -buildvcs=false -o "$c" .); fi
c=$(realpath -e "$c")
for n in native repeat; do
 "$c" translate --source "$g/src" --stock-stdlib --package ./internal/platform --tests omit --postprocess none --out "$w/$n"
done
diff -ru "$w/native" "$w/repeat"
diff -ru "$d/generated/stock-platform" "$w/native"
python3 -I - "$w/native" "$g/src" <<'PY'
from pathlib import Path
import json,hashlib,sys
r,g=map(Path,sys.argv[1:])
d=json.loads((r/'go2rust-manifest.json').read_text())
p='internal/platform/'
expected={p+'supported.go',p+'zosarch.go'}
if len(d['files'])!=2 or {x['go'] for x in d['files']}!=expected or d['not_selected']!=[p+'zosarch_test.go']:
    raise SystemExit('unexpected production files or test selection')
for f in d['files']:
    if f['package']!='internal/platform' or f['role']!='production' or f['sha256']!=hashlib.sha256((g/f['go']).read_bytes()).hexdigest():
        raise SystemExit('wrong package, role or original source hash')
    if f['rust']!='src/ported/'+str(Path(f['go']).with_suffix('.rs')) or not (r/f['rust']).stat().st_size:
        raise SystemExit('missing actual generated Rust counterpart')
if list(r.rglob('*.go')):
    raise SystemExit('unexpected Go file in generated crate')
PY

mkdir -p "$w/source/platform" "$w/native/src/bin" "$w/tools" "$w/home"
cp "$g/src/internal/platform/"{supported.go,zosarch.go} "$w/source/platform/"
cp "$o/observer.go.in" "$w/source/main.go"
printf 'module replay.invalid/platform\ngo 1.26\n' > "$w/source/go.mod"
cp "$o/observer.rs" "$w/native/src/bin/observer.rs"
(cd "$w/source"; go run -buildvcs=false .) > "$w/platform.go"
test "$(wc -l < "$w/platform.go")" = 492
grep -qx 'list:50' "$w/platform.go"
grep -qx 'cases:440' "$w/platform.go"
printf '%s  %s\n' '048e9c571ce38ce1e6906643d86e85c21bfb8471063983d4ba0dd8829930aeb3' "$w/platform.go" | sha256sum -c
rm -rf -- "$w/source"
r=$(rustc --print sysroot)/bin
for ctool in cargo rustc rustdoc; do ln -s "$r/$ctool" "$w/tools/$ctool"; done
for ctool in cc gcc ar as ld; do ln -s "$(command -v "$ctool")" "$w/tools/$ctool"; done
if PATH="$w/tools" command -v go >/dev/null; then echo 'Go leaked into Rust tool PATH' >&2; exit 1; fi
native() {
 local crate=$1; shift
 env -i PATH="$w/tools" HOME="$w/home" CARGO_HOME="$w/home" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings \
   "$w/tools/cargo" "$@" --manifest-path "$w/$crate/Cargo.toml"
}
for mode in debug release; do
 opts=(); [[ "$mode" = debug ]] || opts=(--release)
 native native run --quiet --offline --locked "${opts[@]}" > "$w/platform.$mode"
 cmp "$w/platform.go" "$w/platform.$mode"
done

# Change only the membership predicate of the first lookup. This still
# compiles, and the whole untouched package's behavioral observer sees it.
cp -a "$w/native" "$w/mutant"
rm -rf -- "$w/mutant/target"
python3 -I - "$w/mutant/src/ported/internal/platform/supported.rs" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
pattern='find(|(key, _)| key == &_g_map_key)'
if pattern not in s: raise SystemExit('mutation site missing')
p.write_text(s.replace(pattern,'find(|(key, _)| key != &_g_map_key)',1))
PY
native mutant run --quiet --offline --locked > "$w/platform.mutant"
rc=0
cmp -s "$w/platform.go" "$w/platform.mutant" || rc=$?
[[ $rc == 1 ]]

mkdir "$w/control"
printf 'module replay.invalid/control\ngo 1.26\n' > "$w/control/go.mod"
refuse() {
 local name=$1 wanted=$2 rc=0
 mkdir "$w/control/$name"
 cat > "$w/control/$name/control.go"
 (cd "$w/control"; go test -p 1 -buildvcs=false "./$name")
 "$c" translate --source "$w/control" --package "./$name" --tests omit --postprocess none --out "$w/reject-$name" > "$w/$name.error" 2>&1 || rc=$?
 [[ $rc == 2 && ! -e "$w/reject-$name" && ! -L "$w/reject-$name" ]]
 grep -F -- "$wanted" "$w/$name.error"
}
refuse duplicate 'duplicate static record-map key' <<'GO'
package duplicate
type Key struct{ A string; B int }
type Value struct{ X bool }
var table = map[Key]Value{{B: 0}: {true}, {"", 1-1}: {false}}
func Get() bool { return table[Key{}].X }
GO
refuse dynamic 'static record maps require constant keys and values' <<'GO'
package dynamic
type Key struct{ A string }
type Value struct{ X bool }
func value() bool { return true }
var table = map[Key]Value{{"x"}: {value()}}
func Get() bool { return table[Key{"x"}].X }
GO
refuse mutation 'non-scalar or named type' <<'GO'
package mutation
type Key struct{ A string }
type Value struct{ X bool }
var table = map[Key]Value{{"x"}: {false}}
func Set() { table[Key{"x"}] = Value{true} }
GO
refuse range 'static record map supports only direct key lookup' <<'GO'
package tablewalk
type Key struct{ A string }
type Value struct{ X bool }
var table = map[Key]Value{{"x"}: {true}, {"y"}: {false}}
func Get() string { for key := range table {return key.A}; return "" }
GO
refuse public 'non-scalar or named type' <<'GO'
package public
type Key struct{ A string }
type Value struct{ X bool }
var Table = map[Key]Value{{"x"}: {true}}
func Get() bool { return Table[Key{"x"}].X }
GO
refuse slice 'global table must be used in a read-only operation' <<'GO'
package slice
type Row struct{ X string }
var List=[]Row{{"before"}}
func Set() { List[0] = Row{"after"} }
GO
refuse maporder 'binary operands mix calls with potentially trapping operands' <<'GO'
package maporder
type Key struct{ X int }
type Value struct{ Y string }
var table = map[Key]Value{{1}: {"one"}}
func Mark(b []byte) int { b[0] = 7; return 0 }
func Observe(d int, b []byte) int { return 10/d + Mark(b) }
GO
refuse tableorder 'binary operands mix calls with potentially trapping operands' <<'GO'
package tableorder
type Row struct{ Y string }
var List = []Row{{"one"}}
func Mark(b []byte) int { b[0] = 7; return 0 }
func Observe(d int, b []byte) int { return 10/d + Mark(b) }
GO
refuse bytecap 'dynamic string-to-byte conversion may expose unmodeled slice capacity' <<'GO'
package bytecap
type Key struct{ A string }
type Value struct{ X bool }
var table = map[Key]Value{{"x"}: {true}}
func Fill(b []byte) { b[0] = 1 }
func Get(s string) byte {
    b := []byte(s)
    Fill(b)
    return b[:4][3]+b[0]
}
GO
echo 'PASS: stock platform generator in Go, 492 byte-exact comparisons per Go-free Rust profile, mutated membership caught, 9 exact atomic refusals.'
