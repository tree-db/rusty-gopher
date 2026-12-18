#!/usr/bin/env bash
# Usage: [FIXED_OUTPUT=/path] ./verify-ximage-fixed.sh [compiler] [prior-compiler]
set -euo pipefail
d=$(cd -- "$(dirname -- "$0")" && pwd -P)
sys=$(rustc --print sysroot)/bin
[[ $("$sys/rustc" --version | awk '{print $2}') == 1.93.1 ]]
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w"/{home,tmp,empty,results}
export HOME="$w/home" TMPDIR="$w/tmp" XDG_CONFIG_HOME="$w/home/config"
export GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1
unset GOCOMPILEDEBUG GODEBUG CARGO_TARGET_DIR
[[ $(go version | awk '{print $3,$4}') == 'go1.26.3 linux/amd64' ]]
cmd=${1:-"$w/gopher"}; old=${2:-}
if (( $# == 0 )); then
 (cd "$d"; GOGC=25 GOMEMLIMIT=550MiB go build -p 1 -buildvcs=false -trimpath -gcflags=example.invalid/go2rust=-l -o "$cmd" .)
fi
cmd=$(realpath -e -- "$cmd"); if [[ -n "$old" ]]; then old=$(realpath -e -- "$old"); fi
s="$d/upstream/ximage-fixed-e7e23ba5"; o="$d/oracle/ximage-fixed"; f="$d/fixtures/padded-decimal"

translate() {
 "$1" translate --source "$2" --package "$3" --tests "$4" --postprocess none --out "$5"
}
refuse() {
 local compiler=$1 source=$2 pkg=$3 mode=$4 label=$5 why=$6 rc=0
 local out="$w/refused-$label" log="$w/results/refused-$label.log"
 translate "$compiler" "$source" "$pkg" "$mode" "$out" >"$log" 2>&1 || rc=$?
 if [[ $rc != 2 || -e "$out" || -L "$out" ]] || ! grep -Fq "$why" "$log"; then
  cat "$log" >&2; echo "Expected atomic $label refusal, got $rc" >&2; exit 1
 fi
}
cd_go_build() {
 (cd "$1"; go build -p 1 -buildvcs=false -o "$2" "$3")
}
native() {
 local dir=$1 target=$2 mode=$3
 shift 3
 local flags=()
 if [[ "$mode" == release ]]; then flags=(--release); fi
 (cd "$dir"; env PATH="$sys:/usr/bin:/bin" CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings \
  "$sys/cargo" build -q --offline --locked -j1 --target-dir "$target" "${flags[@]}" "$@")
}
go_free() {
 (cd "$w/empty"; env -i PATH="$w/empty" "$1")
}

(cd "$s"; sha256sum -c SHA256SUMS
 while read -r blob file; do [[ $(git hash-object "$file") == "$blob" ]] || exit 1; done <GIT-BLOBS
 go test -p 1 -count=1 -v ./math/fixed) >"$w/results/original-go.log"
for n in TestInt26_6 TestInt52_12 TestInt26_6Mul TestInt52_12Mul TestInt26_6MulByOneMinusIota \
    TestInt52_12MulByOneMinusIota TestInt26_6MulVsMul TestMuli32 TestMulu32; do
 grep -Fq -- "--- PASS: $n " "$w/results/original-go.log"
done
if [[ -n "$old" ]]; then
 refuse "$old" "$s" ./math/fixed omit old 'unsupported format verb'
 grep -Fq '"path":"math/fixed/fixed.go","line":35,"column":10' "$w/results/refused-old.log"
fi
translate "$cmd" "$s" ./math/fixed omit "$w/native"
translate "$cmd" "$s" ./math/fixed omit "$w/again"
diff -rq -- "$w/native" "$w/again"
diff -rq -- "$w/native" "$d/generated/ximage-fixed"
refuse "$cmd" "$s" ./math/fixed unit-examples original-tests 'unsupported import math/rand'
grep -Fq '"path":"math/fixed/fixed_test.go","line":9,"column":2' "$w/results/refused-original-tests.log"
python3 -I - "$s" "$w/native" <<'PY'
from pathlib import Path
import json,hashlib,sys
s,p=map(Path,sys.argv[1:])
x=json.loads((p/'go2rust-manifest.json').read_text())['files']
if len(x)!=1 or x[0]['go']!='math/fixed/fixed.go' or x[0]['rust']!='src/ported/math/fixed/fixed.rs':
    raise SystemExit(x)
if x[0]['sha256']!=hashlib.sha256((s/x[0]['go']).read_bytes()).hexdigest():
    raise SystemExit('production source changed')
r=(p/x[0]['rust']).read_text()
if r.count('"{:02}"')!=2 or r.count('"{:04}"')!=2:
    raise SystemExit('padded calls did not emit exact widths')
if list(p.rglob('*.go')):
    raise SystemExit('native crate still contains Go')
PY
if [[ -n ${FIXED_OUTPUT:-} ]]; then
 archive=$(realpath -m -- "$FIXED_OUTPUT")
 mkdir -p -- "$archive"
 [[ ! -e "$archive/production-rust" && ! -L "$archive/production-rust" ]]
 cp -R -- "$w/native" "$archive/production-rust"
fi

mkdir -p "$w/go-oracle/cmd/replay" "$w/native/examples"
cp -R -- "$s/." "$w/go-oracle/"
cp -- "$o/driver.go.in" "$w/go-oracle/cmd/replay/main.go"
cd_go_build "$w/go-oracle" "$w/go-fixed" ./cmd/replay
mod=$(sed -n 's|^.*groups/\(p_[a-f0-9]*\)/mod.rs.*$|\1|p' "$w/native/src/lib.rs")
[[ -n "$mod" ]]
sed "s/MODULE/$mod/" "$o/driver.rs.in" >"$w/native/examples/replay.rs"

cd_go_build "$f" "$w/go-format" .
"$w/go-format" >"$w/results/formats.go"
grep -Fxq -- '255/-2147483648/-123456789123456789/4294967295' "$w/results/formats.go"
[[ $(tail -n 3 "$w/results/formats.go") == $'left\nright\n-002/07' ]]
translate "$cmd" "$f" . omit "$w/format-rust"
for data in nominal heldout; do
 python3 -I "$o/cases.py" "$data" >"$w/results/$data.cases"
 "$w/go-fixed" <"$w/results/$data.cases" >"$w/results/$data.go"
 [[ $(wc -l <"$w/results/$data.go") -eq $((3*$(wc -l <"$w/results/$data.cases"))) ]]
done
python3 -I - "$w/results" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1])
a=set((p/'nominal.cases').read_bytes().splitlines())
b=(p/'heldout.cases').read_bytes().splitlines()
if set(b)&a or len(set(b))!=len(b):
    raise SystemExit('heldout rows overlap')
