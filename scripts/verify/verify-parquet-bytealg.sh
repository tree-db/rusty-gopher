#!/usr/bin/env bash
# Usage: [PARQUET_OUTPUT=/dir] ./verify-parquet-bytealg.sh [go2rust] [prior-go2rust]
set -euo pipefail
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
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
 (cd "$d"; GOGC=25 GOMEMLIMIT=550MiB go build -p 1 -buildvcs=false -trimpath -gcflags=example.invalid/go2rust/...=-l -o "$cmd" .)
fi
cmd=$(realpath -e -- "$cmd"); if [[ -n "$old" ]]; then old=$(realpath -e -- "$old"); fi
s="$d/upstream/parquet-bytealg-v0330"; o="$d/oracle/parquet-bytealg"; f="$d/fixtures/byte-count-one"
pkg=./internal/bytealg
pure() { GOFLAGS=-tags=purego "$@"; }
translate() { "$1" translate --source "$2" --package "$3" --tests "$4" --postprocess none --out "$5"; }
refuse() {
 local compiler=$1 source=$2 pkg=$3 mode=$4 label=$5 why=$6 rc=0
 local out="$w/refused-$label" log="$w/results/refused-$label.log"
 translate "$compiler" "$source" "$pkg" "$mode" "$out" >"$log" 2>&1 || rc=$?
 if [[ $rc != 2 || -e "$out" || -L "$out" ]] || ! grep -Fq "$why" "$log"; then
  cat "$log" >&2; echo "Expected atomic $label refusal, got $rc" >&2; exit 1
 fi
}
native() {
 local src=$1 mode=$2; shift 2
 local args=()
 if [[ $mode == release ]]; then args=(--release); fi
 (cd "$src"; env PATH="$sys:/usr/bin:/bin" CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings \
    "$sys/cargo" build -q --offline --locked -j1 --target-dir "$w/target-$mode" "${args[@]}" "$@")
}
go_free() { (cd "$w/empty"; env -i PATH="$w/empty" "$1"); }

(cd "$s"; sha256sum -c SHA256SUMS
 while read -r blob path; do [[ $(git hash-object "$path") == "$blob" ]] || exit 1; done <GIT-BLOBS) >"$w/results/source-identity.log"
(cd "$s"; pure go list -json "$pkg") >"$w/go-list.json"
python3 -I - "$w/go-list.json" <<'PY'
import json,sys
p=json.load(open(sys.argv[1]))
if p["GoFiles"] != ['broadcast_purego.go','bytealg.go','count_purego.go']:
    raise SystemExit(p)
if p["XTestGoFiles"] != ['broadcast_test.go','bytealg_test.go','count_test.go']:
    raise SystemExit(p)
if p.get("SFiles") or 'bytealg_simd_test.go' not in p.get("IgnoredGoFiles",[]):
    raise SystemExit('wrong build selection')
PY
(cd "$s"; pure go test -p 1 -count=1 -buildvcs=false -v "$pkg") >"$w/results/original-go.log"
for name in TestBroadcast TestCount; do grep -Fq -- "--- PASS: $name " "$w/results/original-go.log"; done
if [[ -n "$old" ]]; then
 pure refuse "$old" "$s" "$pkg" omit old 'nonlocal selector or field/method'
 grep -Fq '"path":"internal/bytealg/count_purego.go","line":8,"column":9' "$w/results/refused-old.log"
fi
pure translate "$cmd" "$s" "$pkg" omit "$w/rust"
pure translate "$cmd" "$s" "$pkg" omit "$w/same"
diff -rq "$w/rust" "$w/same"
if [[ -d "$d/generated/parquet-bytealg" ]]; then diff -rq "$w/rust" "$d/generated/parquet-bytealg"; fi
pure refuse "$cmd" "$s" "$pkg" unit-examples original-tests 'native legacy Rand local cannot escape, rebind, or use unsupported methods'
grep -Fq '"path":"internal/quick/quick.go","line":49,"column":30' "$w/results/refused-original-tests.log"
python3 -I - "$s" "$w/rust" <<'PY'
import hashlib,json,sys
from pathlib import Path
s,p=map(Path,sys.argv[1:]); base="internal/bytealg/"
want={base+x for x in ("bytealg.go","broadcast_purego.go","count_purego.go")}
rows=json.loads((p/"go2rust-manifest.json").read_text())["files"]
if {row["go"] for row in rows}!=want or not all(row["role"]=="production" for row in rows):
    raise SystemExit(rows)
