#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d)
if [[ ${ASCII85_KEEP_TMP:-0} == 1 ]];then
 printf 'Retaining replay directory: %s\n' "$w"
else
 trap 'rm -rf "$w"' EXIT
fi
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
unset CARGO_TARGET_DIR
test "$(go env GOVERSION GOOS GOARCH | paste -sd /)" = go1.26.3/linux/amd64
p=encoding/ascii85
goflag=-gcflags=all=-d=variablemakethreshold=0
profile=go1.26.3-linux-amd64-v1-heap
pin() { (cd "$1";printf '%s\n' \
 '59f9d6933aec45b8c7ed5bbe760c15c2f340ae6802a799788e24159fb8ecb342  ascii85.go' \
 'fc95f73a46b89b1131d490b035c2320d3b79c50063b0e49303850756b5c8b282  ascii85_test.go' | sha256sum -c); }
pin "$(go env GOROOT)/src/$p"
pin "$d/upstream/go-ascii85"
mkdir -p "$w/go/$p" "$w/empty"
printf 'module example.org/ascii85-replay\ngo 1.26.0\n' >"$w/go/go.mod"
install -m0644 "$d/upstream/go-ascii85/"*.go "$w/go/$p/"
(cd "$w/go";go test -buildvcs=false "$goflag" -count=1 -v "./$p") >"$w/go-stock"
grep -E '^func Test[A-Za-z]+\(' "$w/go/$p/ascii85_test.go" | sed -E 's/^func ([^(]+).*/\1/' | LC_ALL=C sort >"$w/names"
test "$(wc -l <"$w/names")" -eq 9
sed -n -E 's/^--- PASS: (Test[A-Za-z]+).*/\1/p' "$w/go-stock" | LC_ALL=C sort >"$w/passed"
cmp "$w/names" "$w/passed"
for domain in direct stream corrupt;do
 mkdir -p "$w/go/cmd/$domain"
 install -m0644 "$d/oracle/ascii85-$domain/main.go.in" "$w/go/cmd/$domain/main.go"
 (cd "$w/go";go build -buildvcs=false "$goflag" -o "$w/go-$domain" "./cmd/$domain")
done
python3 "$d/oracle/ascii85-direct/cases.py" >"$w/direct.in"
"$w/go-direct" <"$w/direct.in" >"$w/direct.expected"
"$w/go-stream" >"$w/stream.expected"
"$w/go-corrupt" >"$w/corrupt.expected"
test "$(wc -l <"$w/direct.expected")" -eq 25584
test "$(grep -c '^ok ' "$w/stream.expected")" -eq 1152
test "$(grep -c '^fault ' "$w/stream.expected")" -eq 36
test "$(wc -l <"$w/corrupt.expected")" -eq 396
printf '%s\n' '6ad82e8920d1246865c37184cde7de1e25aa0330513b1699bdccdd18992dcb8c  direct.expected' | (cd "$w";sha256sum -c)
echo 'Go: 9 original tests, 25,584 direct records, 1,152 stream traces + 36 partial-write faults, 396 malformed/whitespace read cases'
(cd "$d";go build -buildvcs=false -trimpath -o "$w/compiler" .)
for out in rust repeat;do
 "$w/compiler" translate --source "$w/go" --package "./$p" --append-profile "$profile" --out "$w/$out"
done
diff -ru "$w/rust" "$w/repeat"
diff -ru --exclude=target "$d/generated/ascii85" "$w/rust"
pin "$w/go/$p"
pkg=$(python3 - "$w/rust" "$w/go" "$p" <<'PY'
from pathlib import Path
import hashlib,json,sys
r,g,p=map(Path,sys.argv[1:])
records=json.loads((r/'go2rust-manifest.json').read_text())['files']
expected={'ascii85.go':'production','ascii85_test.go':'test'}
assert len(records)==len(expected)
for x in records:
    f=Path(x['go'])
    assert f.parent==p and x['role']==expected[f.name]
    assert x['sha256']==hashlib.sha256((g/f).read_bytes()).hexdigest()
    assert x['rust']==str(Path('src/ported')/f.with_suffix('.rs'))
    assert (r/x['rust']).stat().st_size>0
assert not list(r.rglob('*.go'))
print('p_'+hashlib.sha256(records[0]['package'].encode()).hexdigest()[:16])
PY
)
mkdir "$w/rust/src/bin"
for domain in direct stream corrupt;do
 sed "s/PACKAGE as [ap]/$pkg as $(if [[ $domain == direct ]];then echo a;else echo p;fi)/" \
  "$d/oracle/ascii85-$domain/main.rs" >"$w/rust/src/bin/$domain.rs"
