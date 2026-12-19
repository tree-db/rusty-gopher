#!/usr/bin/env bash
# Qualify Go's unchanged internal/diff test plus its original txtar dependency.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d)
if [[ ${KEEP_STOCK_DIFF_TMP:-0} != 1 ]]; then
    trap 'rm -rf "$w"' EXIT
fi
unset CARGO_TARGET_DIR
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
profile=go1.26.3-linux-amd64-v1-heap
stock=$(go env GOROOT)
pin="$d/upstream/go-diff"
[[ $(go env GOVERSION GOOS GOARCH) == $'go1.26.3\nlinux\namd64' ]]
(cd "$pin/internal"; sha256sum -c ../SHA256SUMS)
(cd "$stock/src/internal"; sha256sum -c "$pin/SHA256SUMS")
(cd "$d"; go build -buildvcs=false -trimpath -o "$w/gopher" .)

# The unchanged test imports the literal path internal/txtar. Give exact
# copies of both packages a small module, and hide only the duplicate std
# names in an isolated lookup root. Never edit the installed toolchain.
mkdir -p "$w/module" "$w/toolchain/src/internal"
cp -a "$pin/internal/diff" "$pin/internal/txtar" "$w/module/"
printf 'module internal\ngo 1.26.0\n' >"$w/module/go.mod"
for part in "$stock"/*; do
    [[ ${part##*/} == src ]] || ln -s "$part" "$w/toolchain/${part##*/}"
done
for part in "$stock/src"/*; do
    [[ ${part##*/} == internal ]] || ln -s "$part" "$w/toolchain/src/${part##*/}"