for row in rows:
    if hashlib.sha256((s/row["go"]).read_bytes()).hexdigest()!=row["sha256"]:
        raise SystemExit(row)
    if not (p/row["rust"]).is_file():
        raise SystemExit(row)
code=(p/("src/ported/"+base+"count_purego.rs")).read_text()
if code.count("crate::go_std::count_one_byte(")!=1 or "Slice::literal" in code:
    raise SystemExit(code)
std=(p/"src/go_std.rs").read_text().split("pub fn count_one_byte(",1)[1]
if ".with_values(" not in std:
    raise SystemExit("expected direct backing borrow")
features=json.loads((p/"go2rust-stdlib-adapters.json").read_text())["provided"]
if features.count("bytes.Count (single-byte literal)")!=1:
    raise SystemExit(features)
PY
if [[ -n ${PARQUET_OUTPUT:-} ]]; then
 archive=$(realpath -m -- "$PARQUET_OUTPUT"); mkdir -p "$archive"
 [[ ! -e "$archive/rust" && ! -L "$archive/rust" ]]
 cp -R -- "$w/rust" "$archive/rust"
fi

mkdir -p "$w/go/cmd/replay" "$w/rust/examples"
cp -R -- "$s/." "$w/go/"
cp -- "$o/driver.go.in" "$w/go/cmd/replay/main.go"
(cd "$w/go"; pure go build -p 1 -buildvcs=false -o "$w/go-replay" ./cmd/replay)
mod=$(sed -n 's|^.*groups/\(p_[a-f0-9]*\)/mod.rs.*$|\1|p' "$w/rust/src/lib.rs")
[[ -n "$mod" ]]
sed "s/MODULE/$mod/" "$o/driver.rs.in" >"$w/rust/examples/replay.rs"
python3 -I "$o/cases.py" "$w"
"$w/go-replay" <"$w/cases" >"$w/results/go.out"
cmp "$w/expected" "$w/results/go.out"

(cd "$f"; go build -p 1 -buildvcs=false -o "$w/go-control" .)
"$w/go-control" >"$w/results/alias.go"
[[ $(cat "$w/results/alias.go") == $'1 254\n3 0\ndata\nneedle\n2' ]]
translate "$cmd" "$f" . omit "$w/native-control"
for mode in debug release; do
 native "$w/rust" "$mode" --example replay
 go_free "$w/target-$mode/$mode/examples/replay" <"$w/cases" >"$w/results/$mode.out"
 cmp "$w/results/go.out" "$w/results/$mode.out"
 native "$w/native-control" "$mode"
 go_free "$w/target-$mode/$mode/go2rust-output" >"$w/results/alias.$mode"
 cmp "$w/results/alias.go" "$w/results/alias.$mode"
 rm -rf -- "$w/target-$mode"
done

# Each negative is legal Go; refuse before publishing the crate.
for n in multibyte empty needle keyed named hidden capacity; do
 mkdir "$w/control-$n"; printf 'module example.invalid/count-%s\n\ngo 1.26\n' "$n" >"$w/control-$n/go.mod"