done
tool=$(rustc --print sysroot)/bin
mkdir "$w/rust-tools"
for c in cargo rustc rustdoc;do ln -s "$tool/$c" "$w/rust-tools/$c";done
for c in ar as cc gcc ld;do ln -s "$(command -v "$c")" "$w/rust-tools/$c";done
! PATH="$w/rust-tools" command -v go
mv "$w/go" "$w/go-source"
cargo_clean() { PATH="$w/rust-tools" "$tool/cargo" "$@"; }
run_clean() { (cd "$w/empty";env -i PATH="$w/empty" "$@"); }
build_test() {
 cargo_clean test --offline --locked --lib --no-run --message-format=json "${flags[@]}" --manifest-path "$w/$1/Cargo.toml" >"$w/test.json"
 python3 - "$w/test.json" <<'PY'
import json,sys
rows=[json.loads(line) for line in open(sys.argv[1])]
bins=[x["executable"] for x in rows if x.get("executable") and x.get("profile",{}).get("test")]
assert len(bins)==1,bins
print(bins[0])
PY
}
for mode in debug release;do
 flags=();if [[ $mode == release ]];then flags=(--release);fi
 binary=$(build_test rust)
 run_clean "$binary" --list | sed -n -E 's/.*::g_(Test[A-Za-z]+): test$/\1/p' | LC_ALL=C sort >"$w/seen"
 cmp "$w/names" "$w/seen"
 run_clean "$binary" --test-threads=1
 cargo_clean build --offline --locked "${flags[@]}" --manifest-path "$w/rust/Cargo.toml" --bins
 run_clean "$w/rust/target/$mode/direct" <"$w/direct.in" >"$w/$mode.direct"
 run_clean "$w/rust/target/$mode/stream" >"$w/$mode.stream"
 run_clean "$w/rust/target/$mode/corrupt" >"$w/$mode.corrupt"
 for domain in direct stream corrupt;do cmp "$w/$domain.expected" "$w/$mode.$domain";done
done
# Bug 1: wrong zero block shorthand. The actual original test must fail.
f="$w/repeat/src/ported/$p/ascii85.rs"
cp "$f" "$w/stock-code.rs"
python3 - "$f" <<'PY'
from pathlib import Path
import sys
f=Path(sys.argv[1]);s=f.read_text()
encoder,sep,tail=s.partition("pub fn g_MaxEncodedLen")
assert sep and encoder.count("122u8")==1
f.write_text(encoder.replace("122u8","121u8")+sep+tail)
PY
flags=()
binary=$(build_test repeat)
if run_clean "$binary" --test-threads=1 >"$w/broken-zero.log" 2>&1;then exit 1;fi
grep -Fq '7 passed; 2 failed' "$w/broken-zero.log"
grep -Eq '^    p_[a-f0-9:]+::f_[a-f0-9]+::g_TestEncode$' "$w/broken-zero.log"
grep -Eq '^    p_[a-f0-9:]+::f_[a-f0-9]+::g_TestEncoder$' "$w/broken-zero.log"
# Bug 2: preserving error text/type but recording the wrong byte offset.
cp "$w/stock-code.rs" "$f"
mkdir "$w/repeat/src/bin"
cp "$w/rust/src/bin/direct.rs" "$w/repeat/src/bin/direct.rs"
python3 - "$f" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
old="crate::go_error::new_int(0, (g_i as i64))"
assert s.count(old)==1
p.write_text(s.replace(old,"crate::go_error::new_int(0, g_i.wrapping_add(1))"))
PY
cargo_clean build --offline --locked --manifest-path "$w/repeat/Cargo.toml" --bin direct
run_clean "$w/repeat/target/debug/direct" <"$w/direct.in" >"$w/broken-offset.out"
python3 - "$w/direct.in" "$w/direct.expected" "$w/broken-offset.out" <<'PY'
from pathlib import Path
import sys
inputs,ref,bad=[Path(p).read_text().splitlines() for p in sys.argv[1:]]
assert len(inputs)==len(ref)==len(bad)==25584
count=0
for line,x,y in zip(inputs,ref,bad):
    if x==y:
        continue
    assert line.startswith('D ')
    xx, xb=x.split(';'); yy, yb=y.split(';')
    xn,xu,xi,xe=xx.split('/'); yn,yu,yi,ye=yy.split('/')
    assert (xn,xu,xb)==(yn,yu,yb)
    assert int(yi)==int(xi)+1
    assert xe != ye
    count+=1
assert count
print(f'Wrong zero-block shorthand failed stock tests; wrong corrupt byte offset caught in {count} direct cases')
PY
sha256sum "$w/"*.expected
echo 'PASS: both untouched ASCII85 files mapped, 9 original tests and 27,168 independent matched records per native profile, and two emitted-code faults detected'
