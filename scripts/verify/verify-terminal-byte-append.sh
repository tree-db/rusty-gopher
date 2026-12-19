#!/usr/bin/env bash
# Compare actual original pgx writers from existing compiler binaries only.
set -euo pipefail
root=$(cd "$(dirname "$0")/../.." && pwd -P)
[[ $# == 2 ]] || { echo 'usage: verify-terminal-byte-append.sh OLD NEW' >&2; exit 2; }
old=$(realpath "$1"); new=$(realpath "$2")
tmp=$(mktemp -d); trap 'rm -rf -- "$tmp"' EXIT
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local
export CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 CARGO_BUILD_JOBS=1
unset CARGO_TARGET_DIR
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
[[ $(rustc --version) == 'rustc 1.93.1 '* ]]
for c in "$old" "$new"; do
  metadata=$(go version -m "$c")
  [[ ${metadata%%$'\n'*} =~ [[:blank:]]go1[.]26[.]3$ ]]
done
input="$root/upstream/jackc-pgx-pgio-e2af963"
fixtures="$root/oracle/terminal-byte-append"
cp -a "$input" "$tmp/go"
(cd "$tmp/go"; sha256sum -c SHA256SUMS)
mkdir -p "$tmp/go/cmd/terminal"
cp "$fixtures/control.go.in" "$tmp/go/cmd/terminal/main.go"
(cd "$tmp/go"; go build -p 1 -buildvcs=false -gcflags=all=-d=variablemakethreshold=0 -o "$tmp/go-probe" ./cmd/terminal)
"$tmp/go-probe" > "$tmp/go.out"
[[ $(wc -l < "$tmp/go.out") == 27 ]]
for pair in before after; do
  c=$old; if [[ $pair == after ]]; then c=$new; fi
  "$c" translate --source "$tmp/go" --package ./internal/pgio --tests omit \
      --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$tmp/$pair"
done
# The three ordinary generated writer functions and their opt-in runtime
# are the only allowed emission changes.
python3 - "$tmp" <<'PY'
import pathlib, re, sys
root=pathlib.Path(sys.argv[1])
a,b=(root/p for p in ("before","after"))
tree=lambda p:{f.relative_to(p).as_posix():f.read_bytes() for f in p.rglob("*") if f.is_file()}
at,bt=tree(a),tree(b)
assert set(at)==set(bt)
differences={k for k in at if at[k]!=bt[k]}
assert differences=={"src/go_slice.rs","src/ported/internal/pgio/write.rs"},differences
f="src/ported/internal/pgio/write.rs"
# Split at known function headings so lower append snippets remain exact.
pattern=rb'(?ms)^pub fn g_(\w+)\b.*?(?=^pub fn g_|\Z)'
left,right=([m.group() for m in re.finditer(pattern, t)] for t in (at[f],bt[f]))
names=lambda rows:[re.match(rb'pub fn g_(\w+)',m).group(1) for m in rows]
assert len(left)==7 and names(left)==names(right)
changed={name for name,x,y in zip(names(left),left,right) if x!=y}
assert changed=={b"AppendUint16",b"AppendUint32",b"AppendUint64"},changed
for name,x,y in zip(names(left),left,right):
    if name in changed:
        assert b".append_borrowed_values(&[" in x and b".append_terminal_bytes(&[" in y,(name,x,y)
        assert b".clone().append_terminal" not in y
PY
for kind in before after; do
  module=$(sed -n 's/^.*pub mod \(p_[a-f0-9]*\);$/\1/p' "$tmp/$kind/src/lib.rs")
  test -n "$module"
  mkdir -p "$tmp/$kind/src/bin"
  sed "s/MODULE/$module/g" "$fixtures/control.rs.in" > "$tmp/$kind/src/bin/control.rs"
done
rm -rf -- "$tmp/go"
rm -f -- "$tmp/go-probe"
rt=$(rustc --print sysroot)/bin
mkdir "$tmp/tools" "$tmp/home"
for tool in cargo rustc rustdoc; do ln -s "$(realpath "$rt/$tool")" "$tmp/tools/$tool"; done
for tool in cc gcc as ar ld; do ln -s "$(realpath "$(command -v "$tool")")" "$tmp/tools/$tool"; done
! PATH="$tmp/tools" command -v go
for kind in before after; do
  for profile in debug release; do
    flags=(); if [[ $profile == release ]]; then flags=(--release); fi
    (cd "$tmp/$kind"; env -i PATH="$tmp/tools" HOME="$tmp/home" CARGO_INCREMENTAL=0 \
         CARGO_PROFILE_DEV_DEBUG=0 CARGO_BUILD_JOBS=1 cargo build -q --locked --offline --bin control "${flags[@]}")
    env -i "$tmp/$kind/target/$profile/control" > "$tmp/$kind-$profile.out"
    cmp "$tmp/go.out" "$tmp/$kind-$profile.out"
  done
  rm -rf -- "$tmp/$kind/target" # only this verifier's reproducible target
done
if [[ -n ${RG_TERMINAL_ARCHIVE:-} ]]; then
  mkdir "$RG_TERMINAL_ARCHIVE"
  cp "$tmp"/go.out "$tmp"/{before,after}-{debug,release}.out "$RG_TERMINAL_ARCHIVE/"
fi
echo 'PASS: 27 pinned Go/old Rust/new Rust capacity/backing rows in both native profiles'