PY
for mode in debug release; do
 target="$w/target-$mode"
 native "$w/native" "$target" "$mode" --example replay
 for data in nominal heldout; do
  go_free "$target/$mode/examples/replay" <"$w/results/$data.cases" >"$w/results/$data.$mode"
  cmp -- "$w/results/$data.go" "$w/results/$data.$mode"
 done
 native "$w/format-rust" "$target" "$mode"
 go_free "$target/$mode/go2rust-output" >"$w/results/formats.$mode"
 cmp -- "$w/results/formats.go" "$w/results/formats.$mode"
 rm -rf -- "$target"
done

# All are legal Go inputs. The adapter has no general formatter dispatch,
# runtime width, oversized width, or unproved call/trap ordering contract.
for k in width dynamic named uintptr order hidden errorf capacity; do
 mkdir -p "$w/control-$k"
 printf 'module example.invalid/padded-%s\n\ngo 1.26\n' "$k" >"$w/control-$k/go.mod"
done
cat >"$w/control-width/main.go" <<'GO'
package main
import "fmt"
func main(){ fmt.Println(fmt.Sprintf("%0129d", 2)) }
GO
cat >"$w/control-dynamic/main.go" <<'GO'
package main
import "fmt"
func main(){ w:=2; fmt.Println(fmt.Sprintf("%0*d", w, 2)) }
GO
cat >"$w/control-named/main.go" <<'GO'
package main
import "fmt"
type Number int64
func main(){ fmt.Println(fmt.Sprintf("%02d", Number(2))) }
GO
cat >"$w/control-uintptr/main.go" <<'GO'
package main
import "fmt"
func main(){ fmt.Println(fmt.Sprintf("%02d", uintptr(2))) }
GO
cat >"$w/control-order/main.go" <<'GO'
package main
import "fmt"
func mark() int { fmt.Println("mark before panic"); return 5 }
func receive(a int,s string) { fmt.Println(a,s) }
func main() { var d int; receive(1/d,fmt.Sprintf("%04d",mark())) }
GO
cat >"$w/control-hidden/main.go" <<'GO'
package main
import "fmt"
func main(){ var d int; fmt.Println(1/d+reached()) }
GO
cat >"$w/control-hidden/reached.go" <<'GO'
package main
import "fmt"
func mark() int { fmt.Println("mark before panic"); return 5 }
func reached()int { line:=fmt.Sprintf("%04d",mark()); return len(line) }
GO
cat >"$w/control-errorf/main.go" <<'GO'
package main
import "fmt"
func main(){ fmt.Errorf("%04d",2) }
GO
cat >"$w/control-capacity/main.go" <<'GO'
package main
import "fmt"
func show(i int) string { return fmt.Sprintf("%02d", i) }
func capOf(s string) int { b:=[]byte(s); b[0]=100; return cap(b) }
func main(){ fmt.Println(show(7),capOf("abc")) }
GO
for k in width dynamic named uintptr order hidden errorf capacity; do
 cd_go_build "$w/control-$k" "$w/go-$k" .
