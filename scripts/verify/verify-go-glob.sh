#!/usr/bin/env bash
set -euo pipefail
d=$(cd -- "$(dirname -- "$0")/../.."; pwd -P)
o="$d/oracle/go-glob"
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
export GOENV=off GOWORK=off GOFLAGS= GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 CGO_ENABLED=0
unset GODEBUG GOEXPERIMENT GOCOMPILEDEBUG
[[ $(go env GOVERSION GOOS GOARCH | paste -sd /) == go1.26.3/linux/amd64 ]]
[[ $(rustc --version | cut -d' ' -f2) == 1.93.1 ]]
c=${1:-"$w/go2rust"}
if [[ -z ${1:-} ]]; then (cd "$d"; go build -p 1 -buildvcs=false -o "$c" .); fi
c=$(realpath -e "$c")
mkdir -p "$w/src/glob" "$w/src/parts" "$w/src/reference"
cp -R "$d/upstream/go-glob-51a8f68/." "$w/src/glob/"
(cd "$w/src/glob"; sha256sum -c "$o/sources.sha256"; go test -p 1 -v -count=1 -buildvcs=false .) > "$w/go.tests"
grep -E '^--- PASS: ' "$w/go.tests"
expected=$(printf '%s\n' TestEmptyPattern TestEmptySubject TestGlob TestPatternWithoutGlobs)
[[ $(sed -nE 's/^--- PASS: ([^ ]+).*/\1/p' "$w/go.tests" | sort) == "$expected" ]]
for trial in glob repeat; do
 "$c" translate --source "$w/src/glob" --package . --tests unit-examples --postprocess none --out "$w/$trial"
done
diff -ru -- "$w/glob" "$w/repeat"
diff -ru -- "$d/generated/go-glob" "$w/glob"
python3 -I - "$w/glob" <<'PY'
from pathlib import Path
import json,sys
r=Path(sys.argv[1]); d=json.loads((r/"go2rust-test-selection.json").read_text())
roots={i["name"]:(i["kind"],i["selected"]) for i in d["roots"]}
expected={name:("unit",True) for name in ("TestEmptyPattern","TestEmptySubject","TestGlob","TestPatternWithoutGlobs")}
expected["BenchmarkGlob"]=("benchmark",False)
if len(d["roots"])!=5 or roots!=expected: raise SystemExit("unexpected root inventory")
m=json.loads((r/"go2rust-manifest.json").read_text())
if len(m["files"])!=2 or {(f["go"],f["rust"]) for f in m["files"]}!={("glob.go","src/ported/glob.rs"),("glob_test.go","src/ported/glob_test.rs")}:
    raise SystemExit("missing file-for-file counterparts")
for f in m["files"]:
    if not (r/f["rust"]).stat().st_size: raise SystemExit("empty Rust source")
parts=json.loads((r/"go2rust-stdlib-adapters.json").read_text())["provided"]
if "strings.Split" not in parts or "strings.HasSuffix" not in parts: raise SystemExit("missing adapter ledger")
PY
cp "$o/parts.go.in" "$w/src/parts/parts.go"
printf 'module replay.invalid/parts\ngo 1.26\n' > "$w/src/parts/go.mod"
"$c" translate --source "$w/src/parts" --package . --tests omit --postprocess none --out "$w/parts"
cp "$o/driver.go.in" "$w/src/reference/main.go"
cat > "$w/src/reference/go.mod" <<'GO'
module replay.invalid/glob-reference

go 1.26

require (
 github.com/ryanuber/go-glob v0.0.0
 replay.invalid/parts v0.0.0
)
replace github.com/ryanuber/go-glob => ../glob
replace replay.invalid/parts => ../parts
GO
python3 -I "$o/cases.py" > "$w/inputs"
[[ $(wc -l < "$w/inputs") -eq 28449 ]]
(cd "$w/src/reference"; go run -p 1 -buildvcs=false . < "$w/inputs") > "$w/go.rows"
[[ $(wc -l < "$w/go.rows") -eq 28449 ]]
printf '%s  %s\n' 15fcf7d019d571d8305ade562b299f40a853e5c5309dbd15638b2e1f6239aee7 "$w/go.rows" | sha256sum -c
rm -rf -- "$w/src"
mkdir -p "$w/glob/src/bin" "$w/parts/src/bin" "$w/tools" "$w/home"
cat "$o/driver.rs" "$o/glob.rs.in" > "$w/glob/src/bin/compare.rs"
cat "$o/driver.rs" "$o/parts.rs.in" > "$w/parts/src/bin/compare.rs"
group=$(find "$w/parts/src/groups" -mindepth 1 -maxdepth 1 -type d -printf '%f\n')
[[ "$group" =~ ^p_[a-f0-9]{16}$ ]]
sed -i "s/PART_GROUP/$group/" "$w/parts/src/bin/compare.rs"
sys=$(rustc --print sysroot)/bin
for f in cargo rustc rustdoc; do ln -s "$sys/$f" "$w/tools/$f"; done
for f in cc gcc ar as ld; do ln -s "$(command -v "$f")" "$w/tools/$f"; done
if PATH="$w/tools" command -v go >/dev/null; then echo "unexpected Go tool" >&2; exit 1; fi
native() {
 local crate=$1; shift
 env -i PATH="$w/tools" HOME="$w/home" CARGO_HOME="$w/home" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings \
  "$w/tools/cargo" "$@" --manifest-path "$w/$crate/Cargo.toml"
}
for mode in debug release; do
 opts=(); [[ "$mode" == debug ]] || opts=(--release)
 native glob test --no-fail-fast --lib --offline --locked "${opts[@]}" > "$w/$mode.tests"
 grep -F 'test result: ok. 4 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out' "$w/$mode.tests"
 [[ $(sed -nE 's/^test .*::g_(Test[A-Za-z]+) \.\.\. ok$/\1/p' "$w/$mode.tests" | sort) == "$expected" ]]
 native glob run --quiet --offline --locked "${opts[@]}" < "$w/inputs" > "$w/$mode.rows"
 native parts run --quiet --offline --locked "${opts[@]}" < "$w/inputs" >> "$w/$mode.rows"
 cmp -- "$w/go.rows" "$w/$mode.rows"
