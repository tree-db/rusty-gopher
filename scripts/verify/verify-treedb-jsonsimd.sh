#!/usr/bin/env bash
# Usage: [JSONSIMD_OUTPUT=/dir] ./verify-treedb-jsonsimd.sh [go2rust]
set -euo pipefail
(( $# <= 1 )) || { echo "usage: $0 [compiler]" >&2; exit 2; }
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
sys=$(rustc --print sysroot)/bin
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w"/{home,tools,tmp}
export HOME="$w/home" TMPDIR="$w/tmp" GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
[[ $(go version | awk '{print $3,$4}') == 'go1.26.3 linux/amd64' && $("$sys/rustc" --version | awk '{print $2}') == 1.93.1 ]]
c=${1:-"$w/compiler"}; s="$d/upstream/treedb-jsonsimd"; o="$d/oracle/treedb-jsonsimd"
p=./internal/jsonsimd
base=go1.26.3-linux-amd64-v1-heap
goflag=-gcflags=all=-d=variablemakethreshold=0
if (( $# == 0 )); then (cd "$d"; GOGC=20 GOMEMLIMIT=350MiB go build -p 1 -buildvcs=false -o "$c" .); fi
c=$(realpath -e "$c")
(cd "$s"; sha256sum -c SHA256SUMS) >"$w/original-source.log"
(cd "$s"; GOFLAGS=-tags=purego go test -p 1 -buildvcs=false "$goflag" -count=1 -v "$p") >"$w/pure-go.log"
(cd "$s"; GOFLAGS=-tags=purego go list -json "$p") >"$w/selected-go.json"
translate() {
 "$c" translate --source "$s" --package "$p" --tests unit-examples --append-profile "$1" --postprocess none --out "$2"
}
negative() {
 local flags=$1 mode=$2 path=$3 rc=0
 GOFLAGS="$flags" translate "$mode" "$path" >"$path.log" 2>&1 || rc=$?
 [[ $rc == 2 && ! -e "$path" && ! -L "$path" ]]
 grep -Fq '"code":"append-profile"' "$path.log"
}
negative '-tags=purego' "$base" "$w/old-mode"
negative '' "$base-purego" "$w/missing-tag"
negative '-tags=purego -gcflags=all=-l' "$base-purego" "$w/extra-profile-flag"
CGO_ENABLED=1 negative '-tags=purego' "$base-purego" "$w/cgo-selects-other-files"
GOFLAGS=-tags=purego translate "$base-purego" "$w/rust"
GOFLAGS=-tags=purego translate "$base-purego" "$w/repeat"
diff -rq -- "$w/rust" "$w/repeat"
python3 -I - "$s" "$w" "$o" <<'PY'
import hashlib,json,re,sys
from pathlib import Path
s,w,o=map(Path,sys.argv[1:])
go=json.loads((w/'selected-go.json').read_text())
assert go['GoFiles']==['scan_generic.go','scan_scalar.go'] and go['TestGoFiles']==['scan_test.go']
assert not go.get('SFiles')
pkg='p_'+hashlib.sha256(b'treedb.dev/internal/jsonsimd').hexdigest()[:16]
for target in ('rust','repeat'):
    r=w/target
    profiles=json.loads((r/'go2rust-append-profile.json').read_text())
    assert profiles['profile']=='go1.26.3-linux-amd64-v1-heap-purego'
    assert profiles['oracle_go_flag']=='-gcflags=all=-d=variablemakethreshold=0'
    assert profiles['selection_goflags']=='-tags=purego'
    assert profiles['selection_cgo_enabled']=='0'
    cases=json.loads((r/'go2rust-test-selection.json').read_text())['roots']
    assert len(cases)==4 and [x['name'] for x in cases if not x['selected']]==['BenchmarkScanStringEnd']
    assert sum(x['kind']=='unit' and x['selected'] for x in cases)==3
    rows=json.loads((r/'go2rust-manifest.json').read_text())['files']
    assert len(rows)==3 and {x['go'] for x in rows}=={'internal/jsonsimd/'+x for x in go['GoFiles']+go['TestGoFiles']}
    for x in rows:
        assert x['rust']=='src/ported/'+x['go'].removesuffix('.go')+'.rs'
        assert x['sha256']==hashlib.sha256((s/x['go']).read_bytes()).hexdigest()
    assert not list(r.rglob('*.go'))
    crate=re.search(r'^name = "([^"]+)"',(r/'Cargo.toml').read_text(),re.M).group(1).replace('-','_')
    (r/'examples').mkdir()
    (r/'examples/probe.rs').write_text((o/'probe.rs.in').read_text().replace('PKG',pkg).replace('go2rust_output',crate))
PY
python3 -I "$o/tape.py" "$w/tape"
cp -R "$s" "$w/source"
mkdir -p "$w/source/cmd/probe"; cp "$o/probe.go.in" "$w/source/cmd/probe/main.go"
(cd "$w/source"; GOFLAGS=-tags=purego go run -p 1 -buildvcs=false "$goflag" ./cmd/probe) <"$w/tape" >"$w/pure-observed"
[[ $(wc -l <"$w/pure-observed") == 16384 ]]
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(realpath -e -- "$(command -v "$x")")" "$w/tools/$x"; done
! PATH="$w/tools" command -v go
native() {
 local target=$1; shift
 (cd "$target"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/tmp" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@")
}
for profile in debug release; do
 flags=(); if [[ $profile == release ]]; then flags+=(--release); fi
 native "$w/rust" test --lib --locked --offline "${flags[@]}" >"$w/$profile-test.log" 2>&1
 native "$w/rust" run --locked --offline --quiet "${flags[@]}" --example probe <"$w/tape" >"$w/$profile"
 cmp "$w/pure-observed" "$w/$profile"
done
python3 -I - "$w" <<'PY'
import re,sys
from pathlib import Path
w=Path(sys.argv[1])
def go(p):
    return set(re.findall(r'^--- PASS: (Test\w+) ',p.read_text(),re.M))
original=go(w/'pure-go.log')
assert len(original)==3
for profile in ('debug','release'):
    seen=re.findall(r'^test \S+::g_(\w+) \.\.\. ok$',(w/f'{profile}-test.log').read_text(),re.M)
    assert len(seen)==3 and set(seen)==original
p=w/'repeat/src/ported/internal/jsonsimd/scan_generic.rs'
src,n=re.subn(r'(^pub fn g_ScanStringEnd.*?\{\n)',r'\1return g_b.len() as i64;\n',p.read_text(),flags=re.M)
assert n==1
p.write_text(src)
PY
if native "$w/repeat" test --lib --locked --offline --release >"$w/mutant.log" 2>&1; then
 echo 'scanner mutant escaped the original tests' >&2; exit 1
fi
grep -Fq '::g_TestScanStringEndEdgeCases ... FAILED' "$w/mutant.log"
if [[ -n ${JSONSIMD_OUTPUT:-} ]]; then
 archive=$(realpath -m -- "$JSONSIMD_OUTPUT")
 mkdir -p -- "$archive"
 [[ ! -e "$archive/generated-rust" && ! -L "$archive/generated-rust" ]]
 mkdir "$archive/generated-rust"
 (cd "$w/rust"; tar --exclude=target -cf - .) | (cd "$archive/generated-rust"; tar -xf -)
 cp "$w"/*-test.log "$w/original-source.log" "$w/pure-go.log" "$archive/"
fi
echo 'PASS: 3 unchanged TreeDB jsonsimd unit roots and 16,384 independent parity rows per Go-free Rust profile; byte-identical generation, test mutant detected, exact opt-in purego selection.'
