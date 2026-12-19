#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
unset CARGO_TARGET_DIR
export GOWORK=off GOFLAGS= GOAMD64=v1 GOTOOLCHAIN=local GOPROXY=off
mode=${1:---full}
case "$mode" in
 --full|--production|--oracle-only) ;;
 *) echo "usage: $0 [--full|--production|--oracle-only]" >&2; exit 2 ;;
esac
test "$(go env GOVERSION GOOS GOARCH | paste -sd /)" = go1.26.3/linux/amd64
pin() { (cd "$1"; printf '%s\n' \
 'f93bc428b4c69cfcba69715e98e83d984bc897aae9074c55f27c88dc9b118ac7  quoted.go' \
 '1c063364abf77440135e765977d79674c1460f98d650f62274509eb22cc8a2d2  quoted_test.go' | sha256sum -c); }
p=cmd/internal/quoted
pin "$(go env GOROOT)/src/$p"
pin "$d/upstream/go-quoted"
go_flag=-gcflags=all=-d=variablemakethreshold=0
go test -buildvcs=false "$go_flag" -count=1 -v "$p" >"$w/tests"
test "$(grep -c '^    --- PASS: TestSplit/' "$w/tests")" -eq 15
test "$(grep -c '^    --- PASS: TestJoin/' "$w/tests")" -eq 7
mkdir -p "$w/go/$p" "$w/go/cmd/probe" "$w/empty"
printf 'module example.org/quoted-replay\ngo 1.26.0\n' >"$w/go/go.mod"
install -m0644 "$d/upstream/go-quoted/quoted.go" "$d/upstream/go-quoted/quoted_test.go" "$w/go/$p/"
install -m0644 "$d/oracle/quoted/go.go" "$w/go/cmd/probe/main.go"
(cd "$w/go"; go build -buildvcs=false "$go_flag" -o "$w/go-run" ./cmd/probe)
python3 "$d/oracle/quoted/cases.py" >"$w/in"
"$w/go-run" <"$w/in" >"$w/go.out"
test "$(wc -l <"$w/go.out")" -eq 19155
echo "Go: 15 Split + 7 Join subtests and 19,155 independent oracle records"
echo "8509cc274a5b0a156a63da37fbfac5ee8c883aa01bb0187b4abd625c6f94dacb  $w/go.out" | sha256sum -c
if [[ $mode == --oracle-only ]]; then exit 0; fi
(cd "$d"; go build -buildvcs=false -trimpath -o "$w/rusty" .)
translate() {
 "$w/rusty" translate --source "$w/go" --package "./$p" --append-profile go1.26.3-linux-amd64-v1-heap --out "$w/$1" --tests "$2"
}
tests=include; snapshot=quoted
if [[ "$mode" == --production ]]; then tests=omit; snapshot=quoted-production; fi
for dest in rust repeat;do translate "$dest" "$tests"; done
diff -ru "$w/rust" "$w/repeat"
if [[ $tests == include || -d "$d/generated/$snapshot" ]];then
 diff -ru --exclude=target "$d/generated/$snapshot" "$w/rust"
fi
pin "$w/go/$p"
python3 - "$w/rust" "$w/go" "$tests" <<'PY'
from pathlib import Path
import hashlib, json, sys
root,go = map(Path,sys.argv[1:3])
p=Path("cmd/internal/quoted")
records=json.loads((root/"go2rust-manifest.json").read_text())["files"]
expected={"quoted.go":"production"}
if sys.argv[3]=="include": expected["quoted_test.go"]="test"
assert len(records)==len(expected)
for r in records:
    file=Path(r["go"])
    assert file.parent==p and r["role"]==expected[file.name]
    assert r["sha256"]==hashlib.sha256((go/file).read_bytes()).hexdigest()
    assert r["rust"]==str(Path("src/ported")/file.with_suffix(".rs"))
    assert (root/r["rust"]).stat().st_size>0