done
cat >"$w/control-multibyte/main.go" <<'GO'
package main
import ("bytes";"fmt")
func main(){fmt.Println(bytes.Count([]byte("aaaaa"), []byte{'a','a'}))}
GO
cat >"$w/control-empty/main.go" <<'GO'
package main
import ("bytes";"fmt")
func main(){fmt.Println(bytes.Count([]byte("世界"), []byte{}))}
GO
cat >"$w/control-needle/main.go" <<'GO'
package main
import ("bytes";"fmt")
func main(){n:=[]byte{'a'};fmt.Println(bytes.Count([]byte("aaaaa"), n))}
GO
cat >"$w/control-keyed/main.go" <<'GO'
package main
import ("bytes";"fmt")
func main(){fmt.Println(bytes.Count([]byte("aaaaa"), []byte{0:'a'}))}
GO
cat >"$w/control-named/main.go" <<'GO'
package main
import ("bytes";"fmt")
type Named []byte
func main(){fmt.Println(bytes.Count(Named{'a'}, []byte{'a'}))}
GO
cat >"$w/control-hidden/main.go" <<'GO'
package main
import "fmt"
func main(){var d int;fmt.Println(1/d+reached())}
GO
cat >"$w/control-hidden/reached.go" <<'GO'
package main
import ("bytes";"fmt")
func reached()int {fmt.Println("count before divide");return bytes.Count([]byte("aaaaa"),[]byte{'a'})}
GO
cat >"$w/control-capacity/main.go" <<'GO'
package main
import ("bytes";"fmt")
func capOf(s string) int { b:=[]byte(s);b[0]='x';return cap(b) }
func main(){fmt.Println(bytes.Count([]byte("aaaaa"), []byte{'a'}),capOf("abc"))}
GO
for n in multibyte empty needle keyed named hidden capacity; do
 (cd "$w/control-$n"; go build -p 1 -buildvcs=false -o "$w/go-$n" .)
done
if "$w/go-hidden" >"$w/results/hidden.go.out" 2>"$w/results/hidden.go.err"; then exit 1; fi
grep -Fxq 'count before divide' "$w/results/hidden.go.out"
grep -Fq 'integer divide by zero' "$w/results/hidden.go.err"
"$w/go-capacity" >"$w/results/capacity.go"
grep -Fxq '5 32' "$w/results/capacity.go"
for n in multibyte empty needle keyed named; do
 refuse "$cmd" "$w/control-$n" . omit "$n" 'bytes.Count requires a builtin byte slice and an unkeyed single-byte slice literal'
done
refuse "$cmd" "$w/control-hidden" . omit hidden 'singleton bytes.Count graph mixes calls with potentially trapping operands'
refuse "$cmd" "$w/control-capacity" . omit capacity 'dynamic string-to-byte conversion may expose unmodeled slice capacity in a graph using singleton bytes.Count'

if [[ -n "$old" ]]; then
 # Omitted source cannot turn on the graph/capacity proof. This is only
 # old/new emitted-byte equality, not a claim about legacy slice capacity.
 mkdir "$w/dormant"
 printf 'module example.invalid/count-dormant\n\ngo 1.26\n' >"$w/dormant/go.mod"
 cat >"$w/dormant/main.go" <<'GO'
package main
import "fmt"
func capOf(s string) int { b:=[]byte(s);b[0]='x';return cap(b) }
func main(){fmt.Println(capOf("abc"))}
GO
 cat >"$w/dormant/unused_test.go" <<'GO'
package main
import ("bytes";"testing")
func TestCount(t *testing.T){if bytes.Count([]byte("x"),[]byte{'x'})!=1{t.Error("wrong count")}}
GO
 translate "$old" "$w/dormant" . omit "$w/dormant-old"
 translate "$cmd" "$w/dormant" . omit "$w/dormant-new"
 diff -rq "$w/dormant-old" "$w/dormant-new"
fi
(cd "$w/results"; find . -type f -print0 | sort -z | xargs -0 sha256sum) >"$w/receipt.sha256"
if [[ -n ${PARQUET_OUTPUT:-} ]]; then
 cp -- "$w/receipt.sha256" "$w/cases" "$w/expected" "$archive/"
 cp -R -- "$w/results" "$archive/"
fi
printf 'parquet bytealg purego: both unchanged APIs, %s exact records per Go-free Rust profile, original Go tests pass, seven atomic controls. Original Rust tests still unsupported; no SIMD/default claim.\n' "$(wc -l <"$w/cases")"
