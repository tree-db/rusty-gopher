#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d)
if [[ ${SAFERIO_KEEP_TMP:-0} == 1 ]];then
 printf 'Retaining replay directory: %s\n' "$w"
else
 trap 'rm -rf "$w"' EXIT
fi
unset CARGO_TARGET_DIR
export GOWORK=off GOFLAGS= GOAMD64=v1 GOTOOLCHAIN=local GOPROXY=off
go_flag=-gcflags=all=-d=variablemakethreshold=0
mode=${1:---full}
case "$mode" in
 --full|--fresh|--oracle-only) ;;
 *) echo "usage: $0 [--full|--fresh|--oracle-only]" >&2; exit 2 ;;
esac
test "$(go env GOVERSION GOOS GOARCH | paste -sd /)" = go1.26.3/linux/amd64
p=internal/saferio
pin() { (cd "$1"; printf '%s\n' \
 'efadc03e4126b93f9924cd2d3f70019387bd2945a86657bc6663207d0c8cebc1  io.go' \
 'fd8ef61c3fee260343e153aec264d64c8b47bb16a835c26f811b03c503fb0e35  io_test.go' | sha256sum -c); }
pin "$(go env GOROOT)/src/$p"
pin "$d/upstream/go-saferio"
mkdir -p "$w/go/$p" "$w/go/cmd/probe" "$w/empty"
printf 'module example.org/saferio-replay\ngo 1.26.0\n' >"$w/go/go.mod"
install -m0644 "$d/upstream/go-saferio/io.go" "$d/upstream/go-saferio/io_test.go" "$w/go/$p/"
install -m0644 "$d/oracle/saferio/go.go.in" "$w/go/cmd/probe/main.go"
(cd "$w/go"; go test -buildvcs=false "$go_flag" -count=1 -v "./$p") >"$w/go-test"
for name_count in ReadData:6 ReadDataAt:4 SliceCap:4;do
 name=${name_count%:*}
 test "$(grep -c "^    --- PASS: Test$name/" "$w/go-test")" -eq "${name_count#*:}"
done
(cd "$w/go"; go build -buildvcs=false "$go_flag" -o "$w/go-run" ./cmd/probe)
python3 "$d/oracle/saferio/cases.py" >"$w/in"
"$w/go-run" <"$w/in" >"$w/go.out"
test "$(wc -l <"$w/go.out")" -eq 6644
# Same pinned Go package, with a separate fixture calling the generic function
# for more ABI shapes than the three concrete instantiations in stock tests.
cp -R "$w/go" "$w/go-abi"
install -m0644 "$d/oracle/saferio/layout.go.in" "$w/go-abi/$p/qa_layout.go"
install -m0644 "$d/oracle/saferio/abi.go.in" "$w/go-abi/cmd/probe/main.go"
(cd "$w/go-abi"; go build -buildvcs=false "$go_flag" -o "$w/go-abi-run" ./cmd/probe)
python3 "$d/oracle/saferio/cases.py" --abi >"$w/abi.in"
"$w/go-abi-run" <"$w/abi.in" >"$w/go-abi.out"
test "$(wc -l <"$w/go-abi.out")" -eq 267
pin "$w/go/$p"
pin "$w/go-abi/$p"
echo "Go: all 14 stock subtests; 6,644 oracle records and 267 separately compiled ABI records"
printf '%s\n' \
 '10d8a001e8144d78ecb400681e872c456fdc4b90f957b5e9fe4f503fb9685838  go.out' \
 '5d6cf5ebbb703cae2d2fa4a2c81eea9ac3bd2d12834d84c26929535ad6b583e7  go-abi.out' | (cd "$w";sha256sum -c)
if [[ $mode == --oracle-only ]];then exit 0;fi
(cd "$d"; go build -buildvcs=false -trimpath -o "$w/rusty" .)
translate() {
 "$w/rusty" translate --source "$w/$1" --package "./$p" \
    --append-profile go1.26.3-linux-amd64-v1-heap --out "$w/$2"
}
translate go rust
translate go repeat
diff -ru "$w/rust" "$w/repeat"
mv "$w/repeat" "$w/stock-snapshot"
if [[ $mode == --full ]];then
 diff -ru --exclude=target "$d/generated/saferio" "$w/rust"