done
for part in "$stock/src/internal"/*; do
    case "${part##*/}" in diff|txtar) ;; *) ln -s "$part" "$w/toolchain/src/internal/${part##*/}" ;; esac
done
(
    export GOROOT="$w/toolchain"
    cd "$w/module"
    go list -buildvcs=false -test -deps -f '{{.ImportPath}} {{.Dir}}' ./diff >"$w/packages"
    grep -Fx "internal/diff $w/module/diff" "$w/packages"
    grep -Fx "internal/txtar $w/module/txtar" "$w/packages"
    go test -buildvcs=false -gcflags=all=-d=variablemakethreshold=0 -count=1 -v ./diff | tee "$w/go-original"
)
translate() {
    GOROOT="$w/toolchain" "$w/gopher" translate --source "$w/module" --append-profile "$profile" --postprocess none "$@"
}
translate --package ./diff --tests omit --out "$w/production"
translate --package ./diff --tests include --test-fixtures testdata --out "$w/generated"
translate --package ./diff --tests include --test-fixtures testdata --out "$w/repeat"
diff -rq "$w/generated" "$w/repeat"
if [[ ${1:-} != --fresh ]]; then diff -rq "$d/generated/diff" "$w/generated"; fi
if translate --package ./txtar --tests omit --out "$w/not-ambient" >"$w/denial" 2>&1; then
    echo 'default mode must not silently replace native os.ReadFile' >&2; exit 1
fi
grep -F 'unsupported import os' "$w/denial" >/dev/null
test ! -e "$w/not-ambient"

python3 - "$w" <<'PY'
import hashlib, json, pathlib, sys
w=pathlib.Path(sys.argv[1]); r=w/'generated'
manifest=json.loads((r/'go2rust-manifest.json').read_text())
roles=[(f['go'],f['role']) for f in manifest['files']]
assert roles==[('diff/diff.go','production'),('diff/diff_test.go','test'),('txtar/archive.go','production')],roles
for f in manifest['files']:
 assert hashlib.sha256((w/'module'/f['go']).read_bytes()).hexdigest()==f['sha256']
 assert (r/f['rust']).is_file()
fixtures=json.loads((r/'go2rust-test-fixtures.json').read_text())['files']
want=sorted('testdata/'+p.name for p in (w/'module/diff/testdata').glob('*.txt'))
assert len(want)==12 and [f['path'] for f in fixtures]==want
visited=[line.split('Test/',1)[1] for line in (w/'go-original').read_text().splitlines() if line.startswith('=== RUN   Test/')]
assert ['testdata/'+name for name in visited]==want
for f in fixtures:
 src=(w/'module/diff'/f['path']).read_bytes()
 assert src==(r/f['output']).read_bytes()
 assert len(src)==f['bytes'] and hashlib.sha256(src).hexdigest()==f['sha256']
(w/'expected-visits').write_text(''.join(name+'\n' for name in want))
PY

# Build and run the generated Rust without Go, the Go source copy, or ambient
# fixture data. Source files and fixture payloads in the crate are retained.
mkdir "$w/rust-tools" "$w/no-go-home" "$w/empty"
for name in rustc cargo rustdoc cc as ld ar; do
    tool=$(realpath "$(command -v "$name")")
    if [[ ${tool##*/} == rustup ]]; then tool=$(rustup which "$name"); fi
    ln -s "$tool" "$w/rust-tools/$name"
done
if PATH="$w/rust-tools" command -v go >/dev/null; then
    echo 'Go unexpectedly exists in native-only path' >&2; exit 1
fi
rm -rf "$w/module"
native_build() {
    local crate=$1; shift
    (cd "$crate"; env -i PATH="$w/rust-tools" HOME="$w/no-go-home" CARGO_HOME="$w/no-go-home/cargo" \
       RUSTFLAGS=-Awarnings RUSTDOCFLAGS=-Awarnings "$w/rust-tools/cargo" "$@")
}
native_tests() {
    local crate=$1 mode=$2; shift 2
    local opt=()
    if [[ "$mode" == release ]]; then opt+=(--release); fi
    local dest="$w/native-$mode-${crate##*/}"
    native_build "$crate" test --lib --offline --locked --no-run --quiet --target-dir "$dest" "${opt[@]}"
    local target
    mapfile -t target < <(find "$dest/$mode/deps" -maxdepth 1 -type f -perm -100 -name 'go2rust_output-*')
    [[ ${#target[@]} == 1 ]]
    (cd "$w/empty"; env -i PATH="$w/empty" "${target[0]}" --test-threads=1 --nocapture "$@")
}
native_build "$w/production" build --offline --locked --quiet --target-dir "$w/native-production"
native_build "$w/production" build --offline --locked --release --quiet --target-dir "$w/native-production"
for mode in debug release; do
    native_tests "$w/generated" "$mode" >"$w/original-$mode.log" 2>&1 || { cat "$w/original-$mode.log"; exit 1; }
    grep -F '1 passed; 0 failed' "$w/original-$mode.log" >/dev/null
done

# Instrument only a replay copy, not the pinned snapshot or original Go
# inputs. This proves an original-case visit, not merely fixture packaging.
python3 - "$w/repeat/src/go_fixtures.rs" <<'PY'
import pathlib,sys
p=pathlib.Path(sys.argv[1]); s=p.read_text()
l="pub(crate) fn fixture(path: &[u8]) -> Option<&'static [u8]> {\n"
assert s.count(l)==1
p.write_text(s.replace(l,l+'    eprintln!("fixture-visit {}", std::str::from_utf8(path).unwrap());\n'))
PY
for mode in debug release; do
    native_tests "$w/repeat" "$mode" >"$w/visit-$mode.log" 2>&1 || { cat "$w/visit-$mode.log"; exit 1; }
    sed -n 's/.*fixture-visit //p' "$w/visit-$mode.log" >"$w/visited"
    cmp "$w/expected-visits" "$w/visited"
done
python3 - "$w/repeat" <<'PY'
import json,pathlib,sys
r=pathlib.Path(sys.argv[1])
files=json.loads((r/'go2rust-test-fixtures.json').read_text())['files']
target=[x for x in files if x['path']=='testdata/basic.txt']
assert len(target)==1
with (r/target[0]['output']).open('ab') as f:f.write(b'\nwrong expected diff: deliberate test control\n')
PY
if native_tests "$w/repeat" debug >"$w/wrong.log" 2>&1; then
    echo 'corrupted original fixture expectation survived' >&2; exit 1
fi
grep -F 'wrong expected diff: deliberate test control' "$w/wrong.log" >/dev/null
grep -F 'test result: FAILED' "$w/wrong.log" >/dev/null
printf 'PASS: 2 original production files + 1 original Diff test; 12 exact Go-free fixture visits/profile, deterministic snapshot and corrupted-fixture control\n'
if [[ ${KEEP_STOCK_DIFF_TMP:-0} == 1 ]]; then printf 'KEEP GENERATED: %s\n' "$w/generated"; fi
