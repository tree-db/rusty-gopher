#!/usr/bin/env bash
set -euo pipefail
(( $# <= 1 )) || { echo "usage: $0 [compiler]" >&2; exit 2; }
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
o="$d/oracle/stock-coverage-uleb128"
gr=$(go env GOROOT); gr=$(cd -- "$gr" && pwd -P)
sys="$(rustc --print sysroot)/bin"
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
test "$("$sys/rustc" --version | awk '{print $2}')" = 1.93.1
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w"/{home,tmp,tools,go/codec}
export HOME="$w/home" TMPDIR="$w/tmp" GOROOT="$gr" GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1
unset GOCOMPILEDEBUG GODEBUG CARGO_TARGET_DIR
c=${1:-"$w/compiler"}
if (( $# == 0 )); then (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -o "$c" .); fi
c=$(realpath -e "$c")
pkg=internal/coverage/uleb128
goflag=-gcflags=all=-d=variablemakethreshold=0
go list -json "$pkg" >"$w/selected-go.json"
go test -p 1 -buildvcs=false "$pkg" >"$w/original-go.log"
grep -Fq '[no test files]' "$w/original-go.log"
for name in tree repeated; do
 "$c" translate --source "$gr/src" --package "./$pkg" --stock-stdlib --tests omit \
   --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$w/$name"
done
diff -rq "$w/tree" "$w/repeated"
if [[ -d "$d/generated/go-stock-coverage-uleb128" ]]; then diff -rq "$d/generated/go-stock-coverage-uleb128" "$w/tree"; fi
python3 -E - "$gr/src" "$w/tree" "$w/selected-go.json" <<'PY'
from pathlib import Path
import hashlib,json,re,sys
g,r,m=map(Path,sys.argv[1:])
pkg="internal/coverage/uleb128"
ordinary=json.loads(m.read_text())
assert ordinary["ImportPath"]==pkg and ordinary["Standard"] and ordinary["Goroot"]
assert ordinary["GoFiles"]==["uleb128.go"] and not ordinary.get("TestGoFiles") and not ordinary.get("XTestGoFiles")
rel=pkg+"/uleb128.go"
dst="src/ported/"+rel[:-3]+".rs"
sha="608b9ea1f3cf69e6dd9886c91fafb412bac6aaf48fe211266a5505644934b422"
assert hashlib.sha256((g/rel).read_bytes()).hexdigest()==sha
rows=json.loads((r/"go2rust-manifest.json").read_text())
assert rows["files"]==[dict(go=rel,rust=dst,package=pkg,role="production",sha256=sha)],rows
assert json.loads((r/"go2rust-stock-stdlib.json").read_text())==dict(go="go1.26.3",packages=[pkg])
assert re.findall(r'^func ([A-Z]\w*)\(', (g/rel).read_text(),re.M)==["AppendUleb128"]
assert re.findall(r'^pub fn g_([A-Z]\w*)\(', (r/dst).read_text(),re.M)==["AppendUleb128"]
assert not list(r.rglob("*.go"))
assert json.loads((r/"go2rust-append-profile.json").read_text())["oracle_go_flag"]=="-gcflags=all=-d=variablemakethreshold=0"
PY
# Build the Go oracle around a byte-for-byte copy of the only upstream
# function file, so the standard internal import restriction is preserved.
cp "$gr/src/$pkg/uleb128.go" "$w/go/codec/"
cmp "$w/go/codec/uleb128.go" "$gr/src/$pkg/uleb128.go"
printf 'module example.org/uleb128-oracle\n\ngo 1.26.3\n' >"$w/go/go.mod"
cp "$o/probe.go.in" "$w/go/main.go"
(cd "$w/go"; go build -p 1 -buildvcs=false "$goflag" -o "$w/go-probe" .)
python3 -E "$o/cases.py" >"$w/tape"
"$w/go-probe" <"$w/tape" >"$w/go.out"
python3 -E "$o/cases.py" "$w/tape" "$w/go.out" >"$w/counts"
for name in cargo rustc rustdoc; do ln -s "$sys/$name" "$w/tools/$name"; done
for name in cc gcc as ar ld; do ln -s "$(realpath -- "$(command -v "$name")")" "$w/tools/$name"; done
if PATH="$w/tools" command -v go >/dev/null; then
 echo 'Go unexpectedly available on the native Rust PATH' >&2
 exit 1
fi
mkdir -p "$w/tree/src/bin"
python3 -E - "$o/probe.rs.in" "$w/tree/src/bin/probe.rs" <<'PY'
from pathlib import Path
import hashlib,sys
i,o=map(Path,sys.argv[1:])
o.write_text(i.read_text().replace("__PACKAGE__", "p_"+hashlib.sha256(b"internal/coverage/uleb128").hexdigest()[:16]))
PY
rm -r "$w/go"
native(){
 (cd "$w/tree"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/tmp" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@")
}
for profile in debug release; do
 opts=(); if [[ $profile == release ]]; then opts+=(--release); fi
 native run --offline --locked --quiet --bin probe "${opts[@]}" <"$w/tape" >"$w/$profile.out"
 cmp "$w/go.out" "$w/$profile.out"
 python3 -E "$o/cases.py" "$w/tape" "$w/$profile.out" | cmp - "$w/counts"
done
# Kill a real width-preserving codec mutation using the same native CLI.
f="$w/tree/src/ported/$pkg/uleb128.rs"; cp "$f" "$w/clean"
python3 -E - "$f" <<'PY'
from pathlib import Path
import sys
f=Path(sys.argv[1]); s=f.read_text()
assert s.count("(127u64)")==1
f.write_text(s.replace("(127u64)","(126u64)"))
PY
echo '0 1 0 0 0 0 1' >"$w/mutant.tape"
"$w/go-probe" <"$w/mutant.tape" >"$w/mutant.go"
native run --offline --locked --quiet --bin probe <"$w/mutant.tape" >"$w/mutant.rust"
status=0
cmp -s "$w/mutant.go" "$w/mutant.rust" || status=$?
case "$status" in
 0) echo 'ULEB128 mutation survived the native comparison' >&2; exit 1;;
 1) ;; # Different outputs, as required.
 *) echo "ULEB128 mutation comparison failed (cmp exit $status)" >&2; exit 1;;
esac
cp "$w/clean" "$f"
if [[ -n ${STOCK_ULEB128_OUTPUT:-} ]]; then
 mkdir -p "$STOCK_ULEB128_OUTPUT"/{generated-rust,receipts,original-go}
 cp -a "$w/repeated/." "$STOCK_ULEB128_OUTPUT/generated-rust/"
 cp "$w/tree/src/bin/probe.rs" "$STOCK_ULEB128_OUTPUT/"
 cp "$gr/src/$pkg/uleb128.go" "$gr"/{LICENSE,PATENTS} "$STOCK_ULEB128_OUTPUT/original-go/"
 cp "$w"/{counts,original-go.log,mutant.go,mutant.rust} "$STOCK_ULEB128_OUTPUT/receipts/"
 python3 -E - "$w/selected-go.json" "$STOCK_ULEB128_OUTPUT/receipts/selected-go.json" <<'PYINFO'
from pathlib import Path
import json,sys
source,target=map(Path,sys.argv[1:])
raw=json.loads(source.read_text())
info={k:raw[k] for k in ("ImportPath","Standard","Goroot","GoFiles","TestGoFiles","XTestGoFiles") if k in raw}
target.write_text(json.dumps(info,indent=2,sort_keys=True)+"\n")
PYINFO
 (cd "$w"; sha256sum tape go.out debug.out release.out) >"$STOCK_ULEB128_OUTPUT/receipts/outputs.sha256"
fi
cat "$w/counts"
echo 'PASS: unchanged stock ULEB128 production, exact Go-free debug and release bytes/capacity/backing, independent canonicality check, genuine mutant killed; no original test roots.'
