#!/usr/bin/env bash
set -euo pipefail
[[ $# == 2 ]] || { echo 'usage: verify-private-string-split.sh BASE_COMPILER CANDIDATE_COMPILER' >&2; exit 2; }
base=$(realpath -e -- "$1"); after=$(realpath -e -- "$2")
root=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
o="$root/oracle/private-string-split"
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
export GOENV=off GOFLAGS= GOEXPERIMENT= GOWORK=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0
export GOPROXY=off GOTOOLCHAIN=local GOSUMDB=off GOMAXPROCS=1 GOTELEMETRY=off
[[ $(go env GOVERSION) == go1.26.3 ]]
[[ $(rustc --version | cut -d' ' -f2) == 1.93.1 ]]
tool=$(rustc --print sysroot)/bin
mkdir "$w/path" "$w/home"
for f in cargo rustc rustdoc; do ln -s "$tool/$f" "$w/path/$f"; done
for f in cc gcc ar as ld; do ln -s "$(command -v "$f")" "$w/path/$f"; done
! PATH="$w/path" command -v go
cp -a "$o/src" "$w/source"
(cd "$w/source"; go build -p 1 -buildvcs=false -o "$w/go" ./cmd/probe)
python3 - "$w/inputs" <<'PY'
import random, sys
from pathlib import Path
r=random.Random(198731)
seeds=[b'', b'\x00\xff', b'-\x00\xff', b'\x00\xff\x00\xff', b'\xff\x00\xff\xff-',
       'ab🦋💚'.encode(), b'\xf0\x9f\x00\xff\x80', bytes(range(256))]
alphabet=[b'\x00',b'\xff',b'-',b'\x00\xff',b'\x80\xc0',b'a',b'Z']
seeds.extend(b''.join(r.choice(alphabet) for _ in range(r.randrange(81))) for _ in range(1024))
Path(sys.argv[1]).write_text(''.join(row.hex()+'\n' for row in seeds))
PY
"$w/go" <"$w/inputs" >"$w/go.rows"
test "$(wc -l <"$w/go.rows")" = 1032
for n in -1 1; do
  rc=0; "$w/go" "$n" >"$w/go.$n.out" 2>"$w/go.$n.err" || rc=$?
  test "$rc" = 2
  test ! -s "$w/go.$n.out"
  grep -Fq "index out of range [$n]" "$w/go.$n.err"
done
for lane in before after; do
  c=$base; [[ $lane != after ]] || c=$after
  "$c" translate --source "$w/source" --out "$w/$lane" --package . --tests omit --postprocess none
  rs="$w/$lane/src/ported/probe.rs"
  python3 - "$rs" "$lane" <<'PY'
from pathlib import Path
import re,sys
s=Path(sys.argv[1]).read_text()
fn={name: body for name,body in re.findall(r'pub fn g_(\w+)(.*?)(?=\npub fn |\Z)',s,re.S)}
assert set(fn)=={'Private','Alias','Capacity','Rebind','Dynamic','Escape','Empty','Discard'}
assert {name for name,body in fn.items() if 'strings_split_owned(' in body} == (
    {'Private'} if sys.argv[2]=='after' else set())
for name in set(fn)-{'Private'}:
    assert re.search(r'strings_split(?:_literal)?\(',fn[name]), (name,fn[name])
if sys.argv[2]=='after':
    assert 'Vec<crate::go_string::Str>' in fn['Private'] and '.expect("slice index out of range").clone()' in fn['Private']
PY
  mod=$(grep -oE 'pub mod p_[0-9a-f]{16}' "$w/$lane/src/lib.rs" | cut -d' ' -f3)
  [[ $mod =~ ^p_[0-9a-f]{16}$ ]]
  mkdir "$w/$lane/src/bin"
  sed "s/MODULE/$mod/" "$o/probe.rs.in" >"$w/$lane/src/bin/probe.rs"
done
rm -rf -- "$w/source"
for lane in before after; do
  for opt in debug release; do
    flags=(); [[ $opt != release ]] || flags=(--release)
    env -i PATH="$w/path" HOME="$w/home" CARGO_HOME="$w/home" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings \
       "$w/path/cargo" build --offline --locked --quiet "${flags[@]}" --bin probe --manifest-path "$w/$lane/Cargo.toml"
    rust="$w/$lane/target/$opt/probe"
    env -i "$rust" <"$w/inputs" >"$w/$lane.$opt.rows"
    cmp "$w/go.rows" "$w/$lane.$opt.rows"
    for n in -1 1; do
      rc=0; env -i "$rust" "$n" >"$w/$lane.$opt.$n.out" 2>"$w/$lane.$opt.$n.err" || rc=$?
      test "$rc" = 101
      test ! -s "$w/$lane.$opt.$n.out"
      grep -Eq 'slice (bound|index) out of range' "$w/$lane.$opt.$n.err"
      ! grep -Fq 'missing bounds panic' "$w/$lane.$opt.$n.err"
    done
    rm -rf -- "$w/$lane/target"
  done
done
printf '%s\n' 'PASS: 1032 matched malformed/valid byte rows in both compiler versions and native Rust profiles; exact expected bounds failures; only private read-only local uses owned storage'
