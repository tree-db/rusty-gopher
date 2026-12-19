#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d)
if [[ ${SLICEREADER_KEEP_TMP:-0} == 1 ]];then
 printf 'Retaining replay directory: %s\n' "$w"
else
 trap 'rm -rf "$w"' EXIT
fi
unset CARGO_TARGET_DIR
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
test "$(go env GOVERSION GOOS GOARCH | paste -sd /)" = go1.26.3/linux/amd64
p=internal/coverage/slicereader
profile=go1.26.3-linux-amd64-v1-heap
goflag=-gcflags=all=-d=variablemakethreshold=0
oracle="$d/oracle/slicereader-independent"
pin() {
 (cd "$1"; printf '%s\n' \
  'a2dbfa8c8d8d9c58f664e0e5b2d12c52f802bacc8c4576fec94328b73a19ed64  slicereader.go' \
  'dd4fc4e7262b894342ddca2f2654cb631c4fcb5ac543b8894f66890da8ddeb55  slr_test.go' | sha256sum -c)
}
pin "$(go env GOROOT)/src/$p"
pin "$d/upstream/go-slicereader"
mkdir -p "$w/go/$p" "$w/go/cmd/probe" "$w/empty" "$w/godirect/direct" "$w/godirect/cmd"
printf 'module example.org/port-slicereader\ngo 1.26.0\n' >"$w/go/go.mod"
install -m0644 "$d/upstream/go-slicereader/"*.go "$w/go/$p/"
install -m0644 "$oracle/go.go.in" "$w/go/cmd/probe/main.go"
(cd "$w/go"; go test -buildvcs=false "$goflag" -count=1 -v "./$p") >"$w/go-test"
grep -q '^--- PASS: TestSliceReader' "$w/go-test"
(cd "$w/go"; go build -buildvcs=false "$goflag" -o "$w/go-run" ./cmd/probe)
python3 "$oracle/cases.py" >"$w/in"
"$w/go-run" <"$w/in" >"$w/go.out"
test "$(wc -l <"$w/go.out")" -eq 2559
printf '%s\n' 'e5c1a013fe06c9e057b189588cb59ae0066e5bd7e2f62dc9bedb96485c5e1340  go.out' | (cd "$w";sha256sum -c)
awk '{ops+=NF-5}END{if(NR!=2558 || ops!=35662)exit 1}' "$w/in"
printf 'module example.org/copy-probe\ngo 1.26.0\n' >"$w/godirect/go.mod"
install -m0644 "$oracle/direct.go.in" "$w/godirect/direct/copy.go"
install -m0644 "$oracle/direct_main.go.in" "$w/godirect/cmd/main.go"
(cd "$w/godirect"; go run -buildvcs=false "$goflag" ./cmd) >"$w/go-direct.out"
printf '%s\n' panic panic ff800041 0c 80 ff8000 0041 >"$w/direct.expected"
cmp "$w/go-direct.out" "$w/direct.expected"
echo 'Go: unmodified original TestSliceReader; 2,558 scripts spanning 35,662 operations, plus retained string and seven stand-alone copy probes'
(cd "$d"; go build -buildvcs=false -trimpath -o "$w/compiler" .)
trans() {
 "$w/compiler" translate --source "$w/$1" --package "$2" --append-profile "$profile" --out "$w/$3"
}
trans go "./$p" rust
trans go "./$p" repeat
diff -ru "$w/rust" "$w/repeat"
diff -ru --exclude=target "$d/generated/slicereader" "$w/rust"
pin "$w/go/$p"
python3 - "$w/rust" "$w/go" "$p" <<'PY'
from pathlib import Path
import hashlib, json, re, sys
base,gos=map(Path,sys.argv[1:3])
p=Path(sys.argv[3])
records=json.loads((base/'go2rust-manifest.json').read_text())['files']
files={'slicereader.go':'production','slr_test.go':'test'}
assert len(records)==len(files)
for record in records:
    f=Path(record['go'])
    assert f.parent==p and record['role']==files[f.name]
    assert record['sha256']==hashlib.sha256((gos/f).read_bytes()).hexdigest()
    assert record['rust']==str(Path('src/ported')/f.with_suffix('.rs'))
    assert (base/record['rust']).stat().st_size>0
assert not list(base.rglob('*.go'))
for f in base.rglob('*.rs'):
    assert not re.search(r'\bunsafe\s*(?:\{|fn|impl|extern)|from_raw_parts|\btransmute\b', f.read_text()),f
