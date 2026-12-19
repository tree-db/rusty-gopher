#!/usr/bin/env bash
set -euo pipefail
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
export GOENV=off GOWORK=off CGO_ENABLED=0 GOFLAGS= GOAMD64=v1 GOEXPERIMENT= GOPROXY=off GOTOOLCHAIN=local
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0
unset CARGO_TARGET_DIR GOCOMPILEDEBUG GODEBUG
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
sys=$(rustc --print sysroot)/bin
test "$("$sys/rustc" --version | awk '{print $2}')" = 1.93.1
mkdir -p "$w/source" "$w/tools" "$w/home/tmp"
cp -a "$d/upstream/go-spooky-ed3d087/." "$w/source/"
(
 cd "$w/source"
 sha256sum -c SHA256SUMS
 while read -r blob file;do test "$(git hash-object "$file")" = "$blob";done <GIT-BLOBS
 go test -p 1 -gcflags=all=-d=variablemakethreshold=0 -count=1 -v . >"$w/go-tests"
)
test "$(grep -c '^--- PASS: Test' "$w/go-tests")" -eq 2
c=${SPOOKY_COMPILER:-"$w/gopher"}
if [[ -z ${SPOOKY_COMPILER:-} ]];then
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -gcflags=example.invalid/go2rust/...=-l -o "$c" .)
fi
gen(){
 "$c" translate --source "$1" --package . --tests "${3:-unit-examples}" --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$2"
}
gen "$w/source" "$w/rust"
gen "$w/source" "$w/repeat"
diff -rq "$w/rust" "$w/repeat"
diff -rq "$w/rust" "$d/generated/go-spooky-ed3d087"
python3 -I - "$w" <<'PY'
import hashlib,json,pathlib,re,sys
w=pathlib.Path(sys.argv[1]); out=w/'rust'
a=json.loads((out/'go2rust-manifest.json').read_text())['files']
assert {r['go'] for r in a}=={'spooky.go','spooky_test.go','bench_test.go'}
for r in a:
    assert r['rust']=='src/ported/'+r['go'][:-3]+'.rs'
    assert hashlib.sha256((w/'source'/r['go']).read_bytes()).hexdigest()==r['sha256']
    assert (out/r['rust']).is_file()
t=json.loads((out/'go2rust-test-selection.json').read_text())['roots']
assert {x['name'] for x in t if x['kind']=='unit' and x['selected']}=={'TestShort','TestHash'}
assert {x['name'] for x in t if x['kind']=='benchmark' and not x['selected']}=={'BenchmarkShort','BenchmarkHash64'}
assert len(t)==4
assert (out/'src/ported/spooky_test.rs').read_text().count('compile-only hash interface witness.')==2
PY
reject(){
 local label="$1" src="$2" needle="$3" mode="${4:-omit}"
 local out="$w/rejected-$label" rc=0
 gen "$src" "$out" "$mode" >"$w/rejected-$label.log" 2>&1||rc=$?
 if [[ $rc != 2 || -e $out || -L $out ]];then
  cat "$w/rejected-$label.log" >&2; echo "expected atomic refusal ($label), got $rc" >&2; exit 1
 fi
 grep -Fq "$needle" "$w/rejected-$label.log" || { cat "$w/rejected-$label.log" >&2; exit 1; }
}
for label in dynamic callback capacity closure;do
 mkdir "$w/$label"
 printf 'module example.invalid/%s\n\ngo 1.26\n' "$label" >"$w/$label/go.mod"
 echo 'package probe' >"$w/$label/p.go"
