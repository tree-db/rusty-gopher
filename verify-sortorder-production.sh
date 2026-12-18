#!/usr/bin/env bash
# Usage: [SORTORDER_COMPILER=/path] ./verify-sortorder-production.sh [pre-feature-compiler]
set -euo pipefail
d=$(cd -- "$(dirname -- "$0")" && pwd -P)
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
old=${1:-}
if [[ -n "$old" ]]; then old=$(realpath -e -- "$old"); fi
mkdir -p "$w"/{go-home,native-home,tools,tmp,results,negative}
export HOME="$w/go-home" XDG_CONFIG_HOME="$w/go-home/config" TMPDIR="$w/tmp"
export GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1
unset GOCOMPILEDEBUG GODEBUG CARGO_TARGET_DIR
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
test "$(rustc --version | awk '{print $2}')" = '1.93.1'
go telemetry off
c=${SORTORDER_COMPILER:-"$w/gopher"}
if [[ -z ${SORTORDER_COMPILER:-} ]]; then
 (cd "$d"; GOGC=25 GOMEMLIMIT=550MiB go build -p 1 -buildvcs=false -trimpath -gcflags=example.invalid/go2rust=-l -o "$c" .)
fi
c=$(realpath -e -- "$c")
src="$d/upstream/sortorder-edc3fa9"
oracle="$d/oracle/sortorder"
(cd "$src"; sha256sum -c SHA256SUMS; while read -r blob f; do test "$(git hash-object "$f")" = "$blob"; done <GIT-BLOBS)
(
 cd "$src"
 go list -json . >"$w/results/go-list.json"
 go test -p 1 -count=1 -buildvcs=false -v . >"$w/results/original-test.txt"
)
for name in TestStringSort TestNaturalCompare TestNaturalCompareSlices TestNaturalLess; do
 grep -Fq -- "--- PASS: $name " "$w/results/original-test.txt"
done
for sub in less greater equal; do grep -Fq -- "--- PASS: TestNaturalCompare/$sub " "$w/results/original-test.txt"; done
translate() { "$1" translate --source "$2" --package . --tests "$3" --postprocess none --out "$4"; }
refuse() {
 local compiler=$1 root=$2 mode=$3 label=$4 expected=$5 rc=0
 translate "$compiler" "$root" "$mode" "$w/$label" >"$w/results/$label.refusal" 2>&1 || rc=$?
 if [[ $rc != 2 || -e "$w/$label" || -L "$w/$label" ]] ||
    ! grep -Fq "$expected" "$w/results/$label.refusal"; then
  cat "$w/results/$label.refusal" >&2
  echo "Expected atomic refusal for $label, exit $rc" >&2
  exit 1
 fi
}

if [[ -n "$old" ]]; then
 refuse "$old" "$src" omit no-byte-cmp 'cmp.Compare requires two direct builtin string or int arguments'
 grep -Fq '"path":"natsort.go","line":59,"column":12' "$w/results/no-byte-cmp.refusal"
fi
translate "$c" "$src" omit "$w/native"
translate "$c" "$src" omit "$w/repeat"
diff -rq "$w/native" "$w/repeat"
diff -rq "$w/native" "$d/generated/sortorder"
# A recorded current boundary, not a requirement that tests remain broken.
if [[ ${SORTORDER_CHECK_CURRENT_TEST_LIMIT:-0} == 1 ]]; then
 refuse "$c" "$src" unit-examples stock-units 'unsupported import math/rand'
 grep -Fq '"path":"natsort_test.go","line":4' "$w/results/stock-units.refusal"
fi
python3 -I - "$w/results/go-list.json" "$src" "$w/native" <<'PY'
import hashlib,json,pathlib,sys
ref,root,native=map(pathlib.Path,sys.argv[1:])
go=json.loads(ref.read_text())
m=json.loads((native/"go2rust-manifest.json").read_text())
assert go["ImportPath"]=="github.com/fvbommel/sortorder"
assert go["GoFiles"]==["doc.go","natsort.go"] and go["TestGoFiles"]==["natsort_test.go"]
assert m["not_selected"]==["natsort_test.go"] and len(m["files"])==2
for item in m["files"]:
    name=item["go"]
    assert item["role"]=="production" and item["package"]==go["ImportPath"]
    assert item["rust"]=="src/ported/"+name.removesuffix(".go")+".rs"
    assert item["sha256"]==hashlib.sha256((root/name).read_bytes()).hexdigest()
assert {x["go"] for x in m["files"]}==set(go["GoFiles"])
code=(native/"src/ported/natsort.rs").read_text()
assert code.count("let _g_cmp_a: u8 =")==1
assert code.count("_g_cmp_a.bytes().cmp(_g_cmp_b.bytes())")==1
assert code.count("_g_cmp_a.cmp(&_g_cmp_b)")==4
assert not list(native.rglob("*.go"))
PY

mkdir -p "$w/gomod/cmd/compare" "$w/native/examples"
cp -R "$src/." "$w/gomod/"
cp "$oracle/driver.go.in" "$w/gomod/cmd/compare/main.go"
(cd "$w/gomod"; go build -p 1 -buildvcs=false -trimpath -o "$w/go-sortorder" ./cmd/compare)
module=$(sed -n 's|^.*groups/\(p_[a-f0-9]*\)/mod.rs.*$|\1|p' "$w/native/src/lib.rs")
test -n "$module"
sed "s/MODULE/$module/" "$oracle/driver.rs.in" >"$w/native/examples/oracle.rs"
for split in nominal heldout; do
 python3 -I "$oracle/cases.py" "$split" >"$w/results/$split.cases"
 "$w/go-sortorder" <"$w/results/$split.cases" >"$w/results/$split.go"
