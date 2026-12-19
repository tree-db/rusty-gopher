#!/usr/bin/env bash
# One matched real-package translation and Go/old-Rust/new-Rust alias/order oracle.
set -euo pipefail
(( $# == 2 )) || { echo 'usage: verify-byte-range-count.sh OLD NEW' >&2; exit 2; }
dir=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
old=$(realpath -e -- "$1")
new=$(realpath -e -- "$2")
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOTOOLCHAIN=local
export GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1
unset GODEBUG GOCOMPILEDEBUG GOCACHEPROG CARGO_TARGET_DIR
[[ $(go version|awk '{print $3,$4}') == 'go1.26.3 linux/amd64' ]]
[[ $(rustc --version|awk '{print $2}') == '1.93.1' ]]
if [[ -n ${RG_BYTE_RANGE_COUNT_GOCACHEPROG:-} ]]; then
 export GOCACHEPROG="$RG_BYTE_RANGE_COUNT_GOCACHEPROG"
fi
for c in "$old" "$new"; do [[ $(go version -m "$c" | awk 'NR==1{print $2}') == go1.26.3 ]]; done
mkdir -p "$w/go/counts" "$w/go/cmd/oracle" "$w/tools" "$w/native-home" "$w/native-tmp"
sys=$(rustc --print sysroot)/bin
for n in cargo rustc rustdoc; do ln -s "$sys/$n" "$w/tools/$n"; done
for n in cc gcc as ar ld; do ln -s "$(realpath -e -- "$(command -v "$n")")" "$w/tools/$n"; done
if PATH="$w/tools" command -v go >/dev/null; then exit 1; fi
src="$dir/oracle/byte-range-count"
printf 'module example.org/byte-count\n\ngo 1.26.3\n' > "$w/go/go.mod"
cp -- "$src/source.go.in" "$w/go/counts/counts.go"
cp -- "$src/driver.go.in" "$w/go/cmd/oracle/main.go"
(cd "$w/go"; go run -p 1 -buildvcs=false ./cmd/oracle) > "$w/go.rows"
[[ $(wc -l < "$w/go.rows") == 792 ]]
opts=(--tests omit --postprocess none)
actual="$dir/upstream/treedb-mvcc"
(cd "$actual"; sha256sum -c "$dir/oracle/mvcc-units/SHA256SUMS") >"$w/upstream.hashes"
for lane in old new repeat; do
 c="$new"; if [[ $lane == old ]]; then c="$old"; fi
 "$c" translate --source "$w/go" --package ./counts "${opts[@]}" --out "$w/synthetic-$lane"
 "$c" translate --source "$actual" --package ./internal/mvcckey "${opts[@]}" \
   --append-profile go1.26.3-linux-amd64-v1-heap --out "$w/actual-$lane"
done
diff -rq "$w/actual-new" "$w/actual-repeat"
diff -rq "$w/synthetic-new" "$w/synthetic-repeat"
python3 -I - "$w" <<'PY'
from pathlib import Path
import re,sys

if not __debug__:
    raise SystemExit("assertion checking required")
w=Path(sys.argv[1])
def compare(kind, leaf, names):
    def files(root):
        return {f.relative_to(root).as_posix():f.read_bytes()
            for f in root.rglob("*") if f.is_file()}
    before,after=(files(w/(kind+"-"+lane)) for lane in ("old","new"))
    assert before.keys()==after.keys()
    assert {path for path in before if before[path]!=after[path]}=={leaf}
    def sections(data):
        spans=list(re.finditer(rb"(?m)^pub fn (g_[A-Za-z0-9_]+)\(",data))
        return [(b"<prelude>",data[:spans[0].start()])]+[
            (part.group(1),data[part.start():spans[i+1].start() if i+1<len(spans) else len(data)])
            for i,part in enumerate(spans)]
    old,new=sections(before[leaf]),sections(after[leaf])
    assert [k for k,_ in old]==[k for k,_ in new]
    assert {k for (k,a),(_,b) in zip(old,new) if a!=b}==set(names)
    for name, needle in names.items():
        a,b=dict(old)[name],dict(new)[name]
        assert b.count(b".with_values(|bytes| bytes.iter().filter(|&&b| b == "+needle+b"u8).count() as i64)")==1
        assert a.count(b".get(_gri as usize)")==1
compare("synthetic","src/ported/counts/counts.rs",{b"g_CountZero":b"0",b"g_CountFF":b"255"})
compare("actual","src/ported/internal/mvcckey/codec.rs",{b"g_EncodedLen":b"0",b"g_escapedPrefixLen":b"0"})
PY
native() {
 local lane=$1 mode=$2 crate="$w/synthetic-$1"
 local flags=()
 if [[ $mode == release ]]; then flags=(--release); fi
 env -i PATH="$w/tools" HOME="$w/native-home" TMPDIR="$w/native-tmp" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings \
  "$w/tools/cargo" build --quiet --offline --locked --manifest-path "$crate/Cargo.toml" "${flags[@]}" --example oracle
 env -i PATH="$w/tools" "$crate/target/$mode/examples/oracle"
}
for lane in old new; do
 crate="$w/synthetic-$lane"
 pkg=$(sed -nE 's/^pub mod (p_[0-9a-f]+);$/\1/p' "$crate/src/lib.rs")
 if [[ -z $pkg ]]; then pkg=$(grep -oE 'pub mod p_[0-9a-f]+' "$crate/src/lib.rs" | awk '{print $3}'); fi
 [[ $pkg =~ ^p_[0-9a-f]+$ ]]
 mkdir "$crate/examples"
 sed "s/PKG as p/$pkg as p/" "$src/driver.rs.in" >"$crate/examples/oracle.rs"
 for mode in debug release; do
  native "$lane" "$mode" >"$w/$lane-$mode.rows"
  cmp "$w/go.rows" "$w/$lane-$mode.rows"
 done
done
python3 -I - "$w/synthetic-new/src/ported/counts/counts.rs" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_bytes()
a=b".with_values(|bytes| bytes.iter().filter(|&&b| b == 0u8).count() as i64)"
if s.count(a)!=1:
    raise SystemExit("expected one exact lowered zero-count site")
p.write_bytes(s.replace(a,a.replace(b"== 0u8",b"!= 0u8"),1))
PY
native new debug >"$w/mutant.rows"
[[ $(wc -l < "$w/mutant.rows") == 792 ]]
if cmp -s "$w/go.rows" "$w/mutant.rows"; then
 echo 'inverted live count survived' >&2; exit 1
fi
echo 'PASS: 792 Go/old/new rows each Rust profile; only two actual TreeDB sites changed; count mutant detected'
