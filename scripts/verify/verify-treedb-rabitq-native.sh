#!/usr/bin/env bash
set -euo pipefail
[[ $# == 3 ]] || { echo "usage: $0 COMPILER PINNED_TREEDB_ROOT FRESH_OUTPUT" >&2; exit 2; }
compiler=$(realpath -e "$1")
tree=$(realpath -e "$2")
mkdir "$3"; out=$(realpath "$3")
repo=$(cd "$(dirname "$0")/../.."; pwd)
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w"/{go/internal/rabitq,rust-only,home}
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local GOTELEMETRY=off
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR RUSTFLAGS CARGO_ENCODED_RUSTFLAGS
[[ $(go version) == "go version go1.26.3 linux/amd64" ]]
[[ $(go version -m "$compiler" | sed -n '1s/.*[[:space:]]//p') == go1.26.3 ]]
[[ $(rustc --version | awk '{print $2}') == 1.93.1 ]]
pin() { (cd "$tree"; sha256sum -c <<'HASH'
ee8e9b5100b47decd91b5e128a7806b0cf6ac1a59bd382fd4636a8e697e98065  internal/rabitq/doc.go
af399f79eda2e412a6125ce68dfbfd55c47dc2438965b4079141aad9b1874d55  internal/rabitq/rabitq.go
6e9e9b2eba48804d5cc3835ad63993a5a7298c0efc89d30654332195737e92cb  LICENSE
HASH
); }
pin
flags=(--source "$tree" --package ./internal/rabitq --tests omit --postprocess none)
"$compiler" translate "${flags[@]}" --append-profile go1.26.3-linux-amd64-v1-heap-noinline --out "$out/generated"
"$compiler" translate "${flags[@]}" --append-profile go1.26.3-linux-amd64-v1-heap-noinline --out "$w/repeated"
diff -rq "$out/generated" "$w/repeated"
rc=0
"$compiler" translate "${flags[@]}" --append-profile go1.26.3-linux-amd64-v1-heap --out "$w/rejected" >"$out/non-noinline.log" 2>&1 || rc=$?
[[ $rc == 2 && ! -e "$w/rejected" && ! -L "$w/rejected" ]]
grep -Fq 'direct returned fmt.Sprintf bytes require the pinned no-inline append profile' "$out/non-noinline.log"
grep -Fq 'direct returned []byte of exact literal fmt.Sprintf, pinned no-inline' "$out/generated/go2rust-stored-string-byte-profile.json"
grep -Fq 'default builtin binary32 %v in direct single-%w fmt.Errorf' "$out/generated/go2rust-float-profile.json"
grep -Fq 'default builtin binary64 %v in direct single-%w fmt.Errorf' "$out/generated/go2rust-float-profile.json"
pkg=$(python3 -I -B - "$out/generated" "$tree" <<'PY'
from pathlib import Path
import hashlib,json,sys
if not __debug__:
    raise SystemExit("Python assertions are required")
d,g=map(Path,sys.argv[1:])
items=json.loads((d/'go2rust-manifest.json').read_text())['files']
assert [x['go'] for x in items]==['internal/rabitq/doc.go','internal/rabitq/rabitq.go']
for x in items:
    assert x['role']=='production' and (d/x['rust']).is_file()
    assert x['package']=='treedb.dev/internal/rabitq'
    assert x['sha256']==hashlib.sha256((g/x['go']).read_bytes()).hexdigest()
print('p_'+hashlib.sha256(items[0]['package'].encode()).hexdigest()[:16])
PY
)
printf 'module treedb.dev\n\ngo 1.26.3\n' >"$w/go/go.mod"
cp "$tree/internal/rabitq"/{doc,rabitq}.go "$w/go/internal/rabitq/"
cp "$repo/oracle/treedb-rabitq/native.go.in" "$w/go/main.go"
(cd "$w/go"; go run -p 1 -buildvcs=false '-gcflags=all=-d=variablemakethreshold=0 -l' .) >"$out/go.stdout"
[[ $(grep -c '^vec ' "$out/go.stdout") == 544 ]]
[[ $(grep -c '^err ' "$out/go.stdout") == 13 ]]
grep -Eq '^config [0-9a-f]+ 281 288 true true ' "$out/go.stdout"
sys="$(rustc --print sysroot)/bin"
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/rust-only/$x"; done
for x in cc gcc as ar ld; do ln -s "$(realpath -- "$(command -v "$x")")" "$w/rust-only/$x"; done
if PATH="$w/rust-only" command -v go >/dev/null; then exit 1; fi
cp -a "$out/generated" "$w/rust"
mkdir "$w/rust/src/bin"
sed "s/PACKAGE as rg/$pkg as rg/" "$repo/oracle/treedb-rabitq/native.rs" >"$w/rust/src/bin/trace.rs"
native() {
 (cd "$w/rust"; env -i HOME="$w/home" PATH="$w/rust-only" CARGO_HOME="$w/home/.cargo" CARGO_TARGET_DIR="$w/target" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/rust-only/cargo" run --quiet --offline --locked --bin trace "$@")
}
for mode in debug release; do
 f=(); [[ $mode != release ]] || f+=(--release)
 native "${f[@]}" >"$out/rust-$mode.stdout" 2>"$out/rust-$mode.stderr"
 cmp "$out/go.stdout" "$out/rust-$mode.stdout"
 [[ ! -s "$out/rust-$mode.stderr" ]]
done
f="$w/rust/src/ported/internal/rabitq/rabitq.rs"
python3 -I -B - "$f" <<'PY'
from pathlib import Path
import re,sys
p=Path(sys.argv[1])
s,n=re.subn(r'append_go_shortest_f32[(]&mut _g_error_line, (_g_format_arg_[0-9]+)[)]',
            r'append_go_shortest_f64(&mut _g_error_line, \1 as f64)',p.read_text())
if n != 6:
    raise SystemExit(f"unexpected binary32 sites: {n}")
p.write_text(s)
PY
native >"$out/f32-widen-mutant.stdout" 2>"$out/f32-widen-mutant.stderr"
[[ ! -s "$out/f32-widen-mutant.stderr" ]]
if cmp -s <(grep '^err inv6 ' "$out/go.stdout") <(grep '^err inv6 ' "$out/f32-widen-mutant.stdout"); then exit 1; fi
cmp <(grep '^vec ' "$out/go.stdout") <(grep '^vec ' "$out/f32-widen-mutant.stdout")
cp "$out/generated/src/ported/internal/rabitq/rabitq.rs" "$f"
python3 -I -B - "$w/rust/src/go_slice.rs" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1])
head, sep, tail=p.read_text().partition('pub(crate) fn stored_string_bytes')
target='let cap = go_heap_cap(len, 0, 1, false);'
if not sep or tail.count(target)!=1:
    raise SystemExit("unexpected exact returned-byte backing implementation")
p.write_text(head+sep+tail.replace(target,'let cap = len;'))
PY
native >"$out/capacity-mutant.stdout" 2>"$out/capacity-mutant.stderr"
[[ ! -s "$out/capacity-mutant.stderr" ]]
grep -Eq '^config [0-9a-f]+ 281 281 true true ' "$out/capacity-mutant.stdout"
diff -u <(tail -n+2 "$out/go.stdout") <(tail -n+2 "$out/capacity-mutant.stdout")
pin
echo 'PASS: two untouched TreeDB RaBitQ production files and 558 matching native Go/Rust output records per Rust profile'