done
python3 -I - "$w/results" <<'PY'
from pathlib import Path
import sys
r=Path(sys.argv[1])
a=set((r/"nominal.cases").read_bytes().splitlines())
b=set((r/"heldout.cases").read_bytes().splitlines())
assert len(a)==71936 and len(b)==2048 and not a&b
for split,n in [("nominal",71936),("heldout",2048)]:
    rows=(r/(split+".go")).read_text().splitlines()
    assert len(rows)==n
    for row in rows:
        cmp,rev,less,size,forward,backwards,same,alias=row.split()
        k=int(cmp)
        assert k in (-1,0,1) and int(rev)==-k and size=="2"
        assert less==forward==str(k<0).lower() and backwards==str(k>0).lower()
        assert same==alias=="true"
PY

ctrl="$d/fixtures/byte-cmp"
(cd "$ctrl"; go build -p 1 -buildvcs=false -trimpath -o "$w/go-byte-control" .)
"$w/go-byte-control" >"$w/results/control.go"
translate "$c" "$ctrl" omit "$w/control"
python3 -I - "$w/results/control.go" <<'PY'
from pathlib import Path
import sys
r=Path(sys.argv[1]).read_text().splitlines()
assert len(r)==65538 and r[-2:]==["1 -1 105","1 12"]
for i,row in enumerate(r[:-2]):
    a,b,k=map(int,row.split())
    assert (a,b)==divmod(i,256) and k==(a>b)-(a<b)
PY

sys=$(rustc --print sysroot)/bin
for tool in cargo rustc rustdoc; do ln -s "$sys/$tool" "$w/tools/$tool"; done
for tool in cc gcc as ar ld; do ln -s "$(command -v "$tool")" "$w/tools/$tool"; done
if PATH="$w/tools" command -v go >/dev/null; then echo 'unexpected Go on native PATH' >&2; exit 1; fi
build() {
 local dir=$1; shift
 (cd "$dir"; env -i PATH="$w/tools" HOME="$w/native-home" TMPDIR="$w/tmp" CARGO_HOME="$w/native-home/cargo"    CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" build --offline --locked "$@")
}
native_run() { env -i PATH="$w/tools" HOME="$w/native-home" "$@"; }
for profile in debug release; do
 args=(); [[ "$profile" != release ]] || args=(--release)
 build "$w/native" "${args[@]}" --example oracle >"$w/results/native-$profile.log" 2>&1 ||
   { cat "$w/results/native-$profile.log"; exit 1; }
 build "$w/control" "${args[@]}" >"$w/results/control-$profile.log" 2>&1 ||
   { cat "$w/results/control-$profile.log"; exit 1; }
 for split in nominal heldout; do
  native_run "$w/native/target/$profile/examples/oracle" <"$w/results/$split.cases" >"$w/results/$split.$profile"
  cmp "$w/results/$split.go" "$w/results/$split.$profile"
 done
 native_run "$w/control/target/$profile/go2rust-output" >"$w/results/control.$profile"
 cmp "$w/results/control.go" "$w/results/control.$profile"
done

for mode in named float direct enclosing hidden; do
 path="$w/negative/$mode"; mkdir -p "$path"
 printf 'module example.invalid/byte-compare-%s\n\ngo 1.26.0\n' "$mode" >"$path/go.mod"
 printf 'package main\nimport ("cmp"; "fmt")\n' >"$path/main.go"
 detail='cmp.Compare requires two direct builtin string, int, or byte arguments'
 case "$mode" in
 named)
  cat >>"$path/main.go" <<'GO'
type octet uint8
func main() { fmt.Println(cmp.Compare(octet(0), octet(1))) }
GO
  ;;
 float)
  cat >>"$path/main.go" <<'GO'
func main() { fmt.Println(cmp.Compare(1.0, 2.0)) }
GO
  ;;
 direct)
  cat >>"$path/main.go" <<'GO'
func reached() byte { fmt.Println("called"); return 7 }
func main() { var d int; fmt.Println(cmp.Compare(byte(1/d), reached())) }
GO
  detail='mixes calls with potentially trapping operands'
  ;;
 enclosing)
  cat >>"$path/main.go" <<'GO'
func reached() byte { fmt.Println("called"); return 7 }
func main() { var d int; fmt.Println(1/d + cmp.Compare(reached(), byte(1))) }
GO
  detail='mixes calls with potentially trapping operands'
  ;;
 hidden)
  printf 'package main\nimport "fmt"\nfunc main(){var d int; fmt.Println(1/d+reached())}\n' >"$path/main.go"
  cat >"$path/zz_reached.go" <<'GO'
package main
import ("cmp"; "fmt")
func reached() int { fmt.Println("called"); return cmp.Compare(byte(255), byte(1)) }
GO
  detail='byte cmp.Compare graph mixes calls with potentially trapping operands'
  ;;
 esac
 (cd "$path"; go build -p 1 -buildvcs=false -trimpath -o "$w/go-negative" .)
 if [[ "$mode" = direct || "$mode" = enclosing || "$mode" = hidden ]]; then
  if "$w/go-negative" >"$w/results/$mode.stdout" 2>"$w/results/$mode.stderr"; then exit 1; fi
  printf 'called\n' | cmp - "$w/results/$mode.stdout"
  grep -Fq 'integer divide by zero' "$w/results/$mode.stderr"
 fi
 refuse "$c" "$path" omit "unsupported-$mode" "$detail"
done

(cd "$w/results"; sha256sum -c "$oracle/reference.sha256")
(cd "$w/results"; sha256sum nominal.go heldout.go control.go)
echo 'PASS: complete untouched sortorder production; 73,984 exact API rows and 65,538 native byte comparisons/controls per profile, 5 Go-valid atomic refusals, 4 original Go-only roots'
