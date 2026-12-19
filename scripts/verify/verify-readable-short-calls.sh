#!/usr/bin/env bash
set -euo pipefail
[[ $# == 3 ]] || { echo "usage: $0 BASELINE CANDIDATE NEW_OUTPUT" >&2; exit 2; }
root=$(cd "$(dirname "$0")/../..";pwd -P)
base=$(realpath -e "$1"); candidate=$(realpath -e "$2")
mkdir "$3"; out=$(realpath "$3")
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir "$w"/{tools,home}
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local GOTELEMETRY=off
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
[[ $(rustc --version|awk '{print $2}') == 1.93.1 ]]
for exe in "$base" "$candidate"; do
  [[ $(go version -m "$exe" | sed -n '1s/.*[[:space:]]//p') == go1.26.3 ]]
done
cp -R "$root/oracle/readable-short-calls/module" "$w/source-a"
cp -R "$root/oracle/readable-short-calls/module" "$w/source-b"
(cd "$w/source-a"; go test -buildvcs=false -count=1 -v ./primes) >"$out/original-go.txt"
emit() {
  local exe=$1 source=$2 output=$3
  shift 3
  "$exe" translate --source "$source" --package ./primes --tests include --postprocess none --out "$output" "$@"
}
emit "$base" "$w/source-a" "$w/legacy-before"
emit "$candidate" "$w/source-a" "$out/legacy"
emit "$candidate" "$w/source-b" "$w/legacy-repeat" --rust-layout legacy
diff -rq "$w/legacy-before" "$out/legacy"
diff -rq "$out/legacy" "$w/legacy-repeat"
emit "$base" "$w/source-a" "$out/readable-before" --rust-layout readable
emit "$candidate" "$w/source-a" "$out/readable" --rust-layout readable
emit "$candidate" "$w/source-b" "$w/readable-repeat" --rust-layout readable
diff -rq "$out/readable" "$w/readable-repeat"
cmp "$out/readable-before/go2rust-manifest.json" "$out/readable/go2rust-manifest.json"
cmp "$out/readable-before/go2rust-rust-layout.json" "$out/readable/go2rust-rust-layout.json"
python3 -I -B - "$out" <<'PY'
from pathlib import Path
import json
import re
import sys
if not __debug__:
    raise SystemExit("Python assertions are required")
out=Path(sys.argv[1])
a,b=out/"readable-before",out/"readable"
def inventory(root): return {f.relative_to(root) for f in root.rglob("*") if f.is_file()}
assert inventory(a)==inventory(b)
prefix=Path("src/ported/primes")
changed={p for p in inventory(a) if (a/p).read_bytes()!=(b/p).read_bytes()}
required={prefix/"primes_test.rs",prefix/"checks.rs",prefix/"sibling_test.rs"}
assert required <= changed and all(path.parts[:2] == ("src", "ported") for path in changed),changed
always=(b/prefix/"collision_test.rs").read_text()
external=(b/prefix/"external_test.rs").read_text()
short=(b/prefix/"primes_test.rs").read_text()
before=(a/prefix/"primes_test.rs").read_text()
checks=(b/prefix/"checks.rs").read_text()
assert "crate::primes::is_prime" not in short and short.count("is_prime(")==6
assert "use super::is_prime;" in short
assert "use super::private_witness;" in (b/prefix/"sibling_test.rs").read_text()
assert "use super::{is_prime, z_bound};" in checks and "z_bound(n)" in checks
assert "crate::primes::is_prime" in always and "use super::is_prime" not in always
assert re.search(r"let mut is_prime_[a-f0-9]+: bool",always)
assert not re.search(r"(?m)^use super::",external)
assert all(f"crate::{p}::{f}(" in external for p,f in
           (("primes","public_prime"),("primes","cross_check"),("primes","only_in_test"),("auxjudge","score")))
rows=json.loads((b/"go2rust-rust-layout.json").read_bytes())["symbols"]
assert {x["go_name"] for x in rows if x["go_name"].startswith("Test")} == {
    "TestBelowTwo", "TestSiblingHelper","TestImportAliasAndLocal","TestExternalOwner"
}
r=next(x for x in before.splitlines() if "crate::primes::is_prime((-7i64))" in x)
s=next(x for x in short.splitlines() if "is_prime(-7) || is_prime(0) || is_prime(1)" in x)
assert "crate::" not in s and "-7" in r
print("before:", r.strip()); print("after:", s.strip())
PY
rm -rf -- "$w/source-a" "$w/source-b"
sys=$(rustc --print sysroot)/bin
for t in cargo rustc rustdoc; do ln -s "$sys/$t" "$w/tools/$t"; done
for t in cc gcc ar as ld; do ln -s "$(realpath -e "$(command -v "$t")")" "$w/tools/$t"; done
! PATH="$w/tools" command -v go
for layout in legacy readable-before readable;do
 for mode in debug release;do
  flags=(); [[ $mode == debug ]] || flags+=(--release)
  env -i PATH="$w/tools" HOME="$w/home" CARGO_HOME="$w/home/cargo" CARGO_TARGET_DIR="$w/target-$layout" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings RUSTDOCFLAGS=-Awarnings \
    "$w/tools/cargo" test --offline --locked --manifest-path "$out/$layout/Cargo.toml" "${flags[@]}" >"$out/$layout-$mode.txt"
 done
done
python3 -I -B - "$out" <<'PY'
import re,sys,json
from pathlib import Path
if not __debug__:
    raise SystemExit("Python assertions are required")
p=Path(sys.argv[1])
go=set(re.findall(r"^--- PASS: (Test\w+) ",(p/"original-go.txt").read_text(),re.M))
assert len(go)==4,go
native=json.loads((p/"readable"/"go2rust-rust-layout.json").read_bytes())["symbols"]
spellings={row["rust_name"]:row["go_name"] for row in native if row["go_name"] in go}
for layout in ("legacy","readable-before","readable"):
    for profile in ("debug","release"):
        raw=(p/f"{layout}-{profile}.txt").read_text()
        roots=re.findall(r"^test \S+::([A-Za-z_0-9]+) \.\.\. ok$",raw,re.M)
        got={n.removeprefix("g_") if layout=="legacy" else spellings[n] for n in roots}
        assert len(roots)==4 and got==go,(layout,profile,raw)
print("PASS: all four original Go test roots matched in both native Rust profiles and layouts")
PY