m=json.loads((base/'go2rust-borrowed-string.json').read_text())
assert m['rust_behavior']=='owned byte snapshot' and m['rust_unsafe'] is False
assert 'immutable' in m['go_precondition']
PY
trans godirect ./direct direct
attach_driver() {
 local pkg
 pkg=$(sed -n 's/^pub mod \(p_[a-f0-9]*\);$/\1/p' "$w/$1/src/lib.rs")
 test -n "$pkg"
 mkdir -p "$w/$1/src/bin"
 sed "s/PACKAGE as p/$pkg as p/" "$oracle/$2.rs" >"$w/$1/src/bin/oracle.rs"
}
attach_driver rust rust
attach_driver direct direct
tool=$(rustc --print sysroot)/bin
mkdir "$w/rust-tools"
for c in cargo rustc rustdoc;do ln -s "$tool/$c" "$w/rust-tools/$c";done
for c in ar as cc gcc ld;do ln -s "$(command -v "$c")" "$w/rust-tools/$c";done
! PATH="$w/rust-tools" command -v go
mv "$w/go" "$w/go-source"
mv "$w/godirect" "$w/godirect-source"
cargo_clean() { PATH="$w/rust-tools" "$tool/cargo" "$@"; }
run_clean() { (cd "$w/empty";env -i PATH="$w/empty" "$@"); }
for mode in debug release;do
 flags=();if [[ "$mode" = release ]];then flags=(--release);fi
 cargo_clean test --offline --locked "${flags[@]}" --lib --manifest-path "$w/rust/Cargo.toml" --no-run --message-format=json >"$w/tests.json"
 binary=$(python3 - "$w/tests.json" <<'PY'
import json,sys
rows=[json.loads(line) for line in open(sys.argv[1])]
bins=[x["executable"] for x in rows if x.get("executable") and x.get("profile",{}).get("test")]
assert len(bins)==1,bins
print(bins[0])
PY
)
 run_clean "$binary" --list >"$w/test-list"
 test "$(grep -c "::g_TestSliceReader: test" "$w/test-list")" -eq 1
 run_clean "$binary" --test-threads=1
 cargo_clean build --offline --locked "${flags[@]}" --manifest-path "$w/rust/Cargo.toml" --bin oracle
 run_clean "$w/rust/target/$mode/oracle" <"$w/in" >"$w/result-$mode"
 cmp "$w/go.out" "$w/result-$mode"
 cargo_clean build --offline --locked "${flags[@]}" --manifest-path "$w/direct/Cargo.toml" --bin oracle
 run_clean "$w/direct/target/$mode/oracle" >"$w/result-direct-$mode"
 cmp "$w/go-direct.out" "$w/result-direct-$mode"
done
# Rust mutations of the direct emitted function only; neither driver changes.
f=src/ported/direct/copy.rs
cp "$w/direct/$f" "$w/pristine-copy.rs"
for mutation in no_index_trap lossy_bytes;do
 python3 - "$w/pristine-copy.rs" "$w/direct/$f" "$mutation" <<'PY'
from pathlib import Path
import re,sys
s=Path(sys.argv[1]).read_text()
if sys.argv[3] == 'no_index_trap':
    s,n=re.subn(r'assert!\(_g_bs.len\(\) != 0, "slice index out of range"\);','',s)
else:
    s,n=re.subn(r'_g_bs\.with_values\(crate::go_string::Str::new\)',
             '_g_bs.with_values(|view| crate::go_string::Str::new(String::from_utf8_lossy(view).as_bytes()))',s)
assert n==1,sys.argv[3]
Path(sys.argv[2]).write_text(s)
PY
 cargo_clean build --offline --locked --manifest-path "$w/direct/Cargo.toml" --bin oracle
 run_clean "$w/direct/target/debug/oracle" >"$w/$mutation.out"
done
cp "$w/pristine-copy.rs" "$w/direct/$f"
python3 - "$w/go-direct.out" "$w/no_index_trap.out" "$w/lossy_bytes.out" <<'PY'
from pathlib import Path
import sys
ref,bug1,bug2=(Path(x).read_text().splitlines() for x in sys.argv[1:])
assert len(ref)==len(bug1)==len(bug2)==7
assert [i for i,(x,y) in enumerate(zip(ref,bug1)) if x!=y]==[0,1]
assert [i for i,(x,y) in enumerate(zip(ref,bug2)) if x!=y]==[2,4,5]
print('Negative controls: raw-index trap omissions detected on 2 inputs; lossy byte conversion detected on 3 inputs')
PY
python3 "$oracle/reject.py" "$w/refusal"
for rejected in "$w/refusal/"*;do
 (cd "$rejected";go test -buildvcs=false -run '^$' -count=1 .) >"$w/go-refusal"
 reason="$w/refuse-$(basename "$rejected").log"
 if "$w/compiler" translate --source "$rejected" --package . --out "$rejected-output" >"$reason" 2>&1;then
  echo "unexpectedly admitted $(basename "$rejected")" >&2;exit 1
 fi
 grep -q 'unsafe' "$reason"
 test ! -e "$rejected-output"
done
echo 'PASS: original Go source/test mapped byte-for-byte; Rust debug/release matched all 2,559 API result rows, seven safe-copy probes, both defect controls, and refused seven genuine Go unsafe extensions'
