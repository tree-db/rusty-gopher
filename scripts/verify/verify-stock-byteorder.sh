#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd -P)
w=$(mktemp -d)
w=$(cd "$w" && pwd -P)
trap 'rm -rf -- "$w"' EXIT
export GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOWORK=off GOTOOLCHAIN=local GOFLAGS= GOEXPERIMENT= GOPROXY=off GOMAXPROCS=1
export CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
export GOMODCACHE="$w/no-modules"
unset CARGO_TARGET_DIR GOCOMPILEDEBUG GODEBUG
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
test "$(rustc --version | awk '{print $2}')" = 1.93.1
if [[ $# == 0 ]]; then
 compiler="$w/gopher"
 (cd "$d"; GOGC=20 GOMEMLIMIT=350MiB go build -p 1 -buildvcs=false -trimpath -o "$compiler" .)
else
 compiler=$1
fi
gr=$(go env GOROOT)
gr=$(cd "$gr" && pwd -P)
export GOROOT="$gr"
o="$d/oracle/stock-byteorder"
for out in rust repeat; do
 "$compiler" translate --source "$gr/src" --package ./internal/byteorder --stock-stdlib --tests omit \
  --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$w/$out"
done
diff -rq "$w/rust" "$w/repeat"
if [[ -d "$d/generated/go-stock-byteorder" ]]; then
 diff -rq --exclude=target "$d/generated/go-stock-byteorder" "$w/rust"
fi
target="$gr/src/internal/rusty_byteorder_probe"
test ! -e "$target" && test ! -L "$target"
python3 -E - "$gr/src" "$w" "$o" "$target" <<'PY'
import hashlib,json,re,sys
from pathlib import Path
g,w,o,target=map(Path,sys.argv[1:])
r=w/"rust"
rel="internal/byteorder/byteorder.go"
dest="src/ported/internal/byteorder/byteorder.rs"
sha="c31dade373ba9a6970fdec0943cdf95b2a8ae1f0e057fdd581e50165aca26fbb"
assert hashlib.sha256((g/rel).read_bytes()).hexdigest()==sha
m=json.loads((r/"go2rust-manifest.json").read_text())
assert m["files"]==[{"go":rel,"rust":dest,"package":"internal/byteorder","role":"production","sha256":sha}]
assert not m["not_selected"] and not list(r.rglob("*.go"))
names={f"{end}{op}Uint{width}" for end in ("LE","BE") for op in ("","Put","Append") for width in (16,32,64)}
assert set(re.findall(r"^func ([A-Z]\w*)\(", (g/rel).read_text(), re.M))==names
assert set(re.findall(r"^pub fn g_([A-Z]\w*)\(", (r/dest).read_text(), re.M))==names
assert json.loads((r/"go2rust-append-profile.json").read_text())["oracle_go_flag"]=="-gcflags=all=-d=variablemakethreshold=0"
# A virtual standard-tree caller can import the original internal package.
# No directory or file is ever put into the installed GOROOT.
(w/"overlay.json").write_text(json.dumps({"Replace":{str(target/"main.go"):str(o/"probe.go.in")}})+"\n")
PY
(cd "$gr/src"; go test -p 1 -buildvcs=false internal/byteorder) >"$w/original-go.log"
grep -Fq '[no test files]' "$w/original-go.log"
(cd "$gr/src"; go build -p 1 -buildvcs=false -gcflags=all=-d=variablemakethreshold=0 \
 -overlay "$w/overlay.json" -o "$w/go-probe" internal/rusty_byteorder_probe)
"$w/go-probe" >"$w/go.out"
test "$(grep -c '^D ' "$w/go.out")" = 3072
test "$(grep -c '^P true true ' "$w/go.out")" = 18
printf '%s  %s\n' aded418176d45c3ef2356deb53e891f5800002c3b7c6d23d62b8a02b6106dd69 "$w/go.out" | sha256sum -c
test ! -e "$target" && test ! -L "$target"

if [[ -v STOCK_BYTEORDER_ARCHIVE && -n "$STOCK_BYTEORDER_ARCHIVE" ]]; then
 mkdir -p "$STOCK_BYTEORDER_ARCHIVE/generated-rust"
 cp -a "$w/rust/." "$STOCK_BYTEORDER_ARCHIVE/generated-rust/"
fi
mkdir -p "$w/rust/src/bin" "$w/tools" "$w/home/tmp"
cp "$o/probe.rs.in" "$w/rust/src/bin/probe.rs"
sys=$(rustc --print sysroot)/bin
for n in cargo rustc rustdoc; do ln -s "$sys/$n" "$w/tools/$n"; done
for n in cc gcc as ar ld; do ln -s "$(command -v "$n")" "$w/tools/$n"; done
if PATH="$w/tools" command -v go; then exit 1; fi
native() {
 (cd "$w/rust"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" \
  CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" run --offline --locked --quiet --bin probe "$@")
}
native >"$w/debug.out"
native --release >"$w/release.out"
cmp "$w/go.out" "$w/debug.out"
cmp "$w/go.out" "$w/release.out"

# Test separate faults: the wrong byte order on a valid read, and a
# partial write before an otherwise correct panic. Mutate only scratch Rust.
f="$w/rust/src/ported/internal/byteorder/byteorder.rs"
cp "$f" "$w/clean"
for fault in endian short-put; do
 cp "$w/clean" "$f"
 python3 -E - "$f" "$fault" <<'PY'
import re,sys
from pathlib import Path
p=Path(sys.argv[1]); src=p.read_text()
if sys.argv[2]=="endian":
    pattern=r"(pub fn g_BEUint16\([^\n]+\{\n).*?^}"
    src,count=re.subn(pattern, r"\1g_LEUint16(g_b)\n}", src, flags=re.M|re.S)
else:
    pattern=r"(pub fn g_LEPutUint16\([^\n]+\{\n)let _ = [^\n]+\n"
    src,count=re.subn(pattern, r"\1", src)
assert count==1
p.write_text(src)
PY
 native >"$w/$fault.out"
 if cmp -s "$w/go.out" "$w/$fault.out"; then exit 1; fi
done
grep '^P ' "$w/go.out" >"$w/go-traps.out"
grep '^P ' "$w/short-put.out" >"$w/short-put-traps.out"
if cmp -s "$w/go-traps.out" "$w/short-put-traps.out"; then exit 1; fi
if [[ -v STOCK_BYTEORDER_ARCHIVE && -n "$STOCK_BYTEORDER_ARCHIVE" ]]; then
 mkdir -p "$STOCK_BYTEORDER_ARCHIVE/receipts"
 cp "$w"/{original-go.log,go.out,debug.out,release.out,endian.out,short-put.out,go-traps.out,short-put-traps.out} "$STOCK_BYTEORDER_ARCHIVE/receipts/"
fi
echo 'PASS: all 18 untouched byteorder production functions, 3,090 independent Go/Rust records per native profile; endian and partial-write mutants detected; no upstream tests exist'
