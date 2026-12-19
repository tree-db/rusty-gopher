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
u="$d/upstream/go-rle-a429ae7"; p="$d/oracle/go-rle"
(cd "$u"; sha256sum -c SHA256SUMS)
while read -r sha f; do [[ "$(git hash-object "$u/$f")" == "$sha" ]]; done < "$u/GIT-BLOBS"
python3 -I - "$u" <<'PY'
import hashlib
from pathlib import Path
import sys
u=Path(sys.argv[1]); sub=u/'pkg/rle'
ns={x.name for x in sub.iterdir()}; assert ns=={'rle.go','rle_test.go'}
def h(kind,data):
    return hashlib.sha1(kind+b' '+str(len(data)).encode()+b'\0'+data).digest()
tree=b''.join(b'100644 '+k.encode()+b'\0'+h(b'blob',(sub/k).read_bytes()) for k in sorted(ns))
assert h(b'tree',tree).hex()=='1fd0c7dc630afdbfa5c1ce09e11e3b705edd983d'
PY
cp -a "$u" "$w/upstream"
(cd "$w/upstream"; go test -p 1 -count=1 -v ./pkg/rle) > "$w/go-test.log"
[[ "$(grep -c '^--- PASS: Test' "$w/go-test.log")" == 2 ]]
grep -F -- '--- PASS: TestEncode' "$w/go-test.log"; grep -F -- '--- PASS: TestDecode' "$w/go-test.log"
for gen in rust twin; do "$c" translate --source "$w/upstream" --package ./pkg/rle --tests unit-examples --postprocess none --out "$w/$gen"; done
diff -rq "$w/rust" "$w/twin"
python3 -I - "$w" <<'PY'
from pathlib import Path
import hashlib,json,sys
w=Path(sys.argv[1]);r=w/'rust';m=json.loads((r/'go2rust-manifest.json').read_text())
assert {(x['go'],x['role']) for x in m['files']}=={('pkg/rle/rle.go','production'),('pkg/rle/rle_test.go','test')}
assert len(m['files'])==2 and not m['not_selected']
for f in m['files']:
    assert hashlib.sha256((w/'upstream'/f['go']).read_bytes()).hexdigest()==f['sha256']
    assert (r/f['rust']).is_file()
roots=json.loads((r/'go2rust-test-selection.json').read_text())['roots']
assert {x['name'] for x in roots}=={'TestEncode','TestDecode'} and all(x['selected'] for x in roots)
assert not list(r.rglob('*.go'))
PY
mkdir -p "$w/upstream/cmd/probe" "$w/rust/src/bin"
cp "$p/probe.go.in" "$w/upstream/cmd/probe/main.go"
cp "$p/probe.rs.in" "$w/rust/src/bin/probe.rs"
(cd "$w/upstream"; go build -p 1 -trimpath -buildvcs=false -o "$w/go-probe" ./cmd/probe)
python3 -I "$p/cases.py" "$w/input"
"$w/go-probe" < "$w/input" > "$w/go-result"
[[ "$(wc -l < "$w/go-result")" == 3072 ]]
sys="$(rustc --print sysroot)/bin"
mkdir "$w/tools" "$w/home"
for t in cargo rustc rustdoc; do ln -s "$sys/$t" "$w/tools/$t"; done
for t in cc gcc as ar ld; do ln -s "$(command -v "$t")" "$w/tools/$t"; done
if PATH="$w/tools" command -v go >/dev/null; then exit 1; fi
rm -rf -- "$w/upstream"
native() { env -i HOME="$w/home" PATH="$w/tools" CARGO_HOME="$w/home/cargo" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@"; }
for profile in debug release; do
 flags=(); if [[ "$profile" == release ]]; then flags=(--release); fi
 native test --manifest-path "$w/rust/Cargo.toml" --offline --locked --lib "${flags[@]}" > "$w/rust-$profile-test.log"
 [[ "$(grep -c 'g_Test.* ... ok' "$w/rust-$profile-test.log")" == 2 ]]
 native run --manifest-path "$w/rust/Cargo.toml" --offline --locked --quiet --bin probe "${flags[@]}" < "$w/input" > "$w/rust-$profile-result"
 cmp "$w/go-result" "$w/rust-$profile-result"
done
python3 -I - "$w/rust/src/ported/pkg/rle/rle.rs" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text();i=s.index('fn g_Decode(')
m='return (g_result).clone();'
assert s[i:].count(m)==1
p.write_text(s[:i]+s[i:].replace(m,'return crate::go_string::Str::new(&[]);',1))
PY
rc=0
native test --manifest-path "$w/rust/Cargo.toml" --offline --locked --lib > "$w/mutant.log" 2>&1 || rc=$?
[[ $rc == 101 ]]
grep -F 'g_TestDecode ... FAILED' "$w/mutant.log"
printf '%s\n' 'ea4d46c7306811cab72e6623edf883206fce6732fcb2e6b9caf385b3ccd2115f  go-result' | (cd "$w"; sha256sum -c)
if [[ -n ${GORLE_REPLAY_OUT:-} ]]; then
 out=$GORLE_REPLAY_OUT
 parent=$(cd -- "$(dirname -- "$out")" && pwd -P)
 out="$parent/$(basename -- "$out")"
 [[ ! -e "$out" && ! -L "$out" ]]
 stage=$(mktemp -d "$parent/.go-rle-proof.XXXXXXXX")
 trap 'rm -rf -- "$w" "$stage"' EXIT
 cp -a "$w/twin" "$stage/generated-rust"
 cp -a "$u" "$stage/upstream-go"
 cp "$w"/{go-test,rust-debug-test,rust-release-test}.log "$stage/"
 mv -nT "$stage" "$out"
 [[ ! -e "$stage" ]]
fi
echo 'PASS: unchanged RLE production and 2 original unit tests; 3072 exact encoded/decoded records/profile; mutant detected'