fi
translate go-abi abi
python3 - "$w/rust" "$w/go" "$w/abi" "$w/go-abi" <<'PY'
from pathlib import Path
import hashlib, json, sys
p = Path("internal/saferio")
for root, source, abi in ((Path(sys.argv[1]), Path(sys.argv[2]), False),
                          (Path(sys.argv[3]), Path(sys.argv[4]), True)):
    records = json.loads((root/"go2rust-manifest.json").read_text())["files"]
    expected={"io.go":"production","io_test.go":"test"}
    if abi:
        expected["qa_layout.go"] = "production"
    assert len(records)==len(expected)
    for record in records:
        f=Path(record["go"])
        assert f.parent==p and record["role"]==expected[f.name]
        assert record["sha256"]==hashlib.sha256((source/f).read_bytes()).hexdigest()
        assert record["rust"]==str(Path("src/ported")/f.with_suffix(".rs"))
        assert (root/record["rust"]).stat().st_size>0
    assert not list(root.rglob("*.go"))
PY
attach_driver() {
 local pkg
 pkg=$(sed -n 's/^pub mod \(p_[a-f0-9]*\);$/\1/p' "$w/$1/src/lib.rs")
 test -n "$pkg"
 mkdir -p "$w/$1/src/bin"
 sed "s/PACKAGE as p/$pkg as p/" "$d/oracle/saferio/$2.rs" >"$w/$1/src/bin/oracle.rs"
}
attach_driver rust rust
attach_driver abi abi
# Compile the crates with a deliberately Go-free tool PATH, then run binaries
# with an empty environment/PATH and the Go source directory unavailable.
tool=$(rustc --print sysroot)/bin
mkdir "$w/rust-tools"
for c in cargo rustc rustdoc;do
 ln -s "$tool/$c" "$w/rust-tools/$c"
done
for c in ar as cc gcc ld;do
 ln -s "$(command -v "$c")" "$w/rust-tools/$c"
done
! PATH="$w/rust-tools" command -v go
mv "$w/go" "$w/go-source"
mv "$w/go-abi" "$w/go-abi-source"
cargo_clean() { PATH="$w/rust-tools" "$tool/cargo" "$@"; }
run_clean() { (cd "$w/empty"; env -i PATH="$w/empty" "$@"); }
build_tests() {
 cargo_clean test --offline --locked --lib --no-run --message-format=json "${flags[@]}" --manifest-path "$w/$1/Cargo.toml" >"$w/build.json"
 python3 - "$w/build.json" <<'PY'
import json,sys
rows=[json.loads(line) for line in open(sys.argv[1])]
bins=[x["executable"] for x in rows if x.get("executable") and x.get("profile",{}).get("test")]
assert len(bins)==1,bins
print(bins[0])
PY
}
for profile in debug release;do
 flags=(); if [[ $profile == release ]];then flags=(--release);fi
 cargo_clean build --offline --locked "${flags[@]}" --manifest-path "$w/rust/Cargo.toml" --bin oracle
 run_clean "$w/rust/target/$profile/oracle" <"$w/in" >"$w/rust.$profile.out"
 cmp "$w/go.out" "$w/rust.$profile.out"
 cargo_clean build --offline --locked "${flags[@]}" --manifest-path "$w/abi/Cargo.toml" --bin oracle
 run_clean "$w/abi/target/$profile/oracle" <"$w/abi.in" >"$w/rust-abi.$profile.out"
 cmp "$w/go-abi.out" "$w/rust-abi.$profile.out"
 binary=$(build_tests rust)
 run_clean "$binary" --list >"$w/list"
 for name in ReadData ReadDataAt SliceCap;do test "$(grep -c "::g_Test$name: test" "$w/list")" -eq 1;done
 run_clean "$binary" --test-threads=1
done
# Two negative controls against emitted implementation, not the Go source or
# the observations. Each affects a feature the independent oracle is meant to
# distinguish: a ReadFull temporary that silently loses caller writes, and
# turning a non-EOF error whose text is "EOF" into the real EOF sentinel.
cp -R "$w/stock-snapshot" "$w/negative-control"
attach_driver negative-control rust
awk '$1=="F"' "$w/in" >"$w/full.in"
awk '$0~/^F;/' "$w/go.out" >"$w/full.out"
cp "$w/negative-control/src/go_io.rs" "$w/go_io.rs"
for mutant in lost_write false_eof; do
 python3 - "$w/go_io.rs" "$w/negative-control/src/go_io.rs" "$mutant" <<'PY_MUTATION'