done
mkdir "$w/mutant"
cp -R "$w/parts/"{Cargo.toml,Cargo.lock,src} "$w/mutant/"
grep -Fxq '    s.bytes().ends_with(suffix.bytes())' "$w/mutant/src/go_std.rs"
sed -i 's/s.bytes().ends_with(suffix.bytes())/s.bytes().starts_with(suffix.bytes())/' "$w/mutant/src/go_std.rs"
native mutant run --quiet --offline --locked < "$w/inputs" > "$w/mutant.rows"
tail -4113 "$w/go.rows" > "$w/parts.expected"
rc=0; cmp -s -- "$w/parts.expected" "$w/mutant.rows" || rc=$?
[[ $rc == 1 ]]
mkdir "$w/folded"
cp "$o/folded.go.in" "$w/folded/f.go"
printf 'module replay.invalid/folded-partition\ngo 1.26\n' > "$w/folded/go.mod"
(cd "$w/folded"; go test -p 1 -buildvcs=false .)
"$c" translate --source "$w/folded" --package . --tests omit --postprocess none --out "$w/folded-rust"
[[ ! -e "$w/folded-rust/go2rust-stdlib-adapters.json" ]]
if grep -rq -e strings_split -e strings_has_suffix -- "$w/folded-rust/src"; then
 echo 'folded dead closure incorrectly emitted an adapter' >&2
 exit 1
fi

mkdir "$w/refusals"
printf 'module replay.invalid/glob-refusals\ngo 1.26\n' > "$w/refusals/go.mod"
refuse() {
 local name=$1 match=$2 rc=0
 mkdir "$w/refusals/$name"; cat > "$w/refusals/$name/f.go"
 if [[ "$name" = deadsuffix || "$name" = deadsplit ]]; then
  printf 'package %s\n' "$name" > "$w/refusals/$name/f_test.go"
  cat >> "$w/refusals/$name/f_test.go" <<'GO'
import "testing"
func TestObserver(t *testing.T) {
    v := []int{7}
    defer func() {
        if got:=recover(); got==nil || v[0]!=9 {t.Fatalf("expected divide panic after write 9; got %v, write %d",got,v[0])}
    }()
    Observe(0,v)
}
GO
 fi
 (cd "$w/refusals"; go test -p 1 -buildvcs=false "./$name")
 "$c" translate --source "$w/refusals" --package "./$name" --tests omit --postprocess none --out "$w/out-$name" > "$w/$name.err" 2>&1 || rc=$?
 [[ $rc == 2 && ! -e "$w/out-$name" && ! -L "$w/out-$name" ]]
 grep -F -- "$match" "$w/$name.err"
}
refuse functionvalue 'nonlocal selector or field/method' <<'GO'
package functionvalue
import "strings"
func Observe(s string) []string { f:=strings.Split; return f(s, "x") }
GO
refuse operandorder 'separate a map, pointer or slice read from sibling calls' <<'GO'
package operandorder
import "strings"
func Mark(b []byte) string { b[0]=7; return "x" }
func Observe(a []string,b []byte) []string { return strings.Split(a[0],Mark(b)) }
GO
refuse ordergraph 'binary operands mix calls with potentially trapping operands' <<'GO'
package ordergraph
import "strings"
func Split(s,sep string) []string {return strings.Split(s,sep)}
func Mark(b []byte) int { b[0]=7; return 0 }
func Observe(d int,b []byte) int { return 10/d + Mark(b) }
GO
refuse deadsuffix 'binary operands mix calls with potentially trapping operands' <<'GO'
package deadsuffix
import "strings"
func Dead(a,b string) bool { return false && strings.HasSuffix(a,b) }
func Mark(v []int) int { v[0]=9; return 3 }
func Observe(d int,v []int) int { return 10/d + Mark(v) }
GO
refuse deadsplit 'binary operands mix calls with potentially trapping operands' <<'GO'
package deadsplit
import "strings"
func Dead(a,b string) bool { return true || len(strings.Split(a,b))==0 }
func Mark(v []int) int { v[0]=9; return 3 }
func Observe(d int,v []int) int { return 10/d + Mark(v) }
GO
refuse hiddenbytecap 'dynamic string-to-byte conversion may expose unmodeled slice capacity' <<'GO'
package hiddenbytecap
import "strings"
func Suffix(s,sep string) bool {return strings.HasSuffix(s,sep)}
func Fill(b []byte){b[0]=7}
func Observe(s string) byte {b:=[]byte(s); Fill(b); return b[:4][3]+b[0]}
GO
echo "PASS: four untouched Go and Go-free native units per profile; 28,449 byte-exact observations per profile; benchmark excluded; suffix mutant, folded-constant admission, and six atomic refusals."
