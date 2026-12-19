#!/usr/bin/env bash
set -euo pipefail
d=$(cd -- "$(dirname "$0")/../.." && pwd -P)
export GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOWORK=off GOTOOLCHAIN=local GOENV=off GOFLAGS= GOEXPERIMENT= GOPROXY=off GOMAXPROCS=1
export CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR GOCOMPILEDEBUG GODEBUG
# A real installation can be named by a symlink. Resolve that name before
# copying, but never accept a linked directory in the write path below.
gr=$(go env GOROOT)
gr=$(cd -- "$gr" && pwd -P)
export GOROOT="$gr"
check_physical_toolchain_dirs() {
 local base=$1 rel physical
 for rel in '' /src /src/path; do
  if [[ ! -d "$base$rel" || -L "$base$rel" ]] ||
     ! physical=$(cd -- "$base$rel" && pwd -P) || [[ "$physical" != "$base$rel" ]]; then
   echo "unexpected symlink or missing Go toolchain directory: $base$rel" >&2
   return 1
  fi
 done
}
test "$gr" != /
check_physical_toolchain_dirs "$gr"
w=$(mktemp -d)
w=$(cd -- "$w" && pwd -P)
cleanup() {
 if [[ -d "$w/go" && ! -L "$w/go" ]]; then find -P "$w/go" -type d -exec chmod u+w -- {} +; fi
 rm -rf -- "$w"
}
trap cleanup EXIT
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
test "$(rustc --version | awk '{print $2}')" = 1.93.1
toolhome=$(rustc --print sysroot)/bin
compiler=${1:-"$w/gopher"}
if [[ $# == 0 ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -trimpath -gcflags=example.invalid/go2rust/...=-l -o "$compiler" .)
fi
heap=go1.26.3-linux-amd64-v1-heap
manifest="$d/oracle/stock-path-examples/selection.json"
python3 -E - "$gr/src" "$manifest" <<'PY'
import hashlib,json,sys
from pathlib import Path
src, receipt = map(Path,sys.argv[1:])
r=json.loads(receipt.read_text())
assert set(r['files']) == {'path/match.go','path/path.go','path/example_test.go','path/match_test.go','path/path_test.go'}
for f,meta in r['files'].items():
    p=src/f
    assert p.is_file() and not p.is_symlink(), f
    assert hashlib.sha256(p.read_bytes()).hexdigest() == meta['sha256'], f
PY
(
 cd "$gr/src"
 go test -p 1 -count=1 -buildvcs=false -list '^(Test|Benchmark|Example)' path >"$w/full-list.log"
 go test -p 1 -count=1 -buildvcs=false -v path >"$w/full-go.log"
)

# Explicitly select one complete original external Example file in a
# private GOROOT. Never rewrite a retained file or touch the installed one.
cp -a --reflink=auto -- "$gr" "$w/go"
check_physical_toolchain_dirs "$w/go"
find -P "$w/go" -type d -exec chmod u+w -- {} +
mkdir "$w/not-selected"
s="$w/go/src/path"
for f in path.go match.go example_test.go path_test.go match_test.go; do
 [[ -f "$s/$f" && ! -L "$s/$f" ]]
 cmp "$s/$f" "$gr/src/path/$f"
done
for f in path_test.go match_test.go; do
 mv -T -- "$s/$f" "$w/not-selected/$f"
 cmp "$w/not-selected/$f" "$gr/src/path/$f"
done
(
 cd "$s"
 export GOROOT="$w/go"
 go test -p 1 -count=1 -buildvcs=false -list '^(Test|Benchmark|Example)' . >"$w/selected-list.log"
 go test -p 1 -count=1 -buildvcs=false -v . >"$w/selected-go.log"
)
python3 -E - "$manifest" "$w/full-list.log" "$w/selected-list.log" "$w/full-go.log" "$w/selected-go.log" <<'PY'
import json,re,sys
from pathlib import Path
receipt, full, selected, fullrun, selectedrun = map(Path,sys.argv[1:])
r=json.loads(receipt.read_text())
def expected(key, prefix, count):
    names=r[key]
    assert len(names) == len(set(names)) == count and all(x.startswith(prefix) for x in names)
    return set(names)
def actual(log):
    names=re.findall(r'^(?:Example|Test|Benchmark)\w+$', log.read_text(), re.M)
    assert len(names) == len(set(names)), log
    return set(names)
def passed(log):
    names=re.findall(r'^--- PASS: (\w+) ', log.read_text(), re.M)
    assert len(names) == len(set(names)), log
    return set(names)
examples=expected('native_roots','Example',8)
units=expected('unselected_unit_roots','Test',9)
benches=expected('unselected_benchmark_roots','Benchmark',2)
assert actual(full) == examples | units | benches
assert actual(selected) == examples
assert actual(full) - actual(selected) == units | benches
assert passed(fullrun) == examples | units and passed(selectedrun) == examples
PY
generate(){
 GOROOT="$w/go" "$1" translate --source "$w/go/src" --package ./path --stock-stdlib --tests include \
 --append-profile "$heap" --postprocess none --out "$2"
}
if [[ -n ${PATH_EXAMPLES_BASELINE:-} ]]; then
 if generate "$PATH_EXAMPLES_BASELINE" "$w/baseline" >"$w/baseline.log" 2>&1; then exit 1; else test "$?" = 2; fi
 test ! -e "$w/baseline"
 grep -Fq 'Example fmt.Printf supports unadorned %d, %x, %s and %%' "$w/baseline.log"
fi
generate "$compiler" "$w/original"
generate "$compiler" "$w/repeated"
diff -rq "$w/original" "$w/repeated"
if [[ -d "$d/generated/go-stock-path-examples" ]]; then
 diff -rq --exclude=target "$d/generated/go-stock-path-examples" "$w/original"
fi
for f in match path; do
 cmp "$d/generated/go-stock-path/src/ported/path/$f.rs" "$w/original/src/ported/path/$f.rs"
done
python3 -E - "$w/original" "$manifest" "$w/selected-go.log" <<'PY'
import json,re,sys
from pathlib import Path
crate, receipt, log=map(Path,sys.argv[1:])
r=json.loads(receipt.read_text())
m=json.loads((crate/'go2rust-manifest.json').read_text())
chosen={'path/match.go':'production','path/path.go':'production','path/example_test.go':'test'}
assert {row['go']:row['role'] for row in m['files']} == chosen
assert len(m['files']) == len(chosen)
assert m['test_only_packages'] == ['path_test [path.test]']
for f in m['files']:
    assert f['sha256'] == r['files'][f['go']]['sha256']
    assert f['rust'] == 'src/ported/'+f['go'][:-3]+'.rs'
    assert (crate/f['rust']).is_file()
example=(crate/'src/ported/path/example_test.rs').read_text()
assert set(re.findall(r'^#\[test\]\nfn g_(Example\w+)\(\)',example,re.M)) == set(r['native_roots'])
assert set(re.findall(r'^--- PASS: (Example\w+) ',log.read_text(),re.M)) == set(r['native_roots'])
assert example.count('let (_g_example_yes, _g_example_error)') == 3
assert not list(crate.rglob('*.go'))
PY

# Independent controls check effects, nonnil plain error, raw quoting,
# aliased fmt, and exact refusals without counting as additional stock roots.
g="$w/control"
mkdir -p "$g"/{ok,badquote,badshape,badtag}
cp "$d/oracle/stock-path-examples/control_go.mod" "$g/go.mod"
cp "$d/oracle/stock-path-examples/control.go.in" "$g/ok/control.go"
cp "$d/oracle/stock-path-examples/control_test.go.in" "$g/ok/control_test.go"
for test in badquote badshape badtag; do
 printf 'package %s\n' "$test" >"$g/$test/pass.go"
 cp "$d/oracle/stock-path-examples/${test}_test.go.in" "$g/$test/edge_test.go"
done
(cd "$g"; go test -p 1 -buildvcs=false -count=1 -v ./...) >"$w/controls-go.log"
test "$(grep -c '^--- PASS: Example' "$w/controls-go.log")" = 4
"$compiler" translate --source "$g" --package ./ok --tests include --postprocess none --out "$w/control-rust"
for test in badquote badshape badtag; do
 if "$compiler" translate --source "$g" --package "./$test" --tests include --postprocess none --out "$w/$test-rust" >"$w/$test.log" 2>&1; then
  exit 1
 else test "$?" = 2
 fi
 test ! -e "$w/$test-rust"
done
grep -Fq 'Example fmt.Printf %q requires a builtin string' "$w/badquote.log"
for test in badshape badtag; do
 grep -Fq 'Example fmt.Println tuple requires one (bool, error) call with plain errors' "$w/$test.log"
done

# Run without Go or staged Go inputs. Keep the generation archive complete
# and source-only; it is delivered along with the actual test counterpart.
rm -rf -- "$w/go" "$g"
mkdir -p "$w/tools" "$w/rust-home/tmp"
for x in cargo rustc rustdoc; do ln -s "$toolhome/$x" "$w/tools/$x"; done
for x in gcc cc as ld ar; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
if PATH="$w/tools" command -v go; then exit 1; fi
native(){
 (cd "$1"; shift; env -i PATH="$w/tools" HOME="$w/rust-home" TMPDIR="$w/rust-home/tmp" CARGO_HOME="$w/rust-home/cargo" \
 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@")
}
if [[ -n ${PATH_EXAMPLES_REPLAY_OUT:-} ]]; then
 mkdir "$PATH_EXAMPLES_REPLAY_OUT"
 mkdir "$PATH_EXAMPLES_REPLAY_OUT/logs"
 cp -R "$w/original" "$PATH_EXAMPLES_REPLAY_OUT/generated-rust"
 cp -R "$w/control-rust" "$PATH_EXAMPLES_REPLAY_OUT/independent-control-rust"
 cp "$manifest" "$PATH_EXAMPLES_REPLAY_OUT/selection.json"
 cp "$gr/src/path/"{path.go,match.go,example_test.go} "$PATH_EXAMPLES_REPLAY_OUT/"
fi
for profile in debug release; do
 mode=(); [[ $profile == debug ]] || mode+=(--release)
 native "$w/original" test --offline --locked --lib "${mode[@]}" >"$w/native-$profile.log" 2>&1
 grep -Fq '8 passed; 0 failed; 0 ignored' "$w/native-$profile.log"
 native "$w/control-rust" test --offline --locked --lib "${mode[@]}" >"$w/control-$profile.log" 2>&1
 grep -Fq '1 passed; 0 failed; 0 ignored' "$w/control-$profile.log"
done
python3 -E - "$w/original/src/ported/path/path.rs" <<'PY'
import re,sys
from pathlib import Path
p=Path(sys.argv[1]); source = p.read_text()
out,n = re.subn(r'^pub fn g_Join[^\n]*\{\n',lambda m:m[0]+'return crate::go_string::Str::new(b"WRONG_JOIN");\n', source, flags=re.M)
assert n == 1
p.write_text(out)
PY
if native "$w/original" test --offline --locked --lib g_ExampleJoin >"$w/mutant.log" 2>&1; then exit 1; fi
grep -Fq 'Go Example stdout differs' "$w/mutant.log"
if [[ -n ${PATH_EXAMPLES_REPLAY_OUT:-} ]]; then cp "$w/"*.log "$PATH_EXAMPLES_REPLAY_OUT/logs/"; fi
echo 'PASS: eight unchanged original stock Path Examples and independent quote/tuple controls in Go-free debug and release; Join mutation and three atomic scope refusals'
