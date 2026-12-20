#!/usr/bin/env bash
set -euo pipefail
[[ $# == 4 ]] || { echo "usage: $0 BASELINE CANDIDATE PINNED_CAMELCASE_SOURCE FRESH_OUTPUT" >&2; exit 2; }
baseline=$(realpath -e "$1"); compiler=$(realpath -e "$2"); source=$(realpath -e "$3")
mkdir "$4"; out=$(realpath "$4")
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w"/{home,tmp,only-rust,probe/cmd/oracle}
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local GOTELEMETRY=off
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR RUSTFLAGS RUSTC_WRAPPER CARGO_ENCODED_RUSTFLAGS
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
[[ $(rustc --version | awk '{print $2}') == 1.93.1 ]]
python3 -I -B - "$source" <<'PY'
from hashlib import sha1
from pathlib import Path
import sys
source=Path(sys.argv[1])
for path,sha in [
 ("camelcase.go","02160c9a435d47c0f524b458162034409bb72665"),
 ("camelcase_test.go","79d3f3a2e5ebe8ba34d43ba9ecfe7b8fc677ba99"),
 ("go.mod","a900aa642e6e6581556e80a8daf1b4aa752c8111"),
 ("LICENSE.md","aa4a536caf08046b26f202da87aa88d11d317022")]:
    raw=(source/path).read_bytes()
    assert sha1(f"blob {len(raw)}\0".encode()+raw).hexdigest()==sha,path
PY
(cd "$source"; go test -p 1 -v -count=1 .) >"$out/original-go.log" 2>&1
grep -F -- '--- PASS: ExampleSplit' "$out/original-go.log"
args=(--source "$source" --package . --tests unit-examples --stdlib-calls --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none)
rc=0
"$baseline" translate "${args[@]}" --out "$w/baseline" >"$out/baseline.log" 2>&1 || rc=$?
[[ $rc == 2 && ! -e "$w/baseline" ]]
grep -F 'camelcase.go","line":59' "$out/baseline.log"
rc=0
"$compiler" translate --source "$source" --package . --tests unit-examples --stdlib-calls --postprocess none --out "$w/stock" >"$out/stock.log" 2>&1 || rc=$?
[[ $rc == 2 && ! -e "$w/stock" ]]

for d in "$out/native" "$w/repeat"; do "$compiler" translate "${args[@]}" --out "$d"; done
diff -rq "$out/native" "$w/repeat"
python3 -I -B - "$source" "$out/native" <<'PY'
from hashlib import sha256
import json
from pathlib import Path
import sys
source,native=map(Path,sys.argv[1:])
roles={"camelcase.go":"production","camelcase_test.go":"test"}
files={r["go"]:r for r in json.loads((native/"go2rust-manifest.json").read_bytes())["files"]}
assert set(files)==set(roles)
for p,m in files.items():
    assert m["role"]==roles[p] and (native/m["rust"]).is_file()
    assert m["sha256"]==sha256((source/p).read_bytes()).hexdigest()
roots=json.loads((native/"go2rust-test-selection.json").read_bytes())["roots"]
assert [(r["name"],r["selected"]) for r in roots]==[("ExampleSplit",True)]
data=json.loads((native/"go2rust-unicode-rune.json").read_bytes())
assert data["go_unicode_version"]=="15.0.0"
assert {r["operation"]:r["ranges"] for r in data["generated_tables"]}=={"unicode.IsLower":163,"unicode.IsUpper":149,"unicode.IsDigit":64}
PY
[[ ! -e "$out/native/target" ]]
sys="$(rustc --print sysroot)/bin"
for t in cargo rustc rustdoc; do ln -s "$sys/$t" "$w/only-rust/$t"; done
for t in gcc cc ld as ar; do ln -s "$(realpath -e "$(command -v "$t")")" "$w/only-rust/$t"; done
! PATH="$w/only-rust" command -v go
native() {
    local target=$1; shift
    env -i PATH="$w/only-rust" HOME="$w/home" TMPDIR="$w/tmp" CARGO_HOME="$w/home/.cargo" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings CARGO_TARGET_DIR="$target" "$w/only-rust/cargo" "$@"
}
for mode in debug release; do
    opts=(); if [[ $mode == release ]]; then opts+=(--release); fi
    native "$w/target-original" test --offline --locked --manifest-path "$out/native/Cargo.toml" --lib "${opts[@]}" >"$out/original-rust-$mode.log" 2>&1
    grep -F '1 passed; 0 failed; 0 ignored' "$out/original-rust-$mode.log"
    grep -F 'g_ExampleSplit ... ok' "$out/original-rust-$mode.log"
done
printf 'module example.invalid/classify\n\ngo 1.26.3\n' >"$w/probe/go.mod"
cat >"$w/probe/probe.go" <<'GO'
package classify
import "unicode"
func Class(r rune) uint8 {
 var bits uint8
 if unicode.IsLower(r) {bits += 1}
 if unicode.IsUpper(r) {bits += 2}
 if unicode.IsDigit(r) {bits += 4}
 return bits
}
func RuneRows() bool {
 first:=[]rune{'a','b'}
 var rows [][]rune
 rows=append(rows,first)
 alias:=rows[0]
 alias[0]='x'
 rows=append(rows,[]rune{'q'})
 return first[0]=='x' && rows[0][0]=='x' && rows[1][0]=='q'
}
GO
cat >"$w/probe/probe_test.go" <<'GO'
package classify
import "fmt"
func Example() {
 var nilWords []string
 emptyWords := []string{}
 rawWords := []string{"\xff", "\x00", "\t", "café"}
 fmt.Printf("%#v %#v %#v %v\n", nilWords, emptyWords, rawWords, RuneRows())
 // Output:
 // []string(nil) []string{} []string{"\xff", "\x00", "\t", "café"} true
}
GO
cat >"$w/probe/cmd/oracle/main.go" <<'GO'
package main
import (
 "os"
 "example.invalid/classify"
)
func main() {
 tape:=make([]byte, 0, 0x110010)
 for r:=rune(-2);r<=0x110002;r++ {tape=append(tape,classify.Class(r))}
 tape=append(tape,classify.Class(-2147483648),classify.Class(2147483647))
 _,err:=os.Stdout.Write(tape)
 if err!=nil {panic(err)}
}
GO
(cd "$w/probe"; go test -p 1 -v -count=1 .) >"$out/edge-go.log"
grep -F -- '--- PASS: Example' "$out/edge-go.log"
(cd "$w/probe"; go run -p 1 ./cmd/oracle) >"$out/categories-go.bin"
"$compiler" translate --source "$w/probe" --package . --tests unit-examples --stdlib-calls --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$w/categories"
mkdir "$w/categories/examples"
pkg=$(printf '%s' 'example.invalid/classify' | sha256sum | cut -c1-16)
cat >"$w/categories/examples/tape.rs" <<EOF_RS
use go2rust_output::p_$pkg::g_Class;
use std::io::Write;
fn main() {
    let mut tape: Vec<u8> = (-2..=0x110002).map(g_Class).collect();
    tape.extend([g_Class(i32::MIN), g_Class(i32::MAX)]);
    std::io::stdout().lock().write_all(&tape).unwrap();
}
EOF_RS
for mode in debug release; do
    opts=(); if [[ $mode == release ]]; then opts+=(--release); fi
    native "$w/target-categories" test --offline --locked --manifest-path "$w/categories/Cargo.toml" --lib "${opts[@]}" >"$out/edge-rust-$mode.log" 2>&1
    grep -F '1 passed; 0 failed' "$out/edge-rust-$mode.log"
    native "$w/target-categories" run --quiet --offline --locked --manifest-path "$w/categories/Cargo.toml" --example tape "${opts[@]}" >"$out/categories-rust-$mode.bin"
    cmp "$out/categories-go.bin" "$out/categories-rust-$mode.bin"
done
echo 'PASS: whole original CamelCase Example, exact Unicode categories for every code point and signed edges, and nil/empty/raw Go sharp-slice capture'