from pathlib import Path
import sys
stock=Path(sys.argv[1]).read_text()
if sys.argv[3]=="lost_write":
    old='r.read(window)'
    new='r.read(Slice::make(window.len() as usize, Some(window.cap() as usize)))'
else:
    old='Rc::ptr_eq(e, err)'
    new='e.as_ref() == err.as_ref()'
assert stock.count(old)==1,(sys.argv[3],old)
Path(sys.argv[2]).write_text(stock.replace(old,new))
PY_MUTATION
 cargo_clean build --offline --locked --manifest-path "$w/negative-control/Cargo.toml" --bin oracle
 run_clean "$w/negative-control/target/debug/oracle" <"$w/full.in" >"$w/$mutant.out"
done
python3 - "$w/full.in" "$w/full.out" "$w/lost_write.out" "$w/false_eof.out" <<'PY_NEGATIVE'
import sys
inputs, ref, lost, false = [open(f).read().splitlines() for f in sys.argv[1:]]
assert len(inputs)==len(ref)==len(lost)==len(false)==577
for bad, mode in [(lost, "lost_write"), (false, "false_eof")]:
    differences=[(i,r,b) for i,r,b in zip(inputs,ref,bad) if r!=b]
    assert differences,mode
    if mode=="lost_write":
        # The count/status and complete call trace are the same. Only the
        # byte buffer check should notice the lost writes.
        assert all(r.split(":false/")[0]==b.split(":false/")[0] and
                   r.split(";")[-1]==b.split(";")[-1] for _,r,b in differences)
    else:
        assert all(" lookalike " in i and ":X454f46:" in r and ":U:" in b
                   for i,r,b in differences)
    print(f"Negative control {mode}: observed {len(differences)} changed records")
PY_NEGATIVE

# Only a throwaway mutant of the test file gains VISITED failures, never the
# acceptance input. Verify all 14 real closures execute and report with both
# test engines; three wrapper test names alone don't prove subtests ran.
mv "$w/go-source" "$w/go"
pin "$w/go/$p"
python3 - "$w/go/$p/io_test.go" <<'PY'
import pathlib,re,sys
f=pathlib.Path(sys.argv[1]); s=f.read_text()
for name,num in (("TestReadData",6),("TestReadDataAt",4),("TestSliceCap",4)):
    start=s.index("func "+name+"(")
    stop=s.find("\nfunc Test",start+1)
    if stop==-1:
        stop=len(s)
    body,count=re.subn(r't\.Run\("([a-zA-Z-]+)", func\(t \*testing\.T\) \{',
                       lambda m:m[0]+'\n\tt.Errorf("VISITED-'+name+'/'+m[1]+'")',
                       s[start:stop])
    assert count==num,(name,count)
    s=s[:start]+body+s[stop:]
f.write_text(s)
PY
if (cd "$w/go";go test -buildvcs=false "$go_flag" -count=1 -v "./$p") >"$w/bad-go" 2>&1;then exit 1;fi
grep -oE 'VISITED-Test[A-Za-z]+/[A-Za-z-]+' "$w/bad-go" | LC_ALL=C sort >"$w/markers"
test "$(wc -l <"$w/markers")" -eq 14
test "$(sort -u "$w/markers" | wc -l)" -eq 14
translate go mutant
for profile in debug release;do
 flags=(); if [[ $profile == release ]];then flags=(--release);fi
 binary=$(build_tests mutant)
 if run_clean "$binary" --test-threads=1 --nocapture >"$w/bad-rust" 2>&1;then exit 1;fi
 grep -oE 'VISITED-Test[A-Za-z]+/[A-Za-z-]+' "$w/bad-rust" | LC_ALL=C sort >"$w/seen"
 cmp "$w/markers" "$w/seen"
 grep -Fq '0 passed; 3 failed' "$w/bad-rust"
done
echo 'PASS: unchanged source and tests mapped 1:1; 6,911 Go/Rust matches in both profiles without Go; all 14 callbacks individually witnessed'
