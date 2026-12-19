#!/usr/bin/env bash
set -euo pipefail
[[ $# == 2 ]] || { echo "usage: $0 OLD_GO2RUST NEW_GO2RUST" >&2; exit 2; }
d=$(cd -- "$(dirname -- "$0")/../.."; pwd -P)
o="$d/oracle/marked-byte-search"
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
old=$(realpath -- "$1"); new=$(realpath -- "$2")
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR RUSTFLAGS CARGO_ENCODED_RUSTFLAGS
[[ $(go version) == "go version go1.26.3 linux/amd64" ]]
[[ $(rustc --version | awk '{print $2}') == 1.93.1 ]]
for c in "$old" "$new"; do [[ $(go version -m "$c" | sed -n '1s/.*[[:space:]]//p') == go1.26.3 ]]; done
cp -a "$o/fixture" "$w/source"
mkdir -p "$w/source/cmd/observe"
cp "$o/probe.go.in" "$w/source/cmd/observe/main.go"
(cd "$w/source"; go build -p 1 -buildvcs=false -gcflags=all=-d=variablemakethreshold=0 -o "$w/oracle" ./cmd/observe)
"$w/oracle" > "$w/go.rows"
cmp "$o/expected" "$w/go.rows"
for lane in old new; do
 c=$old; [[ $lane != new ]] || c=$new
 "$c" translate --source "$w/source" --package . --tests omit --postprocess none --append-profile go1.26.3-linux-amd64-v1-heap --out "$w/$lane"
done
python3 -I -B - "$w" "$o/probe.rs.in" <<'PY'
import re,sys
from pathlib import Path
w,fixture=map(Path,sys.argv[1:])
marker='let _g_window_hit ='
old=(w/'old/src/ported/search.rs').read_text()
for lane in ('old','new'):
    r=w/lane
    code=(r/'src/ported/search.rs').read_text()
    find, shared=code.split('pub fn g_Shared(')
    assert marker not in shared and 'go_slice::Slice<bool>' in shared
    assert ('Vec<bool>' in find) and (marker in find)==(lane=='new')
    if lane=='new':
        assert find.count(marker)==1 and 'None => {' in find
        assert code.split('pub fn g_Shared(')[1]==old.split('pub fn g_Shared(')[1]
    group,=re.findall(r'pub mod (p_[0-9a-f]+)',(r/'src/lib.rs').read_text())
    (r/'src/bin').mkdir()
    (r/'src/bin/observe.rs').write_text(fixture.read_text().replace('MODULE',group))
PY
# A native executable cannot see the Go source or use Go from PATH.
rm -rf -- "$w/source"
sys="$(rustc --print sysroot)/bin"; mkdir "$w/tools" "$w/home"
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
if PATH="$w/tools" command -v go >/dev/null; then exit 1; fi
native() {
 env -i HOME="$w/home" PATH="$w/tools" CARGO_HOME="$w/home/cargo" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@"
}
for mode in debug release; do
 flags=(); [[ $mode != release ]] || flags+=(--release)
 for lane in old new; do
  native run --manifest-path "$w/$lane/Cargo.toml" --offline --locked --quiet --bin observe "${flags[@]}" > "$w/$lane-$mode.rows"
  cmp "$w/go.rows" "$w/$lane-$mode.rows"
 done
done
python3 -I -B - "$w/new/src/ported/search.rs" <<'PY'
import sys
from pathlib import Path
file=Path(sys.argv[1])
data=file.read_text()
assert data.count('!used && value == target')==1
file.write_text(data.replace('!used && value == target','!used && value != target',1))
PY
for mode in debug release; do
 flags=(); [[ $mode != release ]] || flags+=(--release)
 native run --manifest-path "$w/new/Cargo.toml" --offline --locked --quiet --bin observe "${flags[@]}" > "$w/mutant-$mode.rows"
 [[ $(head -1 "$w/mutant-$mode.rows") == "first-unmarked 0" ]]
 if cmp -s "$w/go.rows" "$w/mutant-$mode.rows"; then exit 1; fi
done
echo "PASS: 14 checked marked-window rows in Go and old/new Go-free Rust debug/release, plus first-hit predicate mutant"
