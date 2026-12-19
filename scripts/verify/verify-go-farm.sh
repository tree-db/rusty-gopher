#!/usr/bin/env bash
set -euo pipefail
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOENV=off GOWORK=off CGO_ENABLED=0 GOFLAGS= GOAMD64=v1 GOEXPERIMENT= GOPROXY=off GOTOOLCHAIN=local
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0
unset CARGO_TARGET_DIR GOCOMPILEDEBUG GODEBUG
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
sys=$(rustc --print sysroot)/bin
test "$("$sys/rustc" --version | awk '{print $2}')" = 1.93.1
mkdir -p "$w/source" "$w/tools" "$w/home/tmp"
cp -a "$d/upstream/go-farm-3414d57e/." "$w/source/"
(
 cd "$w/source"
 sha256sum -c SHA256SUMS
 while read -r blob filename; do test "$(git hash-object "$filename")" = "$blob"; done <GIT-BLOBS
 GOFLAGS=-tags=purego go list -json . >"$w/go-list"
 GOFLAGS=-tags=purego go test -p 1 -gcflags=all=-d=variablemakethreshold=0 -count=1 -v . >"$w/go-test"
)
test "$(grep -c '^--- PASS: Test' "$w/go-test")" -eq 10
c=${FARM_COMPILER:-"$w/gopher"}
if [[ -z ${FARM_COMPILER:-} ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -gcflags=example.invalid/go2rust/...=-l -o "$c" .)
fi
profile=go1.26.3-linux-amd64-v1-heap-purego
gen(){
 GOFLAGS=-tags=purego "$c" translate --source "$1" --package . --tests unit-examples --test-byte-capacity --prove-closed-byte-windows \
   --append-profile "$profile" --postprocess none --out "$2"
}
gen "$w/source" "$w/rust"
gen "$w/source" "$w/repeat"
diff -rq "$w/rust" "$w/repeat"
diff -rq "$w/rust" "$d/generated/go-farm-3414d57e"
python3 -I - "$w" <<'PY'
import hashlib,json,pathlib,re,sys
w=pathlib.Path(sys.argv[1]);r=w/'rust'
p=json.loads((w/'go-list').read_text())
src=sorted(p['GoFiles']+p['TestGoFiles'])
assert len(p['GoFiles'])==7 and len(p['TestGoFiles'])==2
manifest=json.loads((r/'go2rust-manifest.json').read_text())
assert sorted(row['go'] for row in manifest['files'])==src
for row in manifest['files']:
    assert row['rust']=='src/ported/'+row['go'][:-3]+'.rs'
    assert hashlib.sha256((w/'source'/row['go']).read_bytes()).hexdigest()==row['sha256']
    assert (r/row['rust']).is_file()
selected=json.loads((r/'go2rust-test-selection.json').read_text())
units={x['name'] for x in selected['roots'] if x['kind']=='unit' and x['selected']}
go_units=set(re.findall(r'^--- PASS: (Test\w+)',(w/'go-test').read_text(),re.M))
assert units==go_units and len(units)==10
assert sum(x['kind']=='benchmark' and not x['selected'] for x in selected['roots'])==5
assert len(selected['roots'])==15
cap=json.loads((r/'go2rust-test-byte-capacity.json').read_text())
assert cap['profile']=='go1.26.3-linux-amd64-v1-heap-purego'
assert len(cap['sites'])==9 and all(x['cap_rule']=='zero-copy-classified-length' for x in cap['sites'])
PY
mkdir -p "$w/source/cmd/oracle" "$w/rust/src/bin"
cp "$d/oracle/go-farm/probe.go.in" "$w/source/cmd/oracle/main.go"
(cd "$w/source"; GOFLAGS=-tags=purego go run -p 1 -gcflags=all=-d=variablemakethreshold=0 -buildvcs=false ./cmd/oracle >"$w/expected")
test "$(wc -l <"$w/expected")" -eq 6276
test "$(sha256sum "$w/expected" | cut -d' ' -f1)" = 51b8ed066ea5aa769b1250a8bad473d06ffe3a860228ac1b5754a93f7a779bac
pkg=$(sed -n 's|^.*groups/\(p_[a-f0-9]*\)/mod.rs.*$|\1|p' "$w/rust/src/lib.rs" | tail -1)
test -n "$pkg"
sed "s/PACKAGE/$pkg/" "$d/oracle/go-farm/probe.rs.in" >"$w/rust/src/bin/probe.rs"
rm -rf "$w/source"
for p in cargo rustc rustdoc; do ln -s "$sys/$p" "$w/tools/$p"; done
for p in cc gcc as ar ld; do ln -s "$(realpath -- "$(command -v "$p")")" "$w/tools/$p"; done
! PATH="$w/tools" command -v go
native(){
 (cd "$w/rust"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" RUSTFLAGS=-Awarnings \
  CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 "$w/tools/cargo" "$@")
}
for profile_opt in debug release; do
 flag=(); [[ "$profile_opt" != release ]] || flag+=(--release)
 native test --locked --offline --lib "${flag[@]}" >"$w/$profile_opt-tests"
 grep -Fq '10 passed; 0 failed; 0 ignored' "$w/$profile_opt-tests"
 native run --locked --offline --bin probe --quiet "${flag[@]}" >"$w/$profile_opt"
 cmp "$w/expected" "$w/$profile_opt"
done
mut=$(sed -n 's/^test \(.*::g_TestHash32\) .* ok$/\1/p' "$w/debug-tests")
test -n "$mut"
python3 -I - "$w/rust/src/ported/farmhashmk.rs" <<'PY'
import pathlib,sys
p=pathlib.Path(sys.argv[1])
s=p.read_text()
head=s.index('pub fn g_Hash32(')
body=s.index('{',head)+1
p.write_text(s[:body]+' return 0;\n'+s[body:])
PY
rc=0
native test --locked --offline --lib -- "$mut" --exact >"$w/mutated" 2>&1 || rc=$?
test "$rc" -eq 101
grep -Fq "$mut ... FAILED" "$w/mutated"
printf '%s\n' 'Go and both Go-free Rust profiles passed all 10 original semantic units; five benchmark roots are explicitly omitted.'
printf '%s\n' '6,276 differential inputs across 10 exports per profile; nine pinned Go conversion facts; replay matches and a mutant fails.'
