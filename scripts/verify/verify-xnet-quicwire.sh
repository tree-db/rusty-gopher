#!/usr/bin/env bash
# Usage: [QUICWIRE_OUTPUT=/dir] ./verify-xnet-quicwire.sh [compiler]
set -euo pipefail
(( $# <= 1 )) || { echo "usage: $0 [compiler]" >&2; exit 2; }
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
sys=$(rustc --print sysroot)/bin
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w"/{home,tools,tmp}
export HOME="$w/home" TMPDIR="$w/tmp" GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
[[ $(go version | awk '{print $3,$4}') == 'go1.26.3 linux/amd64' && $("$sys/rustc" --version | awk '{print $2}') == 1.93.1 ]]
c=${1:-"$w/compiler"}; s="$d/upstream/xnet-quicwire-v0400"; o="$d/oracle/xnet-quicwire-v0400"
package=./internal/quic/quicwire
goflag=-gcflags=all=-d=variablemakethreshold=0
if (( $# == 0 )); then (cd "$d"; GOGC=20 GOMEMLIMIT=350MiB go build -p 1 -buildvcs=false -o "$c" .); fi
c=$(realpath -e "$c")
(cd "$s"; sha256sum -c SHA256SUMS; go test -p 1 -buildvcs=false "$goflag" -count=1 -v "$package") >"$w/go.log"
translate() { "$c" translate --source "$s" --package "$package" --tests include --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$1"; }
translate "$w/rust"; translate "$w/repeat"; diff -rq -- "$w/rust" "$w/repeat"
python3 -I "$o/tape.py" "$w/tape"

python3 -I - "$s" "$w" "$o" <<'PY'
import hashlib,json,sys
from pathlib import Path
s,w,o=map(Path,sys.argv[1:])
r=w/'rust'
m=json.loads((r/'go2rust-manifest.json').read_text())['files']
assert len(m)==2 and {x['go'] for x in m}=={'internal/quic/quicwire/wire.go','internal/quic/quicwire/wire_test.go'}
assert {x['role'] for x in m}=={'production','test'}
for x in m:
    assert x['rust']=='src/ported/'+x['go'].removesuffix('.go')+'.rs'
    assert x['sha256']==hashlib.sha256((s/x['go']).read_bytes()).hexdigest()
assert not list(r.rglob('*.go'))
assert not (r/'go2rust-test-selection.json').exists()
p='p_'+hashlib.sha256(b'golang.org/x/net/internal/quic/quicwire').hexdigest()[:16]
(r/'examples').mkdir()
(r/'examples/probe.rs').write_text((o/'probe.rs.in').read_text().replace('PKG',p))
PY
cp -R "$s" "$w/source"
mkdir -p "$w/source/cmd/probe"
cp "$o/probe.go.in" "$w/source/cmd/probe/main.go"
(cd "$w/source"; go run -p 1 -buildvcs=false "$goflag" ./cmd/probe) <"$w/tape" >"$w/expected"
[[ $(wc -l <"$w/expected") == 4096 ]]
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(realpath -e -- "$(command -v "$x")")" "$w/tools/$x"; done
! PATH="$w/tools" command -v go
native() {
 local d=$1; shift
 (cd "$d"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/tmp" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@")
}
for profile in debug release; do
 flags=(); if [[ $profile == release ]]; then flags+=(--release); fi
 native "$w/rust" test --lib --locked --offline "${flags[@]}" >"$w/$profile.log" 2>&1
 native "$w/rust" run --locked --offline --quiet "${flags[@]}" --example probe <"$w/tape" >"$w/$profile"
 cmp "$w/expected" "$w/$profile"
done
python3 -I - "$w" <<'PY'
import re,sys
from pathlib import Path
w=Path(sys.argv[1])
roots=set(re.findall(r'^--- PASS: (\w+) ',(w/'go.log').read_text(),re.M))
assert len(roots)==10
for profile in ('debug','release'):
    seen=re.findall(r'^test \S+::g_(\w+) \.\.\. ok$',(w/f'{profile}.log').read_text(),re.M)
    assert len(seen)==10 and set(seen)==roots
p=w/'repeat/src/ported/internal/quic/quicwire/wire.rs'
r,n=re.subn(r'(^pub fn g_ConsumeVarint\([^\n]+\) -> \(u64, i64\) \{\n)',r'\1return (0u64, -1i64);\n',p.read_text(),flags=re.M)
assert n==1
p.write_text(r)
PY
if native "$w/repeat" test --lib --locked --offline --release >"$w/mutant.log" 2>&1; then
 echo "broken varint decoder escaped the original tests" >&2; exit 1
fi
grep -Eq '::g_TestConsumeVarint \.\.\. FAILED$' "$w/mutant.log"
if [[ -n ${QUICWIRE_OUTPUT:-} ]]; then
 archive=$(realpath -m -- "$QUICWIRE_OUTPUT")
 mkdir -p -- "$archive"
 [[ ! -e "$archive/test-rust" && ! -L "$archive/test-rust" ]]
 mkdir "$archive/test-rust"
 (cd "$w/rust"; tar --exclude=target -cf - .) | (cd "$archive/test-rust"; tar -xf -)
fi
echo 'PASS: 10 unchanged x/net quicwire unit roots and 4,096 independent parity rows per Go-free Rust profile; deterministic file mapping, growth and live slice aliases, original-test mutant detected.'