done
for k in order hidden; do
 if "$w/go-$k" >"$w/results/go-$k.out" 2>"$w/results/go-$k.err"; then exit 1; fi
 grep -Fxq 'mark before panic' "$w/results/go-$k.out"
 grep -Fq 'integer divide by zero' "$w/results/go-$k.err"
done
refuse "$cmd" "$w/control-width" . omit width 'zero-padded decimal format width exceeds 128'
refuse "$cmd" "$w/control-dynamic" . omit dynamic 'unsupported format verb'
refuse "$cmd" "$w/control-named" . omit named 'format supports exact builtin scalars'
refuse "$cmd" "$w/control-uintptr" . omit uintptr 'zero-padded decimal format requires an exact builtin integer other than uintptr'
refuse "$cmd" "$w/control-order" . omit order 'zero-padded decimal format sibling expressions mix calls with potentially trapping operands'
refuse "$cmd" "$w/control-hidden" . omit hidden 'zero-padded decimal format graph mixes calls with potentially trapping operands'
refuse "$cmd" "$w/control-errorf" . omit errorf 'zero-padded decimal format requires direct fmt.Sprintf'
"$w/go-capacity" >"$w/results/go-capacity.out"
grep -Fxq '07 32' "$w/results/go-capacity.out"
refuse "$cmd" "$w/control-capacity" . omit capacity 'dynamic string-to-byte conversion may expose unmodeled slice capacity in a graph using zero-padded decimal formatting'

if [[ -n "$old" ]]; then
 prev="$d/upstream/levenshtein-v102"
 translate "$old" "$prev" . unit-examples "$w/adjacent-old"
 translate "$cmd" "$prev" . unit-examples "$w/adjacent"
 diff -rq -- "$w/adjacent-old" "$w/adjacent"
fi
(cd "$w/results"; find . -type f -print0 | sort -z | xargs -0 sha256sum) >"$w/receipt.sha256"
if [[ -n ${FIXED_OUTPUT:-} ]]; then
 cp -R -- "$w/results" "$archive/"
 cp -- "$w/receipt.sha256" "$archive/"
fi
printf 'fixed input rows: %s nominal and %s heldout in both Go-free Rust profiles; 9 original Go tests pass; unmodified Rust test translation remains blocked by math/rand; all pad controls agree.\n' \
 "$(wc -l <"$w/results/nominal.cases")" "$(wc -l <"$w/results/heldout.cases")"
