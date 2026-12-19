#!/usr/bin/env bash
set -euo pipefail
[[ $# == 2 || ( $# == 3 && $3 == --stock ) ]] || { echo "usage: $0 COMPILER FRESH_OUTPUT [--stock]" >&2; exit 2; }
scope=${3:-capability}
c=$(realpath -e "$1")
repo=$(cd "$(dirname "$0")/../.."; pwd)
mkdir "$2"; out=$(realpath "$2")
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w"/{src/bits,src/cmd/test,home,tools}
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local GOTELEMETRY=off
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR RUSTFLAGS CARGO_ENCODED_RUSTFLAGS
[[ $(go version) == "go version go1.26.3 linux/amd64" ]]
[[ $(go version -m "$c" | sed -n '1s/.*[[:space:]]//p') == go1.26.3 ]]
[[ $(rustc --version | awk '{print $2}') == 1.93.1 ]]
gr="$(go env GOROOT)/src"
(cd "$gr"; sha256sum -c <<'HASH'
a6e3de57d8795861d22833c5e77406cc353976d85a5072ae79cf8a5ee327daa7  compress/bzip2/bit_reader.go
0393162eb1732d74ec5efe88760df58186f6847c525e577b297e8649c679580b  bufio/bufio.go
HASH
)
if [[ $scope == --stock ]]; then
 cp "$gr/compress/bzip2/bit_reader.go" "$w/src/bits/bit_reader.go"
 cp "$repo/oracle/byte-reader-capability/window-stock.go.in" "$w/src/bits/window.go"
else
 cp "$repo/oracle/byte-reader-capability/window-capability.go.in" "$w/src/bits/window.go"
fi
cp "$repo/oracle/byte-reader-capability/observe.go.in" "$w/src/bits/observe.go"
printf 'module example.invalid/bytecap\n\ngo 1.26.3\n' >"$w/src/go.mod"
cat >"$w/src/cmd/test/main.go" <<'GO'
package main
import b "example.invalid/bytecap/bits"
func main(){b.Observe()}
GO
(cd "$w/src"; go run -p 1 -buildvcs=false -gcflags=all=-d=variablemakethreshold=0 ./cmd/test) >"$out/go.stdout"
translate() {
 "$c" translate --source "$w/src" --package ./bits --tests omit --postprocess none --append-profile go1.26.3-linux-amd64-v1-heap --out "$1"
}
translate "$out/generated"
translate "$w/repeated"
diff -rq "$out/generated" "$w/repeated"
[[ $(wc -l < "$out/go.stdout") == 8 ]]
grep -Fq 'io.Reader to io.ByteReader (exact comma-ok capability)' "$out/generated/go2rust-stdlib-adapters.json"
pkg=$(python3 -I -B - "$out/generated" "$w/src" "$scope" <<'PY'
from pathlib import Path
import hashlib,json,sys
if not __debug__:
    raise SystemExit("Python assertions are required")
d,g=map(Path,sys.argv[1:3])
stock=sys.argv[3]=="--stock"
files=json.loads((d/'go2rust-manifest.json').read_text())['files']
expected={'bits/observe.go','bits/window.go'}
if stock:
    expected.add('bits/bit_reader.go')
assert {r['go'] for r in files}==expected
for r in files:
    assert r['role']=='production' and (d/r['rust']).is_file()
    assert r['sha256']==hashlib.sha256((g/r['go']).read_bytes()).hexdigest()
if stock:
    assert files[0]['sha256']=='a6e3de57d8795861d22833c5e77406cc353976d85a5072ae79cf8a5ee327daa7'
print('p_'+hashlib.sha256(files[0]['package'].encode()).hexdigest()[:16])
PY
)
cp -a "$out/generated" "$w/native"
mkdir "$w/native/src/bin"
printf 'fn main() { go2rust_output::%s::g_Observe(); }\n' "$pkg" >"$w/native/src/bin/trace.rs"
sys="$(rustc --print sysroot)/bin"
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(realpath -- "$(command -v "$x")")" "$w/tools/$x"; done
if PATH="$w/tools" command -v go >/dev/null; then exit 1; fi
native() {
 (cd "$w/native"; env -i HOME="$w/home" PATH="$w/tools" CARGO_HOME="$w/home/.cargo" CARGO_TARGET_DIR="$w/target" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" run --quiet --offline --locked --bin trace "$@")
}
for mode in debug release; do
 f=(); [[ $mode != release ]] || f+=(--release)
 native "${f[@]}" >"$out/rust-$mode.stdout" 2>"$out/rust-$mode.stderr"
 cmp "$out/go.stdout" "$out/rust-$mode.stdout"
 [[ ! -s "$out/rust-$mode.stderr" ]]
done
# A mutation corrupting an actual capability callback must change its output,
# without altering the deliberately distinct buffered fallback.
python3 -I -B - "$w/native/src/go_io.rs" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()
a='Self::Callback(f) => f(),'
if s.count(a) != 1:
    raise SystemExit("missing exact capability dispatch")
p.write_text(s.replace(a, 'Self::Callback(f) => { let (b,e)=f(); (b^1,e) },'))
PY
native >"$out/capability-mutant.stdout" 2>"$out/capability-mutant.stderr"
[[ ! -s "$out/capability-mutant.stderr" ]]
if cmp -s "$out/go.stdout" "$out/capability-mutant.stdout"; then exit 1; fi
if cmp -s <(grep '^byte-first ' "$out/go.stdout") <(grep '^byte-first ' "$out/capability-mutant.stdout"); then exit 1; fi
diff -u <(grep '^fallback ' "$out/go.stdout") <(grep '^fallback ' "$out/capability-mutant.stdout")
# The exact bridge must not erase the failure behavior of a single-result
# assertion, nor admit captured non-leaf Reader/ReadByte state.
refuse() {
 local id=$1 detail=$2 rc=0
 (cd "$w/src"; go build -p 1 -buildvcs=false -gcflags=all=-d=variablemakethreshold=0 ./bits)
 translate "$w/refused-$id" >"$out/refused-$id.log" 2>&1 || rc=$?
 [[ $rc == 2 && ! -e "$w/refused-$id" && ! -L "$w/refused-$id" ]]
 grep -Fq "$detail" "$out/refused-$id.log"
}
cat >"$w/src/bits/refused.go" <<'GO'
package bzip2
import "io"
func single(r io.Reader) io.ByteReader { return r.(io.ByteReader) }
GO
refuse single 'type assertions require an error and a supported named scalar error target'
cat >"$w/src/bits/refused.go" <<'GO'
package bzip2
import ("bufio"; "io")
type nonleaf struct { r *bufio.Reader }
func (n *nonleaf) Read(p []byte) (int,error) { return n.r.Read(p) }
func (n *nonleaf) ReadByte() (byte,error) { return n.r.ReadByte() }
func retained(r *bufio.Reader) io.Reader { return &nonleaf{r:r} }
GO
refuse nonleaf 'native bufio local callbacks require leaf-owned I/O receivers'
printf 'PASS: %s scope, stable Go/Rust debug/release parity of 8 real reader routes\n' "$scope"