assert not list(root.rglob("*.go"))
PY
pkg=$(sed -n 's/^pub mod \(p_[a-f0-9]*\);$/\1/p' "$w/rust/src/lib.rs")
test -n "$pkg"
mkdir -p "$w/rust/src/bin"
sed "s/PACKAGE as q/$pkg as q/" "$d/oracle/quoted/rust.rs" >"$w/rust/src/bin/oracle.rs"
# Unpublished test inputs and the stock oracle are no longer needed by the
# generated crate. Run each executable from an empty directory with no tools.
mv "$w/go" "$w/oracle-source"
run_clean() { (cd "$w/empty"; env -i PATH="$w/empty" "$@"); }
build_tests() {
 cargo test --offline --locked --lib --no-run --message-format=json "${flags[@]}" --manifest-path "$w/$1/Cargo.toml" >"$w/build.json"
 python3 - "$w/build.json" <<'PY'
import json,sys
rows=[json.loads(line) for line in open(sys.argv[1])]
bins=[x["executable"] for x in rows if x.get("executable") and x.get("profile",{}).get("test")]
assert len(bins)==1,bins
print(bins[0])
PY
}
for profile in debug release; do
 flags=(); if [[ $profile == release ]];then flags=(--release);fi
 cargo build --offline --locked "${flags[@]}" --manifest-path "$w/rust/Cargo.toml" --bin oracle
 run_clean "$w/rust/target/$profile/oracle" <"$w/in" >"$w/rust.out"
 cmp "$w/go.out" "$w/rust.out"
 if [[ $tests == include ]]; then
  binary=$(build_tests rust)
  run_clean "$binary" --list >"$w/list"
  for name in Split Join;do test "$(grep -c "::g_Test$name: test" "$w/list")" -eq 1;done
  run_clean "$binary" --test-threads=1
 fi
done
# Deliberately break receiver aliasing in the external driver. This must
# alter Flag rows without changing Split, Join, or the nil receiver probes.
sed -i 's/let alias = f.clone();/let alias = Ptr::new(old.clone());/' "$w/rust/src/bin/oracle.rs"
grep -Fq 'let alias = Ptr::new(old.clone());' "$w/rust/src/bin/oracle.rs"
cargo build --offline --locked --manifest-path "$w/rust/Cargo.toml" --bin oracle
run_clean "$w/rust/target/debug/oracle" <"$w/in" >"$w/mutant.out"
python3 - "$w/go.out" "$w/mutant.out" <<'PY'
import sys
a,b=[open(p).read().splitlines() for p in sys.argv[1:]]
assert len(a)==len(b)==19155
diff=[x for x,y in zip(a,b) if x!=y]
assert diff and all(x.startswith("F;-;") for x in diff)
assert len(diff)==sum(x.startswith("F;-;") for x in a)
print("Go/Rust: 19,155 exact records in both modes; detached pointer detected in", len(diff), "Flag.Set successes")
PY
if [[ $tests == omit ]];then
 echo 'PASS: quoted production only; upstream tests ran in Go, not Rust'
 exit 0
fi
# A real implementation mutation, applied only to the freshly regenerated
# second crate, must be detected by both unmodified upstream tests.
sed -i 's/g_c == (32u8)/g_c == (33u8)/' "$w/repeat/src/ported/$p/quoted.rs"
grep -Fq 'g_c == (33u8)' "$w/repeat/src/ported/$p/quoted.rs"
flags=()
binary=$(build_tests repeat)
if run_clean "$binary" --test-threads=1 >"$w/wrong-space" 2>&1;then exit 1;fi
grep -Fq '0 passed; 2 failed' "$w/wrong-space"
echo 'Both unchanged tests reject a space-to-exclamation-mark mutation'

# Instrument only a private mutant of the tests, never the acceptance input.
# Every upstream case must reach its subtest closure, including negative ones.
mv "$w/oracle-source" "$w/go"
python3 - "$w/go/$p/quoted_test.go" <<'PY'
import pathlib,sys
f=pathlib.Path(sys.argv[1]); s=f.read_text()
for name in ("Split","Join"):
    key="got, err := "+name+"("
    assert s.count(key)==1
    s=s.replace(key,'t.Errorf("VISITED-'+name+' %s", test.name)\n            '+key)
f.write_text(s)
PY
if (cd "$w/go";go test -buildvcs=false "$go_flag" -count=1 -v "./$p") >"$w/bad-go" 2>&1;then exit 1;fi
grep -oE 'VISITED-(Split|Join) [a-z_]+' "$w/bad-go" | LC_ALL=C sort >"$w/markers"
test "$(sort -u "$w/markers" | wc -l)" -eq 22
translate mutant include
for profile in debug release;do
 flags=(); if [[ $profile == release ]];then flags=(--release);fi
 binary=$(build_tests mutant)
 if run_clean "$binary" --test-threads=1 --nocapture >"$w/bad-rust" 2>&1;then exit 1;fi
 grep -oE 'VISITED-(Split|Join) [a-z_]+' "$w/bad-rust" | LC_ALL=C sort >"$w/seen"
 cmp "$w/markers" "$w/seen"
 grep -Fq '0 passed; 2 failed' "$w/bad-rust"
done
echo 'PASS: two original tests mapped 1:1; all 22 subtest callbacks individually observed in a failing control'