done
cat >>"$w/dynamic/p.go" <<'GO'
func F(i int) uint64 { var a [2]uint64; b:=a[:]; a[i]+=1; return b[0] }
GO
cat >>"$w/callback/p.go" <<'GO'
func Touch(a []uint64)uint64{a[0]=7;return 1}
func F(i int) uint64 { var a [2]uint64; b:=a[:]; a[0]+=Touch(b)+uint64(i); return b[0] }
GO
cat >>"$w/capacity/p.go" <<'GO'
func F(v uint64) uint64 { var a [2]uint64; b:=a[:];a[0]^=v; return b[0] }
//go:noinline
func Cap(s string) int { b:=[]byte(s);b[0]='x';return cap(b) }
GO
cat >>"$w/closure/p.go" <<'GO'
func F(x uint64)uint64{
  f:=func(v uint64)uint64{ var a [2]uint64; view:=a[:];a[0]^=v;return view[0] }
  return f(x)
}
GO
for label in dynamic callback capacity closure;do (cd "$w/$label"; go test -p 1 -buildvcs=false .) >/dev/null;done
reject dynamic "$w/dynamic" 'proved fixed unsigned update'
reject closure "$w/closure" 'proved fixed unsigned update'
reject callback "$w/callback" 'proved fixed unsigned update'
reject capacity "$w/capacity" 'proved fixed unsigned update through an array view'
cp -a "$w/source" "$w/impure"
cat >>"$w/impure/spooky_test.go" <<'GO'
func witnessFactory() *Spooky { panic("witness initializer runs") }
var _ hash.Hash64 = witnessFactory()
GO
(cd "$w/impure"; go test -c -p 1 -buildvcs=false -o "$w/impure.test" .)
reject impure-hash-witness "$w/impure" 'unsupported import hash' unit-examples
mkdir -p "$w/source/cmd/probe" "$w/rust/src/bin"
cp "$d/oracle/go-spooky/probe.go.in" "$w/source/cmd/probe/main.go"
(cd "$w/source"; go run -p 1 -gcflags=all=-d=variablemakethreshold=0 -buildvcs=false ./cmd/probe >"$w/expected")
test "$(wc -l <"$w/expected")" -eq 4160
test "$(sha256sum "$w/expected" | cut -d' ' -f1)" = 3249c2bd6c6c88c7405163e37e2c8bc884bc95847b3dfd0dfde52bab87fcba00
pkg=$(sed -n 's|^.*groups/\(p_[a-f0-9]*\)/mod.rs.*$|\1|p' "$w/rust/src/lib.rs"|tail -1)
test -n "$pkg"
sed "s/MODULE/$pkg/" "$d/oracle/go-spooky/probe.rs.in" >"$w/rust/src/bin/probe.rs"
rm -rf "$w/source"
for p in cargo rustc rustdoc;do ln -s "$sys/$p" "$w/tools/$p";done
for p in cc gcc as ar ld;do ln -s "$(realpath -- "$(command -v "$p")")" "$w/tools/$p";done
! PATH="$w/tools" command -v go
native(){
 (cd "$w/rust"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" RUSTFLAGS=-Awarnings \
  CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 "$w/tools/cargo" "$@")
}
for mode in debug release;do
 flag=(); [[ "$mode" != release ]]||flag+=(--release)
 native test --lib --offline --locked "${flag[@]}" >"$w/tests-$mode"
 grep -Fq '2 passed; 0 failed; 0 ignored' "$w/tests-$mode"
 native run --bin probe --quiet --offline --locked "${flag[@]}" >"$w/$mode"
 cmp "$w/expected" "$w/$mode"
done
mut=$(sed -n 's/^test \(.*::g_TestHash\) .* ok$/\1/p' "$w/tests-debug")
test -n "$mut"
python3 -I - "$w/rust/src/ported/spooky.rs" <<'PY_MUTATION'
import pathlib,sys
p=pathlib.Path(sys.argv[1]); s=p.read_text()
i=s.index('{',s.index('pub fn g_Hash32('))+1
p.write_text(s[:i]+' return 0;\n'+s[i:])
PY_MUTATION
rc=0
native test --lib --offline --locked -- "$mut" --exact --nocapture >"$w/mutated" 2>&1 || rc=$?
test "$rc" -eq 101
grep -Fq '  0: saw 0x00000000, expected 0x6bf50919' "$w/mutated"
grep -Fq "$mut ... FAILED" "$w/mutated"
printf '%s\n' 'GoSpooky: 2 unchanged original units pass in Go and native Rust debug/release; two benchmarks excluded.' \
 '4,160 differential inputs per profile; 3 exact generated counterparts; five fail-closed controls plus a detected original-test mutation.'
