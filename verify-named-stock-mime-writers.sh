#!/usr/bin/env bash
set -euo pipefail
[[ $# == 2 || ( $# == 3 && $3 == --all ) ]] || { echo "usage: $0 COMPILER FRESH_OUTPUT [--all]" >&2; exit 2; }
all=${3:-}
c=$(realpath -e "$1")
mkdir "$2"; out=$(realpath "$2")
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir "$w"/{home,tools}
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local GOTELEMETRY=off
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR RUSTFLAGS CARGO_ENCODED_RUSTFLAGS
[[ $(go version) == "go version go1.26.3 linux/amd64" ]]
[[ $(go version -m "$c" | sed -n '1s/.*[[:space:]]//p') == go1.26.3 ]]
[[ $(rustc --version | awk '{print $2}') == 1.93.1 ]]
gr=$(go env GOROOT); q="$gr/src/mime/quotedprintable"
(cd "$q"; sha256sum -c <<'EOF'
8caa6835cbdea786381063601d021dc775751bf39c5b8d41a965f6370648227b  reader.go
c180dbcf62cfe6c686698b698883891703bdf93da7d27c722dac85e628683114  writer.go
6f618e367757d44690064d16c5920ec1c3a93afbc0277653ac55ab9be33a50e1  writer_test.go
47df3df2d7b06a95a5016c3a3189e1bb17aec0f564ce6889ba9dbf1ca68ea8f6  reader_test.go
d7504ca1ebb459e8e909da1d90daba6f3f36d2669c61ff65a9170cbeb7c6eb5f  example_test.go
EOF
)
go_named() { (cd "$q"; go test -p 1 -buildvcs=false -gcflags=all=-d=variablemakethreshold=0 -count=1 -v "$@" reader.go writer.go writer_test.go); }
go_named >"$out/go-all-original-roots.log"
go_named -run '^TestWriter(Binary)?$' >"$out/go-selected-original-roots.log"
[[ $(grep -c '^--- PASS: ' "$out/go-all-original-roots.log") == 3 ]]
[[ $(grep -c '^--- PASS: ' "$out/go-selected-original-roots.log") == 2 ]]
grep -Fq -- '--- PASS: TestRoundTrip' "$out/go-all-original-roots.log"
translate() {
 local dest=$1; shift
 "$c" translate --stock-stdlib --source "$gr/src" --package ./mime/quotedprintable --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$dest" "$@"
}
refuse() {
 local name=$1 reason=$2 rc=0; shift 2
 translate "$w/no-$name" "$@" >"$out/refuse-$name.log" 2>&1 || rc=$?
 [[ $rc == 2 && ! -e "$w/no-$name" && ! -L "$w/no-$name" ]]
 grep -Fq -- "$reason" "$out/refuse-$name.log"
}
flags=(--tests named-unit --test-file writer_test.go)
refuse old-unit 'external tests require an explicitly selected library' --tests unit --test-file writer_test.go
refuse old-unit-examples-file 'unit-examples requires --package and no --test-file' --tests unit-examples --test-file writer_test.go
refuse example-basename 'expected a unique active same-package test basename: example_test.go' --tests named-unit --test-file example_test.go
refuse duplicate-file 'expected a unique active same-package test basename: writer_test.go' "${flags[@]}" --test-file writer_test.go
refuse wrong-root 'not a registered Go unit' "${flags[@]}" --omit-unit-root TestExhaustive
roots=(TestWriter TestWriterBinary)
if [[ $all == --all ]]; then
 roots=(TestRoundTrip "${roots[@]}")
else
 flags+=(--omit-unit-root TestRoundTrip)
fi
translate "$w/rust" "${flags[@]}"
translate "$out/generated" "${flags[@]}"
diff -rq "$w/rust" "$out/generated"
python3 -I -B - "$out/generated" "$gr/src" "${roots[@]}" <<'PY'
from pathlib import Path
import hashlib,json,sys
if not __debug__:
    raise SystemExit("Python assertions are required")
d, root = map(Path, sys.argv[1:3])
expected = set(sys.argv[3:])
load=lambda name:json.loads((d/name).read_text())
pick=load('go2rust-named-stock-tests.json')
roots=load('go2rust-test-selection.json')
files=load('go2rust-manifest.json')['files']
prefix='mime/quotedprintable/'
assert pick['built_package']==roots['package']=='command-line-arguments'
assert pick['original_package']=='mime/quotedprintable'
assert pick['oracle_file_arguments']==['reader.go','writer.go','writer_test.go']
assert {r['go'] for r in pick['excluded_from_named_build']}=={prefix+'reader_test.go',prefix+'example_test.go'}
assert [r['go'] for r in pick['selected']]==[r['go'] for r in files]==[prefix+f for f in pick['oracle_file_arguments']]
assert len(list(d.rglob('*.rs'))) > 3 and not list(d.rglob('*.go'))
assert [r['role'] for r in files]==['production','production','test']
for row in files + pick['selected'] + pick['excluded_from_named_build']:
    assert row['sha256']==hashlib.sha256((root/row['go']).read_bytes()).hexdigest()
rows={r['name']:r for r in roots['roots']}
assert {n for n,r in rows.items() if r['selected']}==expected
assert (rows['BenchmarkWriter']['kind'],rows['BenchmarkWriter']['selected'])==('benchmark',False)
assert rows['TestRoundTrip']['kind']=='unit'
if 'TestRoundTrip' not in expected:
    assert '--omit-unit-root' in rows['TestRoundTrip']['reason']
else:
    assert 'synchronous local buffered Read method' in (d/'go2rust-stdlib-adapters.json').read_text()
    assert '::read_all_with(' in (d / files[2]['rust']).read_text()
    assert 'Reader::from_fn(' not in (d / files[2]['rust']).read_text()
assert all((d/r['rust']).is_file() for r in files)
PY
sys="$(rustc --print sysroot)/bin"
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(realpath -- "$(command -v "$x")")" "$w/tools/$x"; done
if PATH="$w/tools" command -v go >/dev/null; then exit 1; fi
native() {
 (cd "$w/rust"; env -i HOME="$w/home" PATH="$w/tools" CARGO_HOME="$w/home/cargo" CARGO_TARGET_DIR="$w/target" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@" )
}
for mode in debug release; do
 f=(); [[ $mode != release ]] || f+=(--release)
 native test --offline --locked "${f[@]}" --lib -- --list >"$out/rust-$mode.list" 2>&1
 diff -u <(printf '%s\n' "${roots[@]}") <(sed -En 's/.*::g_([^ ]+): test$/\1/p' "$out/rust-$mode.list")
 native test --offline --locked "${f[@]}" --lib >"$out/rust-$mode.log" 2>&1
 grep -Fq "${#roots[@]} passed; 0 failed; 0 ignored" "$out/rust-$mode.log"
done
if [[ $all == --all ]]; then
 python3 -I -B - "$w/rust/src/go_io.rs" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1])
old='let (n, err) = read(current.view(Some(used), Some(cap), None));'
code=p.read_text()
if code.count(old) != 1:
    raise SystemExit("missing exact ReadAll live-window call")
p.write_text(code.replace(old, 'let (n, err) = read(Slice::make(cap - used, None));'))
PY
 rc=0
 native test --offline --locked --lib -- g_TestRoundTrip >"$out/rust-readall-window-mutant.log" 2>&1 || rc=$?
 [[ $rc == 101 ]]
 grep -Fq '::g_TestRoundTrip ... FAILED' "$out/rust-readall-window-mutant.log"
 grep -Fq '1 failed; 0 ignored; 0 measured; 2 filtered out' "$out/rust-readall-window-mutant.log"
fi
printf 'PASS: %s unchanged named-file original tests in native Go and Go-free Rust debug/release; benchmark not run\n' "${#roots[@]}"
