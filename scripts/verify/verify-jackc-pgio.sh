#!/usr/bin/env bash
set -euo pipefail
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
[[ "$(go version | awk '{print $3,$4}')" == 'go1.26.3 linux/amd64' ]]
[[ "$(rustc --version | awk '{print $2}')" == 1.93.1 ]]
c=${1:-"$w/go2rust"}
if [[ $# -eq 0 ]]; then (cd "$d"; go build -p 1 -trimpath -buildvcs=false -o "$c" .); fi
c=$(realpath -- "$c")
u="$d/upstream/jackc-pgio-8d9c2a3"
p="$d/oracle/jackc-pgio"
(cd "$u"; sha256sum -c SHA256SUMS)
while read -r sha f; do [[ "$(git hash-object "$u/$f")" == "$sha" ]]; done < "$u/GIT-BLOBS"
python3 -I - "$u" <<'PY'
import hashlib
from pathlib import Path
import sys
u=Path(sys.argv[1])
ns={line.split()[1] for line in (u/'GIT-BLOBS').read_text().splitlines()}
assert ns=={'.travis.yml','LICENSE','README.md','doc.go','go.mod','write.go','write_test.go'}
assert {f.name for f in u.glob('*.go')}=={'doc.go','write.go','write_test.go'}
def h(kind,data):
    return hashlib.sha1(kind+b' '+str(len(data)).encode()+b'\0'+data).digest()
tree=b''.join(b'100644 '+k.encode()+b'\0'+h(b'blob',(u/k).read_bytes()) for k in sorted(ns))
assert h(b'tree',tree).hex()=='7d868a65910533e939f31f9306c867c9380e599f'
PY
cp -a "$u" "$w/upstream"
flag=-gcflags=all=-d=variablemakethreshold=0
profile=go1.26.3-linux-amd64-v1-heap
(cd "$w/upstream"; go test -p 1 "$flag" -count=1 -v .) > "$w/upstream-go-test.log"
[[ "$(grep -c '^--- PASS: TestAppendUint' "$w/upstream-go-test.log")" == 9 ]]
for gen in rust twin; do
 "$c" translate --source "$w/upstream" --package . --append-profile "$profile" --tests unit-examples --postprocess none --out "$w/$gen"
done
diff -rq "$w/rust" "$w/twin"
python3 -I - "$w" <<'PY'
from pathlib import Path
import hashlib, json,sys
w=Path(sys.argv[1]);r=w/'rust';m=json.loads((r/'go2rust-manifest.json').read_text())
assert {(f['go'],f['role']) for f in m['files']}=={('doc.go','production'),('write.go','production'),('write_test.go','test')}
assert len(m['files'])==3 and not m['not_selected']
for f in m['files']:
    assert hashlib.sha256((w/'upstream'/f['go']).read_bytes()).hexdigest() == f['sha256']
    assert (r/f['rust']).is_file()
roots=json.loads((r/'go2rust-test-selection.json').read_text())['roots']
assert len(roots)==9 and all(x['selected'] and x['kind']=='unit' for x in roots)
assert not list(r.rglob('*.go'))
PY
mkdir -p "$w/upstream/cmd/probe" "$w/rust/src/bin"
cp "$p/wire.go.in" "$w/upstream/cmd/probe/main.go"
sed 's/__PACKAGE__/p_700ccd3db2d46db7/' "$p/wire.rs.in" > "$w/rust/src/bin/probe.rs"
(cd "$w/upstream"; go build -p 1 "$flag" -trimpath -buildvcs=false -o "$w/go-probe" ./cmd/probe)
python3 -I "$p/cases.py" "$w/input"
"$w/go-probe" < "$w/input" > "$w/go-wire"
[[ "$(wc -l < "$w/go-wire")" == 4096 && "$(grep -c '^true|' "$w/go-wire")" -gt 80 ]]
for n in witness order capacity named; do
 mkdir "$w/$n"
 printf 'module example.invalid/pgio-%s\n\ngo 1.26\n' "$n" > "$w/$n/go.mod"
 if [[ "$n" == witness ]]; then
   cp "$p/directed.go.in" "$w/$n/p.go"
   cp "$p/directed_test.go.in" "$w/$n/p_test.go"
 else
   printf 'package proof\n' > "$w/$n/p.go"
   cat > "$w/$n/p_test.go" <<'GO'
package proof
import ("reflect";"testing")
func TestEqual(t *testing.T) {if !reflect.DeepEqual([]byte{1},[]byte{1}){t.Fatal("equal")}}
GO
   case "$n" in
     order)
       cat >>"$w/$n/p.go" <<'GO'
func mark(b []byte) int {b[0]=7;return 2}
func Trap(q int, b []byte) int{return 1/q+mark(b)}
GO
       ;;
     capacity)
       printf 'func Cap(s string) int {b:=[]byte(s);b[0]=3;return cap(b)}\n' >> "$w/$n/p.go"
       ;;
     named)
       cat >>"$w/$n/p_test.go" <<'GO'
type B []byte
func TestNamed(t *testing.T){if reflect.DeepEqual(B{1},[]byte{1}){t.Fatal("named type differs")}}
GO
       ;;
   esac
 fi
 (cd "$w/$n"; go test -p 1 -count=1 .)
 rc=0
 "$c" translate --source "$w/$n" --package . --tests unit-examples --postprocess none --out "$w/$n-rust" > "$w/$n.log" 2>&1 || rc=$?
 if [[ "$n" == witness ]]; then
   [[ $rc == 0 ]]
 else
   [[ $rc == 2 && ! -e "$w/$n-rust" && ! -L "$w/$n-rust" ]]
 fi
done
grep -F 'calls with potentially trapping operands' "$w/order.log"
grep -F 'dynamic string-to-byte conversion may expose unmodeled slice capacity' "$w/capacity.log"
grep -F 'test DeepEqual requires identical scalar' "$w/named.log"
sys="$(rustc --print sysroot)/bin"
mkdir "$w/tools" "$w/home"
for tool in cargo rustc rustdoc; do ln -s "$sys/$tool" "$w/tools/$tool"; done
for tool in cc gcc as ar ld; do ln -s "$(command -v "$tool")" "$w/tools/$tool"; done
if PATH="$w/tools" command -v go >/dev/null; then exit 1; fi
rm -rf -- "$w/upstream" "$w/witness" "$w/order" "$w/capacity" "$w/named"
native() { env -i HOME="$w/home" PATH="$w/tools" CARGO_HOME="$w/home/cargo" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@"; }
for profile in debug release; do
 flags=(); if [[ "$profile" == release ]]; then flags=(--release); fi
 native test --manifest-path "$w/rust/Cargo.toml" --offline --locked --lib "${flags[@]}" > "$w/original-$profile.log"
 [[ "$(grep -c 'g_TestAppendUint.* ... ok' "$w/original-$profile.log")" == 9 ]]
 native test --manifest-path "$w/witness-rust/Cargo.toml" --offline --locked --lib "${flags[@]}" > "$w/witness-$profile.log"
 grep -F 'g_TestDeepEqualBorrow ... ok' "$w/witness-$profile.log"
 native run --manifest-path "$w/rust/Cargo.toml" --offline --locked --quiet --bin probe "${flags[@]}" < "$w/input" > "$w/rust-$profile-wire"
 cmp "$w/go-wire" "$w/rust-$profile-wire"
done
python3 -I - "$w/rust/src/ported/write.rs" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
i=s.index('crate::go_std::put_be16(')
j=s.index('}, g_n);',i)
p.write_text(s[:j]+s[j:].replace('}, g_n);','}, 0);',1))
PY
rc=0
native test --manifest-path "$w/rust/Cargo.toml" --offline --locked --lib > "$w/mutant.log" 2>&1 || rc=$?
[[ $rc == 101 ]]
grep -F 'g_TestAppendUint16NilBuf ... FAILED' "$w/mutant.log"
grep -F '=> [0 0], want [0 1]' "$w/mutant.log"
printf '%s\n' 'd50f9385d4a92c34cb84a33815e1eb7d3647bf07392f3df7fc47c99e4885a9f6  go-wire' | (cd "$w"; sha256sum -c)
if [[ -n ${PGIO_REPLAY_OUT:-} ]]; then
 out=$PGIO_REPLAY_OUT
 parent=$(cd -- "$(dirname -- "$out")" && pwd -P)
 out="$parent/$(basename -- "$out")"
 [[ ! -e "$out" && ! -L "$out" ]]
 stage=$(mktemp -d "$parent/.pgio-proof.XXXXXXXX")
 trap 'rm -rf -- "$w" "$stage"' EXIT
 cp -a "$w/twin" "$stage/generated-rust"
 cp -a "$u" "$stage/upstream-go"
 cp "$w"/{upstream-go-test,original-debug,original-release}.log "$stage/"
 mv -nT "$stage" "$out"
 [[ ! -e "$stage" ]]
fi
echo 'PASS: all 9 unchanged pgio Go and Go-free native Rust tests; 4096 exact wire/backing/capacity cases per profile; mutant detected'
